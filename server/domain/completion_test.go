package domain

import (
	"context"
	"testing"
	"time"

	"cloud.google.com/go/pubsub"
	"cloud.google.com/go/pubsub/pstest"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azqueue"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const taskBody = `{"Filename":"a.png","StorageProvider":"s3"}`

type fakeSQS struct {
	sqsAPI
	body     string
	deleted  []string
	extended []int32
}

func (f *fakeSQS) GetQueueUrl(context.Context, *sqs.GetQueueUrlInput, ...func(*sqs.Options)) (*sqs.GetQueueUrlOutput, error) {
	return &sqs.GetQueueUrlOutput{QueueUrl: aws.String("url")}, nil
}

func (f *fakeSQS) ReceiveMessage(context.Context, *sqs.ReceiveMessageInput, ...func(*sqs.Options)) (*sqs.ReceiveMessageOutput, error) {
	return &sqs.ReceiveMessageOutput{Messages: []types.Message{{
		Body:          aws.String(f.body),
		ReceiptHandle: aws.String("handle"),
		Attributes:    map[string]string{"ApproximateReceiveCount": "4"},
	}}}, nil
}

func (f *fakeSQS) DeleteMessage(_ context.Context, in *sqs.DeleteMessageInput, _ ...func(*sqs.Options)) (*sqs.DeleteMessageOutput, error) {
	f.deleted = append(f.deleted, *in.ReceiptHandle)
	return &sqs.DeleteMessageOutput{}, nil
}

func (f *fakeSQS) ChangeMessageVisibility(_ context.Context, in *sqs.ChangeMessageVisibilityInput, _ ...func(*sqs.Options)) (*sqs.ChangeMessageVisibilityOutput, error) {
	f.extended = append(f.extended, in.VisibilityTimeout)
	return &sqs.ChangeMessageVisibilityOutput{}, nil
}

func TestSQSTaskCompletion(t *testing.T) {
	ctx := context.Background()
	api := &fakeSQS{body: taskBody}
	queue := &sqsQueueService{name: "q", api: api}

	task, err := queue.DequeueOCRTask(ctx)
	if err != nil || task.Attempts != 4 || len(api.deleted) != 0 {
		t.Fatalf("task = %+v, err = %v, deleted = %v", task, err, api.deleted)
	}
	if err := task.Extend(ctx); err != nil || len(api.extended) != 1 || api.extended[0] != 30 {
		t.Fatalf("extended = %v, err = %v", api.extended, err)
	}
	if err := task.Release(ctx); err != nil || len(api.deleted) != 0 {
		t.Fatalf("release must keep the message: %v, %v", api.deleted, err)
	}
	if err := task.Done(ctx); err != nil || len(api.deleted) != 1 {
		t.Fatalf("deleted = %v, err = %v", api.deleted, err)
	}

	api.body = "not json"
	if _, err := queue.DequeueOCRTask(ctx); err == nil || len(api.deleted) != 2 {
		t.Fatalf("broken message must be deleted: %v, %v", api.deleted, err)
	}
}

type fakeAzure struct {
	azureQueueAPI
	body    string
	deleted []string
	updated []string
}

func (f *fakeAzure) DequeueMessages(context.Context, *azqueue.DequeueMessagesOptions) (azqueue.DequeueMessagesResponse, error) {
	var response azqueue.DequeueMessagesResponse
	response.Messages = []*azqueue.DequeuedMessage{{
		MessageID: to.Ptr("id"), PopReceipt: to.Ptr("first"), MessageText: to.Ptr(f.body), DequeueCount: to.Ptr(int64(2)),
	}}
	return response, nil
}

func (f *fakeAzure) UpdateMessage(_ context.Context, _, popReceipt, content string, _ *azqueue.UpdateMessageOptions) (azqueue.UpdateMessageResponse, error) {
	f.updated = append(f.updated, popReceipt+" "+content)
	var response azqueue.UpdateMessageResponse
	response.PopReceipt = to.Ptr("second")
	return response, nil
}

func (f *fakeAzure) DeleteMessage(_ context.Context, _, popReceipt string, _ *azqueue.DeleteMessageOptions) (azqueue.DeleteMessageResponse, error) {
	f.deleted = append(f.deleted, popReceipt)
	return azqueue.DeleteMessageResponse{}, nil
}

func TestAzureTaskCompletionUsesLatestPopReceipt(t *testing.T) {
	ctx := context.Background()
	api := &fakeAzure{body: taskBody}
	queue := &azureQueueService{name: "q", api: api}

	task, err := queue.DequeueOCRTask(ctx)
	if err != nil || task.Attempts != 2 || len(api.deleted) != 0 {
		t.Fatalf("task = %+v, err = %v", task, err)
	}
	if err := task.Extend(ctx); err != nil || api.updated[0] != "first "+taskBody {
		t.Fatalf("updated = %v, err = %v", api.updated, err)
	}
	if err := task.Done(ctx); err != nil || len(api.deleted) != 1 || api.deleted[0] != "second" {
		t.Fatalf("deleted = %v, err = %v", api.deleted, err)
	}

	api.body = ""
	if _, err := queue.DequeueOCRTask(ctx); err == nil || len(api.deleted) != 2 {
		t.Fatalf("empty message must be deleted: %v, %v", api.deleted, err)
	}
}

func TestPubSubAcksOnlyOnDone(t *testing.T) {
	server := pstest.NewServer()
	t.Cleanup(func() { _ = server.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	client, err := pubsub.NewClient(ctx, "test", option.WithEndpoint(server.Addr),
		option.WithoutAuthentication(), option.WithGRPCDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })

	queue := NewGCPPubSubService("test").(*pubsubQueueService)
	queue.client = client
	t.Cleanup(func() {
		if queue.receiveCancel != nil {
			queue.receiveCancel()
		}
	})
	if err := queue.EnqueueOCRTask(ctx, "a.png", "gcs"); err != nil {
		t.Fatal(err)
	}
	acks := func() int {
		total := 0
		for _, m := range server.Messages() {
			total += m.Acks
		}
		return total
	}
	next := func() *OCRTask {
		for {
			task, err := queue.DequeueOCRTask(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if task != nil {
				return task
			}
		}
	}

	task := next()
	time.Sleep(300 * time.Millisecond)
	if acks() != 0 {
		t.Fatal("message was acked before processing finished")
	}
	if err := task.Release(ctx); err != nil {
		t.Fatal(err)
	}
	task = next() // 再配信される
	if err := task.Done(ctx); err != nil {
		t.Fatal(err)
	}
	for acks() == 0 {
		if ctx.Err() != nil {
			t.Fatal("message was not acked")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// 1件目が終わるまで2件目を渡さないことと、壊れたメッセージを確認応答すること。
func TestPubSubOneAtATimeAndAcksBrokenMessage(t *testing.T) {
	server := pstest.NewServer()
	t.Cleanup(func() { _ = server.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	client, err := pubsub.NewClient(ctx, "test", option.WithEndpoint(server.Addr),
		option.WithoutAuthentication(), option.WithGRPCDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })

	queue := NewGCPPubSubService("test").(*pubsubQueueService)
	queue.client = client
	t.Cleanup(func() {
		if queue.receiveCancel != nil {
			queue.receiveCancel()
		}
	})
	for _, name := range []string{"a.png", "b.png"} {
		if err := queue.EnqueueOCRTask(ctx, name, "gcs"); err != nil {
			t.Fatal(err)
		}
	}
	first, err := queue.DequeueOCRTask(ctx)
	if err != nil || first == nil {
		t.Fatalf("first = %v, err = %v", first, err)
	}
	short, stop := context.WithTimeout(ctx, time.Second)
	defer stop()
	if second, _ := queue.DequeueOCRTask(short); second != nil {
		t.Fatalf("second task %s was delivered before the first finished", second.Filename)
	}
	if err := first.Done(ctx); err != nil {
		t.Fatal(err)
	}
	second, err := queue.DequeueOCRTask(ctx)
	if err != nil || second == nil {
		t.Fatalf("second = %v, err = %v", second, err)
	}
	if err := second.Done(ctx); err != nil {
		t.Fatal(err)
	}

	id := server.Publish("projects/test/topics/ocr-tasks-test", []byte("not json"), nil)
	for server.Message(id).Acks == 0 {
		if ctx.Err() != nil {
			t.Fatal("broken message was not acked")
		}
		time.Sleep(50 * time.Millisecond)
	}
}
