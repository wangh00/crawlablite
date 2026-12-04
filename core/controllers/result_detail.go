package controllers

import (
	"crawlablite.local/core/resultsink"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"regexp"
	"strings"
)

func resultItem(c *gin.Context, taskScope bool) {
	sink, tid, err := resolveResultSink(c, taskScope)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	row, err := resultsink.ReadResult(c.Request.Context(), sink, tid, c.Param("item_id"))
	if errors.Is(err, resultsink.ErrResultNotFound) {
		HandleErrorNotFound(c, err)
		return
	}
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	if e := memberCanReadResult(c, tid, row); e != nil {
		accessError(c, e)
		return
	}
	HandleSuccessWithData(c, row)
}
func GetTaskDataItem(c *gin.Context)   { resultItem(c, true) }
func GetSpiderDataItem(c *gin.Context) { resultItem(c, false) }

// A typed flat-field filter: 24-hex business strings remain strings; contains is literal.
func resultQuickFilter(field, op, value string, sql bool) (bson.M, error) {
	if field == "" {
		return bson.M{}, nil
	}
	if len(field) > 200 || strings.HasPrefix(field, "$") || strings.ContainsAny(field, ".\x00") {
		return nil, errors.New("filter requires a flat field name")
	}
	if len(value) > 2048 {
		return nil, errors.New("filter value is too long")
	}
	var v interface{}
	if err := json.Unmarshal([]byte(value), &v); err != nil {
		return nil, errors.New("filter value must be JSON")
	}
	switch v.(type) {
	case nil, string, bool, float64:
	default:
		return nil, errors.New("filter value must be a scalar")
	}
	if field == "_id" || field == "_tid" {
		s, ok := v.(string)
		if !ok {
			return nil, errors.New("id filter requires an ObjectID string")
		}
		id, e := primitive.ObjectIDFromHex(s)
		if e != nil {
			return nil, e
		}
		v = id
	}
	switch op {
	case "eq":
		return bson.M{field: v}, nil
	case "ne", "gt", "gte", "lt", "lte":
		return bson.M{field: bson.M{"$" + op: v}}, nil
	case "contains":
		s, ok := v.(string)
		if !ok || len(s) > 200 || field == "_id" || field == "_tid" {
			return nil, errors.New("contains requires a text value of at most 200 bytes")
		}
		if sql {
			return bson.M{field: bson.M{"$contains": s}}, nil
		}
		return bson.M{field: bson.M{"$regex": regexp.QuoteMeta(s), "$options": "i"}}, nil
	default:
		return nil, errors.New("unsupported filter operator")
	}
}
