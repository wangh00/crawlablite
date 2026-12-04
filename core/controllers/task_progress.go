package controllers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/taskprogress"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// These private fields deliberately do not belong to the generic Task model.
// Neither ordinary Task GETs nor worker model RPCs expose execution credentials.
type progressSession struct {
	Attempt   string             `bson:"attempt"`
	TokenHash string             `bson:"token_hash"`
	NodeID    primitive.ObjectID `bson:"node_id"`
	StartedAt time.Time          `bson:"started_ts"`
}
type progressTask struct {
	ID       primitive.ObjectID  `bson:"_id"`
	Status   string              `bson:"status"`
	Claimed  bool                `bson:"execution_claimed"`
	NodeID   primitive.ObjectID  `bson:"node_id"`
	Session  *progressSession    `bson:"task_progress_session"`
	Progress *taskprogress.State `bson:"task_progress"`
}

func progressCollection() *mongo.Collection {
	return service.NewModelServiceV2[models.TaskV2]().GetCol().GetCollection()
}
func progressFailure(c *gin.Context, code int, message string) {
	HandleErrorNoPrint(code, c, errors.New(message))
}
func progressCapabilities() gin.H {
	return gin.H{"schema_versions": []int{1}, "max_snapshot_bytes": taskprogress.MaxBytes,
		"min_interval_seconds": 2, "heartbeat_seconds": 10, "max_phases": taskprogress.MaxPhases}
}
func validProgressHex(value string, size int) bool {
	decoded, e := hex.DecodeString(value)
	return e == nil && len(decoded) == size && value == strings.ToLower(value)
}

