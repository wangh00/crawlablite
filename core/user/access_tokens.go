package user

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongoDriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const AccessTokenContextKey = "crawlablite_access_token"
const AccessTokenPrefix = "clt_"
const LegacyTokenDays = 90

func CredentialDigest(value string) string {
	h := sha256.Sum256([]byte(value))
	return hex.EncodeToString(h[:])
}
func NormalizeAuthorization(value string) string {
	value = strings.TrimSpace(value)
	parts := strings.Fields(value)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}
	return value
}
func GenerateAccessCredential(id primitive.ObjectID) (string, error) {
	if id.IsZero() {
		return "", errors.New("invalid token ID")
	}
	random := make([]byte, 32)
	if _, e := rand.Read(random); e != nil {
		return "", e
	}
	return AccessTokenPrefix + id.Hex() + "." + base64.RawURLEncoding.EncodeToString(random), nil
}
func parseAccessID(raw string) (primitive.ObjectID, error) {
	parts := strings.Split(strings.TrimPrefix(raw, AccessTokenPrefix), ".")
	if len(parts) != 2 {
		return primitive.NilObjectID, errors.New("invalid access token")
	}
	id, e := primitive.ObjectIDFromHex(parts[0])
	if e != nil || id.IsZero() {
		return primitive.NilObjectID, errors.New("invalid access token")
	}
	secret, e := base64.RawURLEncoding.DecodeString(parts[1])
	if e != nil || len(secret) != 32 {
		return primitive.NilObjectID, errors.New("invalid access token")
	}
	return id, nil
}
func ValidateAccessRecord(t *models.TokenV2, u *models.UserV2, raw string, now time.Time) error {
	if t == nil || u == nil || t.CreatedBy != u.Id || t.RevokedAt != nil || t.ExpiresAt == nil || !now.Before(*t.ExpiresAt) {
		return errors.New("access token inactive")
	}
	if subtle.ConstantTimeCompare([]byte(t.TokenHash), []byte(CredentialDigest(raw))) != 1 ||
		subtle.ConstantTimeCompare([]byte(t.PasswordDigest), []byte(CredentialDigest(u.Password))) != 1 {
		return errors.New("access token invalidated")
	}
	if t.Kind != "api" && t.Kind != "legacy" {
		return errors.New("invalid access token kind")
	}
	if t.Scope != "read" && t.Scope != "run" && t.Scope != "manage" && t.Scope != "full" {
		return errors.New("invalid token scope")
	}
	return nil
}

