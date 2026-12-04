package controllers

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/user"
	db "crawlablite.local/db/mongo"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestTokenDeleteIntegration(t *testing.T) {
	const uri = "mongodb://127.0.0.1:37023"
	if os.Getenv("CRAWLABLITE_TEST_TOKEN_DELETE_MONGO") != uri {
		t.Skip("isolated token-delete fixture disabled")
	}
	viper.Set("mongo.uri", uri)
	viper.Set("mongo.db", "crawlablite_token_delete_fixture_26")
	viper.Set("auth.disabled", false)
	viper.Set("workspace", t.TempDir())
	keyPath := filepath.Join(t.TempDir(), "api-jwt.key")
	t.Setenv("CRAWLABLITE_AUTH_JWT_KEY_FILE", keyPath)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	client, err := db.GetMongoClient()
	if err != nil {
		t.Fatal(err)
	}
	database := client.Database("crawlablite_token_delete_fixture_26")
	names, err := database.ListCollectionNames(ctx, bson.M{})
	if err != nil || len(names) != 0 {
		t.Fatal("fixture database must be empty", err)
	}
	defer database.Drop(context.Background())
	actors := map[string]primitive.ObjectID{"admin": primitive.NewObjectID(), "member": primitive.NewObjectID(), "other": primitive.NewObjectID()}
	for name, id := range actors {
		role := "normal"
		if name == "admin" {
			role = "admin"
		}
		if _, err = database.Collection("users").InsertOne(ctx, bson.M{"_id": id, "username": name, "password": "fixture-password-hash", "role": role}); err != nil {
			t.Fatal(err)
		}
	}
	auth, err := user.GetUserServiceV2()
	if err != nil {
		t.Fatal(err)
	}
	credentials := map[string]string{}
	for name, id := range actors {
		u, e := service.NewModelServiceV2[models.UserV2]().GetById(id)
		if e != nil {
			t.Fatal(e)
		}
		credentials[name], e = auth.MakeToken(u)
		if e != nil {
			t.Fatal(e)
		}
	}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	if err = InitRoutes(router); err != nil {
		t.Fatal(err)
	}
	request := func(actor, method, path string, body any, want int) map[string]any {
		t.Helper()
		data, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, bytes.NewReader(data))
		r.Header.Set("Content-Type", "application/json")
		if credentials[actor] != "" {
			r.Header.Set("Authorization", credentials[actor])
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s actor=%s status=%d want=%d body=%s", method, path, actor, w.Code, want, w.Body.String())
		}
		var out map[string]any
		if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil {
			t.Fatal(e)
		}
		return out
	}
	create := func(actor, name string) (string, string) {
		t.Helper()
		data := request(actor, "POST", "/tokens", bson.M{"name": name}, 200)["data"].(map[string]any)
		return data["record"].(map[string]any)["_id"].(string), data["token"].(string)
	}
	count := func(id string) int64 {
		oid, _ := primitive.ObjectIDFromHex(id)
		n, e := database.Collection("tokens").CountDocuments(ctx, bson.M{"_id": oid})
		if e != nil {
			t.Fatal(e)
		}
		return n
	}
	a, raw := create("member", "delete-active")
	credentials["api"] = raw
	request("api", "GET", "/integrations/context", nil, 200)
	request("", "DELETE", "/tokens/"+a, nil, 401)
	request("other", "DELETE", "/tokens/"+a, nil, 403)
	request("api", "DELETE", "/tokens/"+a, nil, 403)
	if count(a) != 1 {
		t.Fatal("unauthorized deletion")
	}
	request("member", "DELETE", "/tokens/"+a, nil, 200)
	if count(a) != 0 {
		t.Fatal("opaque full record retained")
	}
	request("api", "GET", "/integrations/context", nil, 401)
	request("member", "GET", "/tokens/"+a, nil, 403)
	request("admin", "GET", "/tokens/"+a, nil, 404)
	request("admin", "DELETE", "/tokens/"+a, nil, 404)
	if n, _ := database.Collection(user.RevokedCredentialCollection).CountDocuments(ctx, bson.M{}); n != 0 {
		t.Fatal("opaque token wrote unnecessary blacklist")
	}

	revoked, revokedRaw := create("member", "revoke-then-delete")
	credentials["api-revoked"] = revokedRaw
	request("member", "POST", "/tokens/"+revoked+"/revoke", bson.M{}, 200)
	if count(revoked) != 1 {
		t.Fatal("revoke unexpectedly deleted record")
	}
	request("api-revoked", "GET", "/integrations/context", nil, 401)
	request("member", "DELETE", "/tokens/"+revoked, nil, 200)
	if count(revoked) != 0 {
		t.Fatal("revoked record not deleted")
	}
	b, _ := create("member", "batch-own")
	c, _ := create("other", "batch-other")
	request("member", "DELETE", "/tokens", bson.M{"ids": []string{b, c}}, 403)
	if count(b) != 1 || count(c) != 1 {
		t.Fatal("mixed-owner batch partially deleted")
	}
	request("admin", "DELETE", "/tokens", bson.M{"ids": []string{b, b}}, 400)
	request("admin", "DELETE", "/tokens", bson.M{"ids": []string{}}, 400)
	request("admin", "DELETE", "/tokens", bson.M{"ids": []string{b, c}}, 200)
	if count(b)+count(c) != 0 {
		t.Fatal("authorized batch did not delete both")
	}

	key, _ := os.ReadFile(keyPath)
	legacy := func(name string) (string, primitive.ObjectID) {
		t.Helper()
		signed := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"id": actors["member"].Hex(), "username": "member", "nbf": time.Now().Add(-time.Minute).Unix(), "fixture": name})
		value, e := signed.SignedString([]byte(hex.EncodeToString(key)))
		if e != nil {
			t.Fatal(e)
		}
		id := primitive.NewObjectID()
		expires := time.Now().Add(time.Hour)
		_, e = database.Collection("tokens").InsertOne(ctx, bson.M{"_id": id, "name": name, "kind": "legacy", "scope": "full", "created_by": actors["member"], "token_hash": user.CredentialDigest(value), "password_digest": user.CredentialDigest("fixture-password-hash"), "expires_at": expires})
		if e != nil {
			t.Fatal(e)
		}
		return value, id
	}
	lraw, lid := legacy("historical-without-exp")
	credentials["legacy"] = lraw
	request("legacy", "GET", "/integrations/context", nil, 200)
	var twin bson.M
	if err = database.Collection("tokens").FindOne(ctx, bson.M{"_id": lid}).Decode(&twin); err != nil {
		t.Fatal(err)
	}
	twinID := primitive.NewObjectID()
	twin["_id"] = twinID
	twin["name"] = "duplicate-legacy"
	if _, err = database.Collection("tokens").InsertOne(ctx, twin); err != nil {
		t.Fatal(err)
	}
	request("member", "DELETE", "/tokens/"+lid.Hex(), nil, 200)
	if count(lid.Hex()) != 0 || count(twinID.Hex()) != 1 {
		t.Fatal("deleted wrong legacy records")
	}
	request("legacy", "GET", "/integrations/context", nil, 401)
	var twinAfter models.TokenV2
	database.Collection("tokens").FindOne(ctx, bson.M{"_id": twinID}).Decode(&twinAfter)
	if twinAfter.RevokedAt == nil {
		t.Fatal("same-value twin appears active")
	}
	request("member", "DELETE", "/tokens/"+twinID.Hex(), nil, 200)
	for _, actor := range []string{"admin", "member"} {
		out := request(actor, "GET", "/tokens?all=true", nil, 200)
		if len(out["data"].([]any)) != 0 || out["total"].(float64) != 0 {
			t.Fatal("internal fingerprint leaked into list", out)
		}
	}
	digest := user.CredentialDigest(lraw)
	var denied bson.M
	if err = database.Collection(user.RevokedCredentialCollection).FindOne(ctx, bson.M{"_id": digest}).Decode(&denied); err != nil || len(denied) != 2 {
		t.Fatal("blacklist metadata is not minimal", denied, err)
	}
	var marker bson.M
	if err = database.Collection("tokens").FindOne(ctx, bson.M{"revocation_only": true, "token_hash": digest}).Decode(&marker); err != nil || len(marker) != 5 {
		t.Fatal("compatibility fingerprint is not minimal", marker, err)
	}
	markerID := marker["_id"].(primitive.ObjectID)
	request("admin", "GET", "/tokens/"+markerID.Hex(), nil, 404)
	request("admin", "DELETE", "/tokens/"+markerID.Hex(), nil, 404)
	request("admin", "POST", "/tokens/"+markerID.Hex()+"/revoke", bson.M{}, 404)
	request("admin", "GET", "/tokens?conditions=[{\"key\":\"revocation_only\",\"op\":\"eq\",\"value\":true}]", nil, 200)
	if _, err = database.Collection("tokens").DeleteOne(ctx, bson.M{"_id": markerID}); err != nil {
		t.Fatal(err)
	}
	request("legacy", "GET", "/integrations/context", nil, 401) // blacklist alone blocks JWT session fallback
	if _, err = database.Collection("tokens").InsertOne(ctx, marker); err != nil {
		t.Fatal(err)
	}
	if err = database.Collection(user.RevokedCredentialCollection).Drop(ctx); err != nil {
		t.Fatal(err)
	}
	request("legacy", "GET", "/integrations/context", nil, 401) // compatibility marker alone protects rollback
	if err = user.RecordLegacyRevocations(ctx, database.Collection("tokens"), []string{digest}); err != nil {
		t.Fatal(err)
	}

	badRaw, badID := legacy("injected-blacklist-write-failure")
	credentials["legacy-failure"] = badRaw
	if err = database.RunCommand(ctx, bson.D{{Key: "collMod", Value: user.RevokedCredentialCollection}, {Key: "validator", Value: bson.M{"never_allowed": bson.M{"$exists": true}}}, {Key: "validationLevel", Value: "strict"}}).Err(); err != nil {
		t.Fatal(err)
	}
	request("member", "DELETE", "/tokens/"+badID.Hex(), nil, 500)
	if count(badID.Hex()) != 1 {
		t.Fatal("full record deleted despite guard write failure")
	}
	request("legacy-failure", "GET", "/integrations/context", nil, 401)
	if err = database.RunCommand(ctx, bson.D{{Key: "collMod", Value: user.RevokedCredentialCollection}, {Key: "validator", Value: bson.M{}}}).Err(); err != nil {
		t.Fatal(err)
	}
	request("member", "DELETE", "/tokens/"+badID.Hex(), nil, 200)
	request("legacy-failure", "GET", "/integrations/context", nil, 401)
	request("member", "GET", "/integrations/context", nil, 200)
	request("admin", "GET", "/integrations/context", nil, 200)
	fmt.Println("PASS: real JWT + ACL; active/revoked/batch physical delete; hidden minimal legacy fingerprints; twins revoked; no fallback resurrection; old validation compatibility; failed guard write leaves full record and denies credential; retry; independent sessions survive")
}
