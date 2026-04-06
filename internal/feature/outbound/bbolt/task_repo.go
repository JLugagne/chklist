package bboltrepo

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/JLugagne/chklist/internal/feature/domain"
	taskrepo "github.com/JLugagne/chklist/internal/feature/domain/repositories/task"
	bbolt "go.etcd.io/bbolt"
)

// TaskRepo implements taskrepo.Repository using bbolt.
type TaskRepo struct {
	db *bbolt.DB
}

// NewTaskRepo creates a new TaskRepo backed by the given bbolt DB.
func NewTaskRepo(db *bbolt.DB) *TaskRepo {
	return &TaskRepo{db: db}
}

// Compile-time interface check.
var _ taskrepo.Repository = (*TaskRepo)(nil)

func (r *TaskRepo) Save(_ context.Context, t domain.Task) error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(BucketTasks))
		data, err := json.Marshal(t)
		if err != nil {
			return fmt.Errorf("marshal task: %w", err)
		}
		return bucket.Put([]byte(t.ID), data)
	})
}

func (r *TaskRepo) FindByID(_ context.Context, id string) (domain.Task, error) {
	var t domain.Task
	err := r.db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(BucketTasks))
		data := bucket.Get([]byte(id))
		if data == nil {
			return taskrepo.ErrNotFound
		}
		return json.Unmarshal(data, &t)
	})
	return t, err
}

func (r *TaskRepo) FindByFeatureID(_ context.Context, featureID string) ([]domain.Task, error) {
	tasks := []domain.Task{}
	err := r.db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(BucketTasks))
		return bucket.ForEach(func(_, v []byte) error {
			var t domain.Task
			if err := json.Unmarshal(v, &t); err != nil {
				return err
			}
			if t.FeatureID == featureID {
				tasks = append(tasks, t)
			}
			return nil
		})
	})
	return tasks, err
}

func (r *TaskRepo) FindAll(_ context.Context) ([]domain.Task, error) {
	tasks := []domain.Task{}
	err := r.db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(BucketTasks))
		return bucket.ForEach(func(_, v []byte) error {
			var t domain.Task
			if err := json.Unmarshal(v, &t); err != nil {
				return err
			}
			tasks = append(tasks, t)
			return nil
		})
	})
	return tasks, err
}

func (r *TaskRepo) Delete(_ context.Context, id string) error {
	return r.db.Update(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket([]byte(BucketTasks))
		if bucket.Get([]byte(id)) == nil {
			return taskrepo.ErrNotFound
		}
		return bucket.Delete([]byte(id))
	})
}
