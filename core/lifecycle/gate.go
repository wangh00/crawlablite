// Package lifecycle coordinates dispatch, metadata writes, ingestion and destructive
// maintenance on the single Master. Workers execute independently; claimed markers
// prevent deletion until cleanup acknowledgement.
package lifecycle

import "sync"

var Gate sync.RWMutex
