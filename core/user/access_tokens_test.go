package user

import (
	models "crawlablite.local/core/models/models/v2"
	"encoding/json"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"testing"
	"time"
)

func TestAccessCredentialRandomAndParser(t *testing.T) {
	id := primitive.NewObjectID()
	a, e := GenerateAccessCredential(id)
	if e != nil {
		t.Fatal(e)
	}
	b, e := GenerateAccessCredential(id)
	if e != nil {
		t.Fatal(e)
	}
	if a == b {
		t.Fatal("credentials reused")
	}
	got, e := parseAccessID(a)
	if e != nil || got != id {
		t.Fatal("valid credential rejected")
	}
	for _, raw := range []string{"clt_", "clt_" + id.Hex() + ".x", "clt_" + id.Hex() + ".not.valid", "clt_" + primitive.NilObjectID.Hex() + ".x"} {
		if _, e := parseAccessID(raw); e == nil {
			t.Fatal("malformed credential accepted")
		}
	}
	if NormalizeAuthorization("  Bearer "+a+" ") != a || NormalizeAuthorization(a) != a || NormalizeAuthorization("bearer "+a) != a {
		t.Fatal("header normalization")
	}
}
func TestAccessRecordExpiryRevocationAndPassword(t *testing.T) {
	id := primitive.NewObjectID()
	u := &models.UserV2{Password: "fixture-password-hash"}
	u.Id = id
	raw, e := GenerateAccessCredential(primitive.NewObjectID())
	if e != nil {
		t.Fatal(e)
	}
	now := time.Now().UTC()
	expiry := now.Add(time.Hour)
	valid := models.TokenV2{Kind: "api", Scope: "run", TokenHash: CredentialDigest(raw), PasswordDigest: CredentialDigest(u.Password), ExpiresAt: &expiry}
	valid.CreatedBy = id
	if e := ValidateAccessRecord(&valid, u, raw, now); e != nil {
		t.Fatal(e)
	}
	for _, mutate := range []func(*models.TokenV2){
		func(r *models.TokenV2) { r.RevokedAt = &now },
		func(r *models.TokenV2) { r.ExpiresAt = &now },
		func(r *models.TokenV2) { r.ExpiresAt = nil },
		func(r *models.TokenV2) { r.TokenHash = CredentialDigest("wrong") },
		func(r *models.TokenV2) { r.PasswordDigest = CredentialDigest("changed") },
		func(r *models.TokenV2) { r.CreatedBy = primitive.NewObjectID() },
		func(r *models.TokenV2) { r.Scope = "invalid" },
		func(r *models.TokenV2) { r.Kind = "invalid" },
	} {
		copy := valid
		mutate(&copy)
		if e := ValidateAccessRecord(&copy, u, raw, now); e == nil {
			t.Fatal("invalid token accepted")
		}
	}
	if e := ValidateAccessRecord(&valid, nil, raw, now); e == nil {
		t.Fatal("missing account accepted")
	}
}
func TestTokenSecretSerialization(t *testing.T) {
	row := models.TokenV2{Token: "fixture-raw-secret", TokenHash: "fixture-hash", PasswordDigest: "fixture-password-digest"}
	data, e := json.Marshal(row)
	if e != nil {
		t.Fatal(e)
	}
	var out map[string]any
	if e = json.Unmarshal(data, &out); e != nil {
		t.Fatal(e)
	}
	for _, key := range []string{"token", "token_hash", "password_digest", "TokenHash", "PasswordDigest"} {
		if _, ok := out[key]; ok {
			t.Fatal("secret field serialized", key)
		}
	}
	db, e := bson.Marshal(row)
	if e != nil {
		t.Fatal(e)
	}
	if len(db) == 0 {
		t.Fatal("missing persisted model")
	}
}
