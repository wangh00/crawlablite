package resultsink

import (
	models "crawlablite.local/core/models/models/v2"
	"encoding/json"
	"errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"reflect"
	"sort"
	"strings"
)

// CompileFilter binds both field names (JSON paths) and values. SQL identifiers are never user filter input.
// Supports flat JSON fields and basic comparisons; advanced Mongo/regex operators fail explicitly.
func CompileFilter(ds *models.ResultDataSourceV2, query bson.M, taskID primitive.ObjectID) (string, []interface{}, error) {
	return compileFilterWithPolicy(ds, query, taskID, nil)
}

func compileFilterWithPolicy(ds *models.ResultDataSourceV2, query bson.M, taskID primitive.ObjectID, policy *mysqlPolicy) (string, []interface{}, error) {
	b := filterBuilder{ds: ds, policy: policy}
	parts := []string{}
	if !taskID.IsZero() {
		parts = append(parts, "_tid="+b.bind(taskID.Hex()))
	}
	p, err := b.object(query, 0)
	if err != nil {
		return "", nil, err
	}
	if p != "" {
		parts = append(parts, p)
	}
	if len(parts) == 0 {
		return "", b.args, nil
	}
	return " WHERE " + strings.Join(parts, " AND "), b.args, nil
}

type filterBuilder struct {
	ds     *models.ResultDataSourceV2
	args   []interface{}
	policy *mysqlPolicy
}

