package user

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const RevokedCredentialCollection = "revoked_credentials"

// No TTL: historical JWTs can have no exp claim. Expiring a fingerprint at the
// API token's deadline could resurrect it as an old login session afterwards.
func legacyRevocationMarker(digest string, now time.Time) (bson.M, error) {
	decoded, err := hex.DecodeString(digest)
	if err != nil || len(decoded) != sha256.Size || hex.EncodeToString(decoded) != digest {
		return nil, errors.New("invalid legacy credential digest")
	}
	seed := sha256.Sum256([]byte("crawlablite/legacy-revocation/" + digest))
	var id primitive.ObjectID
	copy(id[:], seed[:len(id)])
	return bson.M{"_id": id, "kind": "legacy", "token_hash": digest, "revoked_at": now.UTC(), "revocation_only": true}, nil
}

// RecordLegacyRevocations writes fail-closed guards BEFORE removing full token
// records. The independent blacklist contains only a digest and timestamp.
// A tiny compatibility fingerprint also protects v0.2.25 rollback: that version
// only understands revoked legacy rows in tokens. It contains no original ID,
// name, owner, password digest, permissions or plaintext and is never listed.
// Deterministic IDs make retries concurrent-safe; an unrelated ID collision
// fails rather than modifying the colliding record. No transaction is required
// on the standalone Mongo deployment. Partial failure never permits deletion.
func RecordLegacyRevocations(ctx context.Context, tokens *mongo.Collection, digests []string) error {
	now := time.Now().UTC()
	markers := map[string]bson.M{}
	for _, digest := range digests {
		marker, err := legacyRevocationMarker(digest, now)
		if err != nil {
			return err
		}
		markers[digest] = marker
	}
	for digest, marker := range markers {
		filter := bson.M{"_id": marker["_id"], "revocation_only": true, "kind": "legacy", "token_hash": digest}
		if _, err := tokens.UpdateOne(ctx, filter, bson.M{"$setOnInsert": marker}, options.Update().SetUpsert(true)); err != nil {
			return err
		}
		if _, err := tokens.Database().Collection(RevokedCredentialCollection).UpdateOne(ctx,
			bson.M{"_id": digest}, bson.M{"$setOnInsert": bson.M{"revoked_at": now}}, options.Update().SetUpsert(true)); err != nil {
			return err
		}
	}
	return nil
}

func credentialRevoked(ctx context.Context, tokens *mongo.Collection, digest string) (bool, error) {
	err := tokens.Database().Collection(RevokedCredentialCollection).FindOne(ctx, bson.M{"_id": digest}, options.FindOne().SetProjection(bson.M{"_id": 1})).Err()
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	return err == nil, err // Lookup failure must not become authentication success.
}
