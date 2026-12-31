package domain

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azqueue"
)

var (
	azureQueueClient     *azqueue.ServiceClient
	azureQueueClientOnce sync.Once
	azureQueueClientErr  error
	azureQueueName       = "ocr-tasks"
)

// azureQueueAPI はこのキューが使う Azure Queue の操作。
type azureQueueAPI interface {
	EnqueueMessage(context.Context, string, *azqueue.EnqueueMessageOptions) (azqueue.EnqueueMessagesResponse, error)
	DequeueMessages(context.Context, *azqueue.DequeueMessagesOptions) (azqueue.DequeueMessagesResponse, error)
	UpdateMessage(context.Context, string, string, string, *azqueue.UpdateMessageOptions) (azqueue.UpdateMessageResponse, error)
	DeleteMessage(context.Context, string, string, *azqueue.DeleteMessageOptions) (azqueue.DeleteMessageResponse, error)
}

// azureQueueService Azure Queue Storage????
// S3?GCS???????Azure Queue Storage API???
type azureQueueService struct {
	api           azureQueueAPI // テストで偽物を渡すときに使う
	name          string
	mu            sync.Mutex
	serviceClient *azqueue.ServiceClient
	queueClient   *azqueue.QueueClient
	queueURL      string
	fallback      QueueService
}

// NewAzuriteQueueService Azurite Queue Storage???????
// S3?GCS???????Azure Queue Storage API???
func NewAzuriteQueueService(engine string) QueueService {
	return &azureQueueService{
		name:     azureQueueName + "-" + engine,
		fallback: NewCommonQueueService(),
	}
}

// getAzureQueueServiceClient Azure Queue Storage??????????????????
func (q *azureQueueService) getAzureQueueServiceClient(ctx context.Context) (*azqueue.ServiceClient, error) {
	azureQueueClientOnce.Do(func() {
		// ???????????Azurite???? http://azurite:10000?
		azureEndpoint := os.Getenv("AZURE_STORAGE_ENDPOINT")
		if azureEndpoint == "" {
			azureEndpoint = "http://azurite:10000"
		}

		// Queue Storage?????????10001???
		// Blob Storage?10000????Queue?10001???
		queueEndpoint := ""
		if azureEndpoint != "" {
			// http://azurite:10000 -> http://azurite:10001
			// ??????10001???
			if strings.HasSuffix(azureEndpoint, ":10000") {
				queueEndpoint = strings.TrimSuffix(azureEndpoint, ":10000") + ":10001"
			} else {
				// ??????????????????
				queueEndpoint = azureEndpoint + ":10001"
			}
		}

		accountName := os.Getenv("AZURE_STORAGE_ACCOUNT_NAME")
		if accountName == "" {
			accountName = "devstoreaccount1"
		}

		accountKey := os.Getenv("AZURE_STORAGE_ACCOUNT_KEY")
		if accountKey == "" {
			accountKey = "Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw=="
		}

		if queueEndpoint == "" {
			azureQueueClientErr = fmt.Errorf("AZURE_STORAGE_ENDPOINT not set")
			return
		}

		// Azure Queue Storage????URL
		serviceURL := fmt.Sprintf("%s/%s", queueEndpoint, accountName)

		credential, err := azqueue.NewSharedKeyCredential(accountName, accountKey)
		if err != nil {
			azureQueueClientErr = fmt.Errorf("failed to create Azure Queue credential: %w", err)
			return
		}

		serviceClient, err := azqueue.NewServiceClientWithSharedKeyCredential(serviceURL, credential, nil)
		if err != nil {
			azureQueueClientErr = fmt.Errorf("failed to create Azure Queue service client: %w", err)
			return
		}

		azureQueueClient = serviceClient
		azureQueueClientErr = nil
		log.Printf("Azure Queue Storage service client initialized: %s", serviceURL)
	})

	if azureQueueClientErr != nil {
		return nil, azureQueueClientErr
	}

	if azureQueueClient == nil {
		return nil, fmt.Errorf("Azure Queue Storage service client is nil")
	}

	return azureQueueClient, nil
}

