package application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	pb "grpc-sample-minimal/proto"
)

func TestProcessOCREnqueuesEveryEngine(t *testing.T) {
	var got []string
	var fail error
	service := &ApplicationService{
		ocrEngines: []string{"tesseract", "easyocr"},
		enqueueOCR: func(_ context.Context, _, provider, engine string) error {
			got = append(got, provider+"/"+engine)
			return fail
		},
	}
	req := &pb.OCRRequest{Filename: "a.png"}

	res, err := service.ProcessOCR(context.Background(), req)
	if err != nil || !res.GetSuccess() || !reflect.DeepEqual(got, []string{"s3/tesseract", "s3/easyocr"}) {
		t.Fatalf("res = %v, err = %v, enqueued = %v", res, err, got)
	}

	fail = errors.New("queue is down")
	res, err = service.ProcessOCR(context.Background(), req)
	if err != nil || res.GetSuccess() {
		t.Fatalf("enqueue failure must be reported: res = %v, err = %v", res, err)
	}
}
