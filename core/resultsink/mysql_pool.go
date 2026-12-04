package resultsink

import (
	"context"
	models "crawlablite.local/core/models/models/v2"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type mysqlPoolItem struct {
	db          *sql.DB
	fingerprint [32]byte
	used        time.Time
}

var mysqlPools = struct {
	sync.Mutex
	items map[string]*mysqlPoolItem
}{items: map[string]*mysqlPoolItem{}}
var poolCleanup sync.Once

func pooledMySQL(ctx context.Context, ds *models.ResultDataSourceV2) (*sql.DB, error) {
	return pooledSQL(ctx, ds)
}

func pooledSQL(ctx context.Context, ds *models.ResultDataSourceV2) (*sql.DB, error) {
	if err := ValidateConfig(ds); err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(ds)
	fp := sha256.Sum256(append(raw, []byte("\x00"+ds.Password)...))
	key := ds.Type + ":" + ds.Id.Hex()
	if ds.Id.IsZero() {
		key += fmt.Sprintf(":%x", fp)
	}
	poolCleanup.Do(func() {
		go func() {
			ticker := time.NewTicker(time.Minute)
			for now := range ticker.C {
				mysqlPools.Lock()
				for k, p := range mysqlPools.items {
					if now.Sub(p.used) > 5*time.Minute {
						delete(mysqlPools.items, k)
						go p.db.Close()
					}
				}
				mysqlPools.Unlock()
			}
		}()
	})
	mysqlPools.Lock()
	if p := mysqlPools.items[key]; p != nil {
		if p.fingerprint == fp {
			p.used = time.Now()
			mysqlPools.Unlock()
			return p.db, nil
		}
		delete(mysqlPools.items, key)
		go p.db.Close()
	}
	if len(mysqlPools.items) >= 16 {
		var oldest string
		var t time.Time
		for k, p := range mysqlPools.items {
			if oldest == "" || p.used.Before(t) {
				oldest = k
				t = p.used
			}
		}
		p := mysqlPools.items[oldest]
		delete(mysqlPools.items, oldest)
		go p.db.Close()
	}
	mysqlPools.Unlock()
	db, err := Open(ctx, ds)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(1)
	db.SetConnMaxIdleTime(time.Minute)
	mysqlPools.Lock()
	defer mysqlPools.Unlock()
	if existing := mysqlPools.items[key]; existing != nil {
		if existing.fingerprint == fp {
			existing.used = time.Now()
			go db.Close()
			return existing.db, nil
		}
		go db.Close()
		return nil, fmt.Errorf("data source configuration changed; confirm the write outcome before retrying")
	}
	if len(mysqlPools.items) >= 16 {
		for k, p := range mysqlPools.items {
			delete(mysqlPools.items, k)
			go p.db.Close()
			break
		}
	}
	mysqlPools.items[key] = &mysqlPoolItem{db, fp, time.Now()}
	return db, nil
}