func (b *filterBuilder) bind(v interface{}) string {
	b.args = append(b.args, v)
	return placeholder(b.ds, len(b.args))
}
func asMap(v interface{}) (bson.M, bool) {
	switch m := v.(type) {
	case bson.M:
		return m, true
	case map[string]interface{}:
		return bson.M(m), true
	}
	return nil, false
}
func (b *filterBuilder) expression(key string, text bool) (string, error) {
	if key == "_id" || key == "_tid" {
		return key, nil
	}
	if key == "" || len(key) > 200 || strings.ContainsAny(key, ".\x00") || strings.HasPrefix(key, "$") {
		return "", errors.New("SQL result filters only support flat JSON field names")
	}
	if b.ds.Type == "mysql" {
		if text && b.policy != nil && b.policy.FieldTypes[key] == "string" {
			for _, k := range b.policy.IndexFields {
				if k == key {
					return "`" + mysqlColumn(key) + "`", nil
				}
			}
		}
		raw, _ := json.Marshal(key)
		p := b.bind("$." + string(raw))
		expr := "JSON_EXTRACT(data," + p + ")"
		if text {
			expr = "JSON_UNQUOTE(" + expr + ")"
		}
		return expr, nil
	}
	op := " -> "
	if text {
		op = " ->> "
	}
	return "(data" + op + b.bind(key) + ")", nil
}
func (b *filterBuilder) compare(key, op string, v interface{}) (string, error) {
	if id, ok := v.(primitive.ObjectID); ok {
		v = id.Hex()
	}
	if b.ds.Type == "mysql" && b.policy != nil {
		for _, k := range b.policy.IndexFields {
			if k != key {
				continue
			}
			if _, ok := v.(string); ok && b.policy.FieldTypes[key] == "string" {
				return "`" + mysqlColumn(key) + "`" + op + b.bind(v), nil
			}
			switch v.(type) {
			case int, int32, int64, float32, float64:
				if b.policy.FieldTypes[key] == "number" {
					return "`" + mysqlColumn(key) + "`" + op + b.bind(v), nil
				}
			}
		}
	}
	expr, err := b.expression(key, false)
	if err != nil {
		return "", err
	}
	if key == "_id" || key == "_tid" {
		s, ok := v.(string)
		if !ok {
			return "", errors.New("_id/_tid filters require strings")
		}
		return expr + op + b.bind(s), nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return "", errors.New("invalid JSON filter value")
	}
	p := b.bind(string(raw))
	if b.ds.Type == "mysql" {
		p = "CAST(" + p + " AS JSON)"
	} else {
		p = p + "::jsonb"
	}
	return expr + op + p, nil
}
func (b *filterBuilder) object(m bson.M, depth int) (string, error) {
	if depth > 8 || len(b.args) > 200 {
		return "", errors.New("result filter is too complex")
	}
	parts := []string{}
	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := m[k]
		if k == "$and" || k == "$or" {
			rv := reflect.ValueOf(v)
			if !rv.IsValid() || (rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array) {
				return "", errors.New("invalid logical filter")
			}
			nested := []string{}
			for i := 0; i < rv.Len(); i++ {
				mm, ok := asMap(rv.Index(i).Interface())
				if !ok {
					return "", errors.New("invalid logical filter")
				}
				s, err := b.object(mm, depth+1)
				if err != nil {
					return "", err
				}
				if s != "" {
					nested = append(nested, "("+s+")")
				}
			}
			join := " AND "
			if k == "$or" {
				join = " OR "
			}
			if len(nested) > 0 {
				parts = append(parts, "("+strings.Join(nested, join)+")")
			}
			continue
		}
		if strings.HasPrefix(k, "$") {
			return "", errors.New("unsupported SQL result filter operator")
		}
		ops, isMap := asMap(v)
		if !isMap {
			s, e := b.compare(k, "=", v)
			if e != nil {
				return "", e
			}
			parts = append(parts, s)
			continue
		}
		opKeys := []string{}
		for op := range ops {
			opKeys = append(opKeys, op)
		}
		sort.Strings(opKeys)
		for _, op := range opKeys {
			val := ops[op]
			switch op {
			case "$eq", "$ne", "$gt", "$gte", "$lt", "$lte":
				symbol := map[string]string{"$eq": "=", "$ne": "<>", "$gt": ">", "$gte": ">=", "$lt": "<", "$lte": "<="}[op]
				s, e := b.compare(k, symbol, val)
				if e != nil {
					return "", e
				}
				parts = append(parts, s)
			case "$in", "$nin":
				// Typed task IDs are an internal ownership scope, never raw JSON filters.
				if ids, ok := val.([]primitive.ObjectID); ok && k == "_tid" && op == "$in" {
					if len(ids) > 10000 {
						return "", errors.New("task ownership scope is too large")
					}
					values := []string{}
					for _, id := range ids {
						if id.IsZero() {
							return "", errors.New("invalid ownership task ID")
						}
						values = append(values, b.bind(id.Hex()))
					}
					if len(values) == 0 {
						parts = append(parts, "FALSE")
					} else {
						parts = append(parts, "_tid IN ("+strings.Join(values, ",")+")")
					}
					continue
				}
				rv := reflect.ValueOf(val)
				if !rv.IsValid() || rv.Kind() != reflect.Slice || rv.Len() > 100 {
					return "", errors.New("IN filter requires an array of at most 100 values")
				}
				choices := []string{}
				for i := 0; i < rv.Len(); i++ {
					s, e := b.compare(k, "=", rv.Index(i).Interface())
					if e != nil {
						return "", e
					}
					choices = append(choices, s)
				}
				s := "FALSE"
				if len(choices) > 0 {
					s = "(" + strings.Join(choices, " OR ") + ")"
				}
				if op == "$nin" {
					s = "NOT (" + s + ")"
				}
				parts = append(parts, s)
			case "$contains":
				s, ok := val.(string)
				if !ok || len(s) > 200 {
					return "", errors.New("literal contains requires a string of at most 200 bytes")
				}
				expr, e := b.expression(k, true)
				if e != nil {
					return "", e
				}
				s = strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(s)
				parts = append(parts, "LOWER("+expr+") LIKE LOWER("+b.bind("%"+s+"%")+") ESCAPE '!'")
			case "$regex":
				s, ok := val.(string)
				if !ok || len(s) > 200 || strings.ContainsAny(s, `.*+?[](){}^$|\`) {
					return "", errors.New("SQL results support literal contains search, not advanced regular expressions")
				}
				expr, e := b.expression(k, true)
				if e != nil {
					return "", e
				}
				s = strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(s)
				expr = "LOWER(" + expr + ") LIKE LOWER(" + b.bind("%"+s+"%") + ") ESCAPE '!'"
				parts = append(parts, expr)
			case "$options":
				if val != "i" && val != "" {
					return "", errors.New("unsupported search options")
				}
			default:
				return "", errors.New("unsupported SQL result filter operator")
			}
		}
	}
	return strings.Join(parts, " AND "), nil
}