// getQueueClient ??????????????????????????????
func (q *azureQueueService) getQueueClient(ctx context.Context) (azureQueueAPI, error) {
	if q.api != nil {
		return q.api, nil
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	if q.queueClient != nil {
		return q.queueClient, nil
	}

	serviceClient, err := q.getAzureQueueServiceClient(ctx)
	if err != nil {
		return nil, err
	}

	queueClient := serviceClient.NewQueueClient(q.name)

	// ??????????????????????
	_, err = queueClient.GetProperties(ctx, nil)
	if err != nil {
		var respErr *azcore.ResponseError
		if err, ok := err.(*azcore.ResponseError); ok && err != nil {
			respErr = err
		}

		// ??????????????
		if respErr != nil && respErr.StatusCode == 404 {
			_, createErr := queueClient.Create(ctx, nil)
			if createErr != nil {
				log.Printf("Warning: Failed to create Azure Queue: %v", createErr)
				return nil, fmt.Errorf("failed to create Azure Queue: %w", createErr)
			}
			log.Printf("Azure Queue created: %s", q.name)
		} else {
			// 404??????????????????????
			_, createErr := queueClient.Create(ctx, nil)
			if createErr != nil {
				log.Printf("Warning: Failed to check/create Azure Queue: %v, will retry", err)
			} else {
				log.Printf("Azure Queue created: %s", q.name)
			}
		}
	} else {
		log.Printf("Azure Queue found: %s", q.name)
	}

	log.Printf("DEBUG: Storing global queue client instance")
	q.queueClient = queueClient
	return queueClient, nil
}

func (q *azureQueueService) EnqueueOCRTask(ctx context.Context, filename string, storageProvider string) error {
	log.Printf("DEBUG: Azure Queue EnqueueOCRTask called: file=%s, provider=%s", filename, storageProvider)

	queueClient, err := q.getQueueClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to enqueue OCR task: %w", err)
	}

	log.Printf("DEBUG: Azure Queue client obtained successfully for file=%s", filename)

	// OCRTask?JSON???????
	task := newOCRTask(filename, storageProvider)
	taskJSON, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal OCR task: %w", err)
	}

	// Azure Queue Storage?????????
	log.Printf("DEBUG: Sending message to Azure Queue: content length=%d", len(taskJSON))
	response, err := queueClient.EnqueueMessage(ctx, string(taskJSON), nil)
	if err != nil {
		return fmt.Errorf("failed to enqueue OCR task: %w", err)
	}

	log.Printf("DEBUG: EnqueueMessage response received (response type: %T)", response)
	log.Printf("SUCCESS: OCR task enqueued to Azure Queue: file=%s, provider=%s", filename, storageProvider)
	return nil
}

func (q *azureQueueService) DequeueOCRTask(ctx context.Context) (*OCRTask, error) {
	log.Printf("DEBUG: Azure Queue DequeueOCRTask called - THIS LOG MUST APPEAR")

	queueClient, err := q.getQueueClient(ctx)
	if err != nil {
		log.Printf("ERROR: Failed to get Azure Queue client for dequeue: %v, using fallback", err)
		return q.fallback.DequeueOCRTask(ctx)
	}

	log.Printf("DEBUG: Azure Queue client obtained successfully for dequeue - queueClient=%v", queueClient != nil)

	// Azure Queue Storage??????????
	// DequeueMessages?????1????????????
	log.Printf("DEBUG: Attempting to dequeue messages from Azure Queue: %s", q.name)
	response, err := queueClient.DequeueMessages(ctx, &azqueue.DequeueMessagesOptions{
		NumberOfMessages:  to.Ptr(int32(1)),
		VisibilityTimeout: to.Ptr(int32(visibilityTimeout / time.Second)),
	})
	if err != nil {
		log.Printf("ERROR: Failed to dequeue message from Azure Queue: %v, using fallback", err)
		return q.fallback.DequeueOCRTask(ctx)
	}

	log.Printf("DEBUG: DequeueMessages response received, message count: %d", len(response.Messages))

	if len(response.Messages) == 0 {
		log.Printf("DEBUG: No messages in Azure Queue")
		return nil, nil
	}

	message := response.Messages[0]
	log.Printf("DEBUG: Message received from Azure Queue, MessageID: %v", message.MessageID)

	// ????????????
	messageText := ""
	if message.MessageText != nil {
		messageText = *message.MessageText
		log.Printf("DEBUG: Message text length: %d", len(messageText))
	}

	if message.MessageID == nil || message.PopReceipt == nil {
		return nil, fmt.Errorf("azure queue message has no ID or pop receipt")
	}
	completion := &azureCompletion{client: queueClient, id: *message.MessageID, receipt: *message.PopReceipt, body: messageText}

	var task OCRTask
	if err := json.Unmarshal([]byte(messageText), &task); err != nil {
		// 本文が空か壊れているメッセージは削除する
		if deleteErr := completion.Done(ctx); deleteErr != nil {
			log.Printf("Warning: Failed to delete invalid message: %v", deleteErr)
		}
		return nil, fmt.Errorf("failed to unmarshal OCR task: %w", err)
	}
	if message.DequeueCount != nil {
		task.Attempts = int(*message.DequeueCount)
	}
	task.Completion = completion

	log.Printf("SUCCESS: OCR task dequeued from Azure Queue: file=%s, provider=%s", task.Filename, task.StorageProvider)

	// ??????VisibilityTimeout?????????????????????????
	// ???OCR??????????DeleteOCRTaskMessage???
	return &task, nil
}

type azureCompletion struct {
	client   azureQueueAPI
	id, body string
	mu       sync.Mutex
	receipt  string // 期限を延ばすたびに変わる
}

func (c *azureCompletion) Done(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, err := c.client.DeleteMessage(ctx, c.id, c.receipt, nil)
	return err
}

// Release は何もしない。期限が切れると再配信される。
func (c *azureCompletion) Release(context.Context) error { return nil }

func (c *azureCompletion) Extend(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	response, err := c.client.UpdateMessage(ctx, c.id, c.receipt, c.body, &azqueue.UpdateMessageOptions{
		VisibilityTimeout: to.Ptr(int32(visibilityTimeout / time.Second)),
	})
	if err != nil {
		return err
	}
	if response.PopReceipt != nil {
		c.receipt = *response.PopReceipt
	}
	return nil
}