// StartTaskProgress is a worker-only bootstrap. The runner generates the secret;
// only its SHA-256 digest crosses this endpoint or is persisted in MongoDB.
func StartTaskProgress(c *gin.Context) {
	fields, e := taskprogress.ReadObject(c.Request.Body, "task_id", "node_key", "attempt", "token_hash")
	if e != nil {
		progressFailure(c, 400, "invalid progress bootstrap")
		return
	}
	values := map[string]string{}
	for _, key := range []string{"task_id", "node_key", "attempt", "token_hash"} {
		var value string
		if json.Unmarshal(fields[key], &value) != nil || value == "" {
			progressFailure(c, 400, "invalid progress bootstrap")
			return
		}
		values[key] = value
	}
	id, e := primitive.ObjectIDFromHex(values["task_id"])
	if e != nil || !validProgressHex(values["attempt"], 16) || !validProgressHex(values["token_hash"], 32) {
		progressFailure(c, 400, "invalid progress bootstrap")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	node, e := service.NewModelServiceV2[models.NodeV2]().GetOneContext(ctx, bson.M{"key": values["node_key"], "active": true, "enabled": true}, nil)
	if errors.Is(e, mongo.ErrNoDocuments) {
		progressFailure(c, 403, "progress worker is unavailable")
		return
	}
	if e != nil {
		progressFailure(c, 503, "progress service unavailable")
		return
	}
	query := bson.M{"_id": id, "status": "running", "execution_claimed": true, "node_id": node.Id}
	session := progressSession{Attempt: values["attempt"], TokenHash: values["token_hash"], NodeID: node.Id, StartedAt: time.Now().UTC()}
	query["task_progress_session"] = bson.M{"$exists": false}
	result, e := progressCollection().UpdateOne(ctx, query, bson.M{"$set": bson.M{"task_progress_session": session}, "$unset": bson.M{"task_progress": ""}})
	if e != nil {
		progressFailure(c, 503, "progress service unavailable")
		return
	}
	if result.MatchedCount == 0 {
		// A lost bootstrap response can be retried by the same runner, but a
		// different process cannot replace the current execution's capability.
		delete(query, "task_progress_session")
		query["task_progress_session.attempt"] = session.Attempt
		query["task_progress_session.token_hash"] = session.TokenHash
		if e = progressCollection().FindOne(ctx, query, options.FindOne().SetProjection(bson.M{"_id": 1})).Err(); e != nil {
			if errors.Is(e, mongo.ErrNoDocuments) {
				progressFailure(c, 409, "task has no matching active execution")
			} else {
				progressFailure(c, 503, "progress service unavailable")
			}
			return
		}
	}
	HandleSuccessWithData(c, progressCapabilities())
}

func authenticateProgress(c *gin.Context, ctx context.Context) (*progressTask, bool) {
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	header := c.GetHeader("Authorization")
	if e != nil || !strings.HasPrefix(header, "Bearer ") || !validProgressHex(strings.TrimPrefix(header, "Bearer "), 32) {
		progressFailure(c, 401, "execution progress capability required")
		return nil, false
	}
	digest := sha256.Sum256([]byte(strings.TrimPrefix(header, "Bearer ")))
	var row progressTask
	e = progressCollection().FindOne(ctx, bson.M{"_id": id, "task_progress_session.token_hash": hex.EncodeToString(digest[:])},
		options.FindOne().SetProjection(bson.M{"status": 1, "execution_claimed": 1, "node_id": 1, "task_progress_session": 1, "task_progress": 1})).Decode(&row)
	if errors.Is(e, mongo.ErrNoDocuments) {
		progressFailure(c, 401, "execution progress capability required")
		return nil, false
	}
	if e != nil {
		progressFailure(c, 503, "progress service unavailable")
		return nil, false
	}
	if row.Status != "running" || !row.Claimed || row.Session == nil || row.Session.NodeID != row.NodeID {
		progressFailure(c, 410, "task execution no longer accepts progress")
		return nil, false
	}
	return &row, true
}

// GetTaskProgressCapabilities performs real protocol negotiation, not an SDK
// import/version guess. The execution token grants no other platform access.
func GetTaskProgressCapabilities(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	if _, ok := authenticateProgress(c, ctx); !ok {
		return
	}
	HandleSuccessWithData(c, progressCapabilities())
}

func PostTaskProgress(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	row, ok := authenticateProgress(c, ctx)
	if !ok {
		return
	}
	snapshot, e := taskprogress.Decode(c.Request.Body)
	if e != nil {
		code := http.StatusBadRequest
		if errors.Is(e, taskprogress.ErrTooLarge) {
			code = http.StatusRequestEntityTooLarge
		}
		progressFailure(c, code, e.Error())
		return
	}
	state, accepted, e := taskprogress.Apply(row.Progress, snapshot, time.Now())
	if e != nil {
		code := http.StatusConflict
		if errors.Is(e, taskprogress.ErrRateLimit) {
			code = http.StatusTooManyRequests
			c.Header("Retry-After", "2")
		}
		if errors.Is(e, taskprogress.ErrInvalid) {
			code = http.StatusBadRequest
		}
		progressFailure(c, code, e.Error())
		return
	}
	if !accepted {
		HandleSuccessWithData(c, gin.H{"accepted": false, "sequence": state.Snapshot.Sequence})
		return
	}
	// State, capability, node binding and terminal status share one document and
	// one atomic predicate. A cancellation or concurrent report cannot be undone.
	query := bson.M{"_id": row.ID, "status": "running", "execution_claimed": true, "node_id": row.NodeID,
		"task_progress_session.attempt": row.Session.Attempt, "task_progress_session.token_hash": row.Session.TokenHash}
	if row.Progress == nil {
		query["task_progress"] = bson.M{"$exists": false}
	} else {
		query["task_progress.snapshot.sequence"] = row.Progress.Snapshot.Sequence
	}
	result, e := progressCollection().UpdateOne(ctx, query, bson.M{"$set": bson.M{"task_progress": state}})
	if e != nil {
		progressFailure(c, 503, "progress service unavailable")
		return
	}
	if result.MatchedCount == 0 {
		progressFailure(c, 409, "task execution or progress changed; refresh before retrying")
		return
	}
	HandleSuccessWithData(c, gin.H{"accepted": true, "sequence": snapshot.Sequence})
}

// GetTaskProgress is an ordinary authenticated read, protected by the existing
// task ownership, collaborator and API-token spider-scope middleware.
func GetTaskProgress(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil {
		progressFailure(c, 400, "invalid task id")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	var row struct {
		Status   string        `bson:"status"`
		Progress bson.RawValue `bson:"task_progress"`
	}
	e = progressCollection().FindOne(ctx, bson.M{"_id": id}, options.FindOne().SetProjection(bson.M{"status": 1, "task_progress": 1})).Decode(&row)
	if errors.Is(e, mongo.ErrNoDocuments) {
		progressFailure(c, 404, "task not found")
		return
	}
	if e != nil {
		progressFailure(c, 503, "progress service unavailable")
		return
	}
	// Removed pre-v1 experiments may have used this field with a different
	// shape. Do not reinterpret those records as verified v1 telemetry.
	HandleSuccessWithData(c, taskPanelView(row.Progress, row.Status, time.Now()))
}
