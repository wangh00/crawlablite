package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

// Raw credentials are accepted only from pre-upgrade storage and never serialized.
type TokenV2 struct {
	any                  `collection:"tokens"`
	BaseModelV2[TokenV2] `bson:",inline"`
	Name                 string               `json:"name" bson:"name"`
	Token                string               `json:"-" bson:"token,omitempty"`
	TokenHash            string               `json:"-" bson:"token_hash,omitempty"`
	PasswordDigest       string               `json:"-" bson:"password_digest,omitempty"`
	Kind                 string               `json:"kind" bson:"kind,omitempty"`
	Prefix               string               `json:"prefix" bson:"prefix,omitempty"`
	Scope                string               `json:"scope" bson:"scope,omitempty"`
	SpiderIDs            []primitive.ObjectID `json:"spider_ids" bson:"spider_ids,omitempty"`
	ExpiresAt            *time.Time           `json:"expires_at,omitempty" bson:"expires_at,omitempty"`
	RevokedAt            *time.Time           `json:"revoked_at,omitempty" bson:"revoked_at,omitempty"`
	RevokeReason         string               `json:"revoke_reason,omitempty" bson:"revoke_reason,omitempty"`
	LastUsedAt           *time.Time           `json:"last_used_at,omitempty" bson:"last_used_at,omitempty"`
	RevocationOnly       bool                 `json:"-" bson:"revocation_only,omitempty"`
}
