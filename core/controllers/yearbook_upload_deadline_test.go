package controllers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"crawlablite.local/core/constants"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/yearbook"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func yearbookRawDeadlineRouter(manager *yearbook.Manager) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	group := router.Group("/", func(c *gin.Context) {
		c.Set(constants.UserContextKey, &models.UserV2{BaseModelV2: models.BaseModelV2[models.UserV2]{Id: primitive.ObjectID{1}}, Role: "normal"})
		c.Next()
	})
	registerYearbookHandlers(group, manager)
	return router
}

func TestYearbookUploadRejectsUnsupportedReadDeadline(t *testing.T) {
	var called atomic.Bool
	manager := yearbook.NewManager(func(context.Context, yearbook.Request, func(yearbook.Progress)) (yearbook.RunOutput, error) {
		called.Store(true)
		return yearbook.RunOutput{}, nil
	})
	defer manager.Close()
	body, contentType := yearbookForm("single", strings.Repeat("a", 32), []string{"one.xlsx"}, [][]byte{[]byte("PKfile")})
	response := yearbookRequest(yearbookRawDeadlineRouter(manager), "POST", "/tools/yearbook/jobs", "alice", body, contentType)
	if response.Code != 503 || called.Load() || len(yearbookUploadSlots) != 0 {
		t.Fatal("A connection without deadline support must fail closed and release its slot", response.Code)
	}
}

type yearbookDeadlineRecorder struct {
	*httptest.ResponseRecorder
	deadlines []time.Time
}

func (w *yearbookDeadlineRecorder) SetReadDeadline(deadline time.Time) error {
	w.deadlines = append(w.deadlines, deadline)
	return nil
}

func TestYearbookUploadClearsDeadlineOnlyAfterCompleteBody(t *testing.T) {
	manager := yearbook.NewManager(func(context.Context, yearbook.Request, func(yearbook.Progress)) (yearbook.RunOutput, error) {
		return yearbook.RunOutput{Data: []byte("PK\x03\x04fixture")}, nil
	})
	defer manager.Close()
	body, contentType := yearbookForm("single", strings.Repeat("a", 32), []string{"one.xlsx"}, [][]byte{[]byte("PKfile")})
	request := httptest.NewRequest("POST", "/tools/yearbook/jobs", body)
	request.Header.Set("Content-Type", contentType)
	response := &yearbookDeadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
	yearbookRawDeadlineRouter(manager).ServeHTTP(response, request)
	if response.Code != 202 || len(response.deadlines) != 2 || response.deadlines[0].IsZero() || !response.deadlines[1].IsZero() {
		t.Fatal("Successful upload must set and then clear the socket deadline", response.Code, response.deadlines)
	}
}

func TestYearbookUploadTimeoutReleasesSlotWithoutCreatingJob(t *testing.T) {
	for _, kind := range []string{"stalled-body", "trickle-body", "stalled-epilogue"} {
		t.Run(kind, func(t *testing.T) {
			var calls atomic.Int32
			manager := yearbook.NewManager(func(context.Context, yearbook.Request, func(yearbook.Progress)) (yearbook.RunOutput, error) {
				calls.Add(1)
				return yearbook.RunOutput{Data: []byte("PK\x03\x04fixture")}, nil
			})
			defer manager.Close()
			router := yearbookRouter(manager, 500*time.Millisecond)
			server := httptest.NewServer(router)
			defer server.Close()
			var prefix bytes.Buffer
			writer := multipart.NewWriter(&prefix)
			manifest, _ := json.Marshal(map[string]any{"mode": "single", "numbered": true,
				"request_id": strings.Repeat("a", 32), "paths": []string{"one.xlsx"}})
			writer.WriteField("manifest", string(manifest))
			part, _ := writer.CreateFormFile("files", "one.xlsx")
			if kind == "stalled-epilogue" {
				part.Write([]byte("PKfile"))
				writer.Close()
			}
			reader, pipe := io.Pipe()
			defer pipe.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			request, _ := http.NewRequestWithContext(ctx, "POST", server.URL+"/tools/yearbook/jobs", reader)
			request.Header.Set("X-User", "alice")
			request.Header.Set("Content-Type", writer.FormDataContentType())
			if kind == "stalled-epilogue" {
				request.ContentLength = int64(prefix.Len() + 16)
			}
			type reply struct {
				response *http.Response
				err      error
			}
			done := make(chan reply, 1)
			go func() {
				response, err := server.Client().Do(request)
				done <- reply{response, err}
			}()
			if _, err := pipe.Write(prefix.Bytes()); err != nil {
				t.Fatal(err)
			}
			for until := time.Now().Add(time.Second); len(yearbookUploadSlots) == 0; {
				if time.Now().After(until) {
					t.Fatal("Upload never acquired its slot")
				}
				time.Sleep(time.Millisecond)
			}
			body, contentType := yearbookForm("single", strings.Repeat("b", 32), []string{"two.xlsx"}, [][]byte{[]byte("PKfile")})
			if response := yearbookRequest(router, "POST", "/tools/yearbook/jobs", "bob", body, contentType); response.Code != 429 {
				t.Fatal("The bounded upload slot must remain exclusive until timeout", response.Code)
			}
			if kind == "trickle-body" {
				for i := 0; i < 3; i++ {
					time.Sleep(80 * time.Millisecond)
					if _, err := pipe.Write([]byte("x")); err != nil {
						t.Fatal(err)
					}
				}
			}
			select {
			case result := <-done:
				if result.err != nil {
					t.Fatal("Expected a bounded HTTP 408 response", result.err)
				}
				text, _ := io.ReadAll(result.response.Body)
				result.response.Body.Close()
				if result.response.StatusCode != 408 || !result.response.Close || !bytes.Contains(text, []byte("上传超时")) {
					t.Fatal("Missing actionable timeout/connection close", result.response.StatusCode, string(text))
				}
			case <-ctx.Done():
				t.Fatal("Server failed to enforce its upload deadline")
			}
			if calls.Load() != 0 || len(yearbookUploadSlots) != 0 {
				t.Fatal("Timed-out uploads must not create jobs or retain the global upload slot")
			}
			body, contentType = yearbookForm("single", strings.Repeat("c", 32), []string{"two.xlsx"}, [][]byte{[]byte("PKfile")})
			if response := yearbookRequest(router, "POST", "/tools/yearbook/jobs", "bob", body, contentType); response.Code != 202 {
				t.Fatal("Another owner could not upload after timeout", response.Code, response.Body.String())
			}
		})
	}
}
