package server

import (
	"crawlablite.local/core/entity"
	"crawlablite.local/core/resultsink"
	grpc "crawlablite.local/grpc"
	"errors"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"io"
	"testing"
)

type fakeTaskStream struct {
	grpc.TaskService_SubscribeServer
	messages []*grpc.StreamMessage
	recvErr  error
	response *grpc.Response
}

func (s *fakeTaskStream) Recv() (*grpc.StreamMessage, error) {
	if len(s.messages) > 0 {
		msg := s.messages[0]
		s.messages = s.messages[1:]
		return msg, nil
	}
	if s.recvErr != nil {
		return nil, s.recvErr
	}
	return nil, io.EOF
}
func (s *fakeTaskStream) SendAndClose(response *grpc.Response) error {
	s.response = response
	return nil
}

func TestTaskStreamAcknowledgesOnlySuccessfulWrites(t *testing.T) {
	stream := &fakeTaskStream{messages: []*grpc.StreamMessage{{Code: grpc.StreamMessageCode_INSERT_DATA}, {Code: grpc.StreamMessageCode_INSERT_DATA}}}
	err := receiveTaskStream(stream, func(*grpc.StreamMessage) (int64, error) { return 3, nil })
	if err != nil || stream.response == nil || stream.response.Total != 6 || stream.response.Message != "saved" {
		t.Fatalf("missing exact ACK: %v %#v", err, stream.response)
	}
}
func TestTaskStreamWriteFailureIsNotAcknowledged(t *testing.T) {
	stream := &fakeTaskStream{messages: []*grpc.StreamMessage{{Code: grpc.StreamMessageCode_INSERT_DATA}}}
	want := status.Error(codes.FailedPrecondition, "fixture write failed")
	if err := receiveTaskStream(stream, func(*grpc.StreamMessage) (int64, error) { return 0, want }); err != want || stream.response != nil {
		t.Fatal("failed write became success")
	}
}
func TestTaskStreamReceiveFailureReturns(t *testing.T) {
	stream := &fakeTaskStream{recvErr: errors.New("disconnected")}
	if err := receiveTaskStream(stream, func(*grpc.StreamMessage) (int64, error) { t.Fatal("unexpected handler"); return 0, nil }); err != stream.recvErr || stream.response != nil {
		t.Fatal("receive failure swallowed")
	}
}
func TestResultTaskBindingCannotBeSpoofed(t *testing.T) {
	taskID := primitive.NewObjectID()
	original := entity.Result{"_tid": "another-task", "title": "fixture"}
	records, err := prepareResultRecords(taskID, []entity.Result{original})
	if err != nil || records[0]["_tid"] != taskID || original["_tid"] != "another-task" {
		t.Fatal("task association lost or input mutated")
	}
	if _, err := prepareResultRecords(taskID, []entity.Result{nil}); err == nil {
		t.Fatal("accepted null result")
	}
	if _, err := prepareResultRecords(taskID, []entity.Result{{"_id": "caller-id"}}); err == nil {
		t.Fatal("accepted reserved identifier")
	}
}

func TestDedicatedMySQLStreamPreservesLegacyAndCounts(t *testing.T) {
	for _, mysqlMode := range []bool{false, true} {
		code := grpc.StreamMessageCode_INSERT_DATA
		if mysqlMode {
			code = grpc.StreamMessageCode_INSERT_DATA_MYSQL
		}
		stream := &fakeTaskStream{messages: []*grpc.StreamMessage{{Code: code}}}
		err := receiveTaskStreamWithMySQL(stream, func(*grpc.StreamMessage) (resultsink.MySQLSaveResult, error) {
			return resultsink.MySQLSaveResult{Version: 1, Submitted: 3, Inserted: 2, Skipped: 1}, nil
		}, func(*grpc.StreamMessage) (int64, error) { return 3, nil })
		if err != nil || stream.response == nil {
			t.Fatal(err)
		}
		if mysqlMode {
			if stream.response.Message != "saved_mysql" || stream.response.Total != 2 || len(stream.response.Data) == 0 {
				t.Fatal("missing MySQL receipt")
			}
		} else {
			if stream.response.Message != "saved" || stream.response.Total != 3 || len(stream.response.Data) != 0 {
				t.Fatal("legacy receipt changed")
			}
		}
	}
}
func TestMySQLExtraMessageAndFailureDoNotWriteOrACK(t *testing.T) {
	called := false
	stream := &fakeTaskStream{messages: []*grpc.StreamMessage{{Code: grpc.StreamMessageCode_INSERT_DATA_MYSQL}, {Code: grpc.StreamMessageCode_INSERT_DATA}}}
	err := receiveTaskStreamWithMySQL(stream, func(*grpc.StreamMessage) (resultsink.MySQLSaveResult, error) {
		called = true
		return resultsink.MySQLSaveResult{}, nil
	}, nil)
	if err == nil || called || stream.response != nil {
		t.Fatal("malformed MySQL stream wrote data")
	}
	stream = &fakeTaskStream{messages: []*grpc.StreamMessage{{Code: grpc.StreamMessageCode_INSERT_DATA_MYSQL}}}
	err = receiveTaskStreamWithMySQL(stream, func(*grpc.StreamMessage) (resultsink.MySQLSaveResult, error) {
		return resultsink.MySQLSaveResult{}, errors.New("fixture failure")
	}, nil)
	if err == nil || stream.response != nil {
		t.Fatal("failed MySQL stream acknowledged")
	}
}
