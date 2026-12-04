package resultsink

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"regexp"
	"sort"
	"unicode/utf8"
)

type MySQLOptions struct {
	UniqueBy    []string          `json:"unique_by"`
	UniqueScope string            `json:"unique_scope"`
	IndexFields []string          `json:"index_fields"`
	OnConflict  string            `json:"on_conflict"`
	FieldTypes  map[string]string `json:"field_types"`
}
type MySQLSaveResult struct {
	Version   int `json:"version"`
	Submitted int `json:"submitted"`
	Inserted  int `json:"inserted"`
	Skipped   int `json:"skipped"`
}
type mysqlPolicy struct {
	UniqueBy    []string          `json:"unique_by"`
	IndexFields []string          `json:"index_fields"`
	FieldTypes  map[string]string `json:"field_types"`
}

var businessField = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,62}$`)

func DecodeMySQLOptions(raw []byte) (MySQLOptions, error) {
	var o MySQLOptions
	if len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return o, errors.New("mysql_options is required")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&o); err != nil {
		return o, errors.New("invalid mysql_options")
	}
	if err := d.Decode(new(interface{})); err != io.EOF {
		return o, errors.New("invalid mysql_options trailing data")
	}
	return o, o.Validate()
}
func (o *MySQLOptions) Validate() error {
	if o.UniqueScope == "" {
		o.UniqueScope = "task"
	}
	if o.OnConflict == "" {
		o.OnConflict = "error"
	}
	if o.UniqueScope != "task" || (o.OnConflict != "error" && o.OnConflict != "skip") || (o.OnConflict == "skip" && len(o.UniqueBy) == 0) {
		return errors.New("only task-scoped uniqueness and error/skip conflicts are supported")
	}
	used := map[string]bool{}
	for _, group := range [][]string{o.UniqueBy, o.IndexFields} {
		seen := map[string]bool{}
		if len(group) > 8 {
			return errors.New("at most eight fields are supported")
		}
		for _, k := range group {
			if !businessField.MatchString(k) || k == "data" || k == "created_ts" || seen[k] {
				return errors.New("invalid, reserved or repeated business field")
			}
			seen[k] = true
			used[k] = true
		}
	}
	if len(used) > 8 {
		return errors.New("at most eight configured fields are supported")
	}
	for k, t := range o.FieldTypes {
		if !used[k] || (t != "string" && t != "number") {
			return errors.New("field_types requires configured string/number fields")
		}
	}
	types := map[string]string{}
	for k := range used {
		types[k] = o.FieldTypes[k]
		if types[k] == "" {
			types[k] = "string"
		}
	}
	o.FieldTypes = types
	o.UniqueBy = append([]string{}, o.UniqueBy...)
	o.IndexFields = append([]string{}, o.IndexFields...)
	sort.Strings(o.IndexFields)
	return nil
}
func (o MySQLOptions) policy() mysqlPolicy {
	return mysqlPolicy{o.UniqueBy, o.IndexFields, o.FieldTypes}
}
func (p mysqlPolicy) options() MySQLOptions {
	return MySQLOptions{p.UniqueBy, "task", p.IndexFields, "error", p.FieldTypes}
}
func validateMySQLRecords(records []map[string]interface{}, o MySQLOptions) error {
	unique := map[string]bool{}
	for _, k := range o.UniqueBy {
		unique[k] = true
	}
	indexed := map[string]bool{}
	for _, k := range o.IndexFields {
		indexed[k] = true
	}
	for _, r := range records {
		if r == nil {
			return errors.New("result records must be objects")
		}
		if _, ok := r["_id"]; ok {
			return errors.New("_id is reserved")
		}
		for k, t := range o.FieldTypes {
			v := r[k]
			if v == nil {
				if unique[k] {
					return errors.New("unique fields must be present and non-null")
				}
				continue
			}
			if t == "string" {
				s, ok := v.(string)
				if !ok || (unique[k] && s == "") {
					return errors.New("configured string/unique field is invalid")
				}
				if indexed[k] && utf8.RuneCountInString(s) > 191 {
					return errors.New("indexed string exceeds 191 characters")
				}
			} else {
				switch n := v.(type) {
				case float64:
					if math.IsNaN(n) || math.IsInf(n, 0) || math.Abs(n) > 9007199254740991 {
						return errors.New("invalid indexed number")
					}
				case int:
					if float64(n) > 9007199254740991 || float64(n) < -9007199254740991 {
						return errors.New("invalid indexed number")
					}
				default:
					return errors.New("configured number field must be a JSON number")
				}
			}
		}
	}
	return nil
}