// Retained revoked legacy rows are tombstones: deleting them could turn the JWT
// back into a valid legacy login session. New opaque tokens never fall back to JWT.
func (svc *ServiceV2) CheckAccessToken(raw string) (*models.UserV2, *models.TokenV2, error) {
	raw = NormalizeAuthorization(raw)
	if raw == "" || len(raw) > 4096 {
		return nil, nil, errors.New("invalid credential")
	}
	tokenSvc := service.NewModelServiceV2[models.TokenV2]()
	var rows []models.TokenV2
	var u *models.UserV2
	var e error
	if strings.HasPrefix(raw, AccessTokenPrefix) {
		id, e := parseAccessID(raw)
		if e != nil {
			return nil, nil, e
		}
		row, e := tokenSvc.GetById(id)
		if e != nil || row.Kind != "api" {
			return nil, nil, errors.New("access token not found")
		}
		rows = []models.TokenV2{*row}
		u, e = svc.modelSvc.GetById(row.CreatedBy)
	} else {
		u, e = svc.checkToken(raw)
		if e == nil {
			revoked, lookupErr := credentialRevoked(tokenSvc.GetCol().GetContext(), tokenSvc.GetCol().GetCollection(), CredentialDigest(raw))
			if lookupErr != nil {
				return nil, nil, lookupErr
			}
			if revoked {
				return nil, nil, errors.New("credential deleted")
			}
			rows, e = tokenSvc.GetMany(bson.M{"token_hash": CredentialDigest(raw), "kind": "legacy"}, nil)
		}
	}
	if e != nil {
		return nil, nil, e
	}
	if len(rows) == 0 {
		// Do not let deletion racing the first lookup fall back to a session.
		revoked, lookupErr := credentialRevoked(tokenSvc.GetCol().GetContext(), tokenSvc.GetCol().GetCollection(), CredentialDigest(raw))
		if lookupErr != nil {
			return nil, nil, lookupErr
		}
		if revoked {
			return nil, nil, errors.New("credential deleted")
		}
		return u, nil, nil
	} // pre-upgrade login session, not a persisted API token
	now := time.Now().UTC()
	// Same-second old JWTs can have duplicate records. Any revoked/expired twin
	// denies the credential; a remaining active twin must never bypass revocation.
	for i := range rows {
		if e = ValidateAccessRecord(&rows[i], u, raw, now); e != nil {
			return nil, nil, e
		}
	}
	ids := make([]primitive.ObjectID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.Id)
	}
	cutoff := now.Add(-time.Minute)
	col := tokenSvc.GetCol().GetCollection()
	_, _ = col.UpdateMany(tokenSvc.GetCol().GetContext(), bson.M{
		"_id": bson.M{"$in": ids},
		"$or": bson.A{bson.M{"last_used_at": bson.M{"$exists": false}}, bson.M{"last_used_at": bson.M{"$lt": cutoff}}},
	}, bson.M{"$set": bson.M{"last_used_at": now}})
	return u, &rows[0], nil
}

// Idempotent conversion retains existing credentials for a bounded 90-day grace
// period, replaces plaintext with hashes, and never rotates the signing key.
func (svc *ServiceV2) migrateLegacyTokens() error {
	tokenSvc := service.NewModelServiceV2[models.TokenV2]()
	col := tokenSvc.GetCol().GetCollection()
	ctx := tokenSvc.GetCol().GetContext()
	cursor, e := col.Find(ctx, bson.M{"token": bson.M{"$type": "string", "$ne": ""}}, options.Find().SetBatchSize(100))
	if e != nil {
		return e
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		var old models.TokenV2
		if e = cursor.Decode(&old); e != nil {
			return e
		}
		now := time.Now().UTC()
		expires := now.Add(LegacyTokenDays * 24 * time.Hour)
		fields := bson.M{"token_hash": CredentialDigest(old.Token), "kind": "legacy", "prefix": "JWT…" + old.Token[len(old.Token)-min(6, len(old.Token)):], "scope": "full"}
		if old.ExpiresAt == nil {
			fields["expires_at"] = expires
		}
		u, err := svc.checkToken(old.Token)
		if err != nil || u == nil || u.Id != old.CreatedBy {
			fields["revoked_at"] = now
			fields["revoke_reason"] = "invalid_legacy"
		} else {
			fields["password_digest"] = CredentialDigest(u.Password)
		}
		if _, e = col.UpdateOne(ctx, bson.M{"_id": old.Id, "token": old.Token}, bson.M{"$set": fields, "$unset": bson.M{"token": ""}}); e != nil {
			return e
		}
	}
	if e = cursor.Err(); e != nil {
		return e
	}
	_, e = col.Indexes().CreateOne(ctx, mongoDriver.IndexModel{Keys: bson.D{{Key: "token_hash", Value: 1}}, Options: options.Index().SetName("token_hash_lookup")})
	return e
}

func RevokeUserAccessTokens(id primitive.ObjectID) error {
	svc := service.NewModelServiceV2[models.TokenV2]()
	now := time.Now().UTC()
	_, e := svc.GetCol().GetCollection().UpdateMany(svc.GetCol().GetContext(), bson.M{"created_by": id, "revoked_at": bson.M{"$exists": false}},
		bson.M{"$set": bson.M{"revoked_at": now, "revoke_reason": "password_changed"}})
	return e
}
