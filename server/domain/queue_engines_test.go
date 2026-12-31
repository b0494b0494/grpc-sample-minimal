package domain

import (
	"context"
	"reflect"
	"testing"
	"time"

	"cloud.google.com/go/pubsub"
	"cloud.google.com/go/pubsub/pstest"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func TestParseOCREngines(t *testing.T) {
	for value, want := range map[string][]string{
		"":                             {"tesseract"},
		"tesseract, easyocr,tesseract": {"tesseract", "easyocr"},
	} {
		got, err := ParseOCREngines(value)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("ParseOCREngines(%q) = %v, %v; want %v", value, got, err, want)
		}
	}
	if _, err := ParseOCREngines("unknown"); err == nil {
		t.Error("unknown engine must be rejected")
	}
}

// ワーカーが起動する前に投入したタスクが、エンジンごとのキューから取り出せること。
func TestEnginesUseSeparateQueues(t *testing.T) {
	server := pstest.NewServer()
	t.Cleanup(func() { _ = server.Close() })
	t.Setenv("PUBSUB_EMULATOR_HOST", server.Addr)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	manager := GetQueueManager()

	for _, engine := range []string{"tesseract", "easyocr"} {
		if err := manager.EnqueueOCRTask(ctx, engine+".png", "gcs", engine); err != nil {
			t.Fatal(err)
		}
	}
	for _, engine := range []string{"easyocr", "tesseract"} {
		task, err := manager.DequeueOCRTask(ctx, "gcs", engine)
		if err != nil || task == nil || task.Filename != engine+".png" {
			t.Fatalf("%s: task = %+v, err = %v", engine, task, err)
		}
	}
}

// トピックが消えても(エミュレータの再起動など)、次の投入で作り直すこと。
func TestPubSubRecreatesDeletedTopic(t *testing.T) {
	server := pstest.NewServer()
	t.Cleanup(func() { _ = server.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := pubsub.NewClient(ctx, "test", option.WithEndpoint(server.Addr),
		option.WithoutAuthentication(), option.WithGRPCDialOption(grpc.WithTransportCredentials(insecure.NewCredentials())))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })

	queue := &pubsubQueueService{client: client, topicName: "t", subName: "s"}
	if err := queue.EnqueueOCRTask(ctx, "a.png", "gcs"); err != nil {
		t.Fatal(err)
	}
	if err := client.Topic("t").Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if err := queue.EnqueueOCRTask(ctx, "b.png", "gcs"); err != nil {
		t.Fatalf("enqueue after the topic was deleted: %v", err)
	}
}
