package bboltrepo

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/JLugagne/chklist/internal/feature/domain"
	featurerepo "github.com/JLugagne/chklist/internal/feature/domain/repositories/feature"
	bbolt "go.etcd.io/bbolt"
)

// FeatureRepo implements featurerepo.Repository using bbolt.
type FeatureRepo struct {
	db *bbolt.DB
}

// NewFeatureRepo creates a new FeatureRepo backed by the given bbolt DB.
func NewFeatureRepo(db *bbolt.DB) *FeatureRepo {
	return &FeatureRepo{db: db}
}

// Compile-time interface check.
var _ featurerepo.Repository = (*FeatureRepo)(nil)

func (r *FeatureRepo) Save(_ context.Context, f domain.Feature) error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(BucketFeatures))
		data, err := json.Marshal(f)
		if err != nil {
			return fmt.Errorf("marshal feature: %w", err)
		}
		return bucket.Put([]byte(f.ID), data)
	})
}

func (r *FeatureRepo) FindByID(_ context.Context, id string) (domain.Feature, error) {
	var f domain.Feature
	err := r.db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(BucketFeatures))
		data := bucket.Get([]byte(id))
		if data == nil {
			return featurerepo.ErrNotFound
		}
		return json.Unmarshal(data, &f)
	})
	return f, err
}

func (r *FeatureRepo) FindAll(_ context.Context) ([]domain.Feature, error) {
	features := []domain.Feature{}
	err := r.db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(BucketFeatures))
		return bucket.ForEach(func(_, v []byte) error {
			var f domain.Feature
			if err := json.Unmarshal(v, &f); err != nil {
				return err
			}
			features = append(features, f)
			return nil
		})
	})
	return features, err
}

func (r *FeatureRepo) Delete(_ context.Context, id string) error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(BucketFeatures))
		if bucket.Get([]byte(id)) == nil {
			return featurerepo.ErrNotFound
		}
		return bucket.Delete([]byte(id))
	})
}

func (r *FeatureRepo) RemoveParentIDFromAll(_ context.Context, parentID string) error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(BucketFeatures))
		return bucket.ForEach(func(k, v []byte) error {
			var f domain.Feature
			if err := json.Unmarshal(v, &f); err != nil {
				return err
			}
			if !slices.Contains(f.ParentIDs, parentID) {
				return nil
			}
			filtered := f.ParentIDs[:0]
			for _, pid := range f.ParentIDs {
				if pid != parentID {
					filtered = append(filtered, pid)
				}
			}
			f.ParentIDs = filtered
			data, err := json.Marshal(f)
			if err != nil {
				return fmt.Errorf("marshal feature: %w", err)
			}
			return bucket.Put(k, data)
		})
	})
}
