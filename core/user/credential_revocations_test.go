package user

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	models "crawlablite.local/core/models/models/v2"
	"go.mongodb.org/mongo-driver/bson"
)

func TestLegacyRevocationFingerprintMinimalDeterministicAndFailClosed(t *testing.T) {
	digest := CredentialDigest("fixture-only-legacy-credential")
	now := time.Now().UTC()
	marker, err := legacyRevocationMarker(digest, now)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := legacyRevocationMarker(digest, now.Add(time.Hour))
	if len(marker) != 5 || marker["_id"] != again["_id"] || marker["token_hash"] != digest || marker["revocation_only"] != true {
		t.Fatal("fingerprint identity/shape")
	}
	for _, bad := range []string{"", "not-a-hash", strings.Repeat("A", 64), strings.Repeat("a", 63), strings.Repeat("a", 66)} {
		if _, err := legacyRevocationMarker(bad, now); err == nil {
			t.Fatal("bad fingerprint accepted")
		}
	}
	data, _ := bson.Marshal(marker)
	var row models.TokenV2
	if err = bson.Unmarshal(data, &row); err != nil {
		t.Fatal(err)
	}
	if !row.RevocationOnly || row.Name != "" || !row.CreatedBy.IsZero() || row.Scope != "" || row.PasswordDigest != "" || row.ExpiresAt != nil {
		t.Fatal("full metadata retained")
	}
	if ValidateAccessRecord(&row, &models.UserV2{}, "fixture-only-legacy-credential", now) == nil {
		t.Fatal("old-version validation accepted denial marker")
	}
	public, _ := json.Marshal(row)
	if strings.Contains(string(public), "revocation_only") || strings.Contains(string(public), digest) {
		t.Fatal("private fingerprint leaked")
	}
}
