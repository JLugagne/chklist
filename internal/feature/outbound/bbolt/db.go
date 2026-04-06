// Package bboltrepo implements the repository ports using bbolt (BoltDB).
// bbolt is an embedded key-value store — no external database process needed.
// Each entity type gets its own top-level bucket.
package bboltrepo

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	bbolt "go.etcd.io/bbolt"
)

const (
	// BucketFeatures is the top-level bbolt bucket name for Feature entities.
	BucketFeatures = "features"
	// BucketTasks is the top-level bbolt bucket name for Task entities.
	BucketTasks = "tasks"
)

// Open opens (or creates) the bbolt database at the given path.
// It creates the parent directory if absent (os.MkdirAll with 0755).
// It initialises the two required top-level buckets on first open.
// The caller is responsible for calling db.Close() when done.
func Open(path string, timeout time.Duration) (*bbolt.DB, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create db directory %q: %w", dir, err)
	}

	db, err := bbolt.Open(path, 0600, &bbolt.Options{Timeout: timeout})
	if err != nil {
		return nil, fmt.Errorf("open bbolt db at %q: %w", path, err)
	}

	if err := db.Update(func(tx *bbolt.Tx) error {
		for _, name := range []string{BucketFeatures, BucketTasks} {
			if _, err := tx.CreateBucketIfNotExists([]byte(name)); err != nil {
				return fmt.Errorf("create bucket %q: %w", name, err)
			}
		}
		return nil
	}); err != nil {
		db.Close()
		return nil, fmt.Errorf("init bbolt buckets: %w", err)
	}

	return db, nil
}
