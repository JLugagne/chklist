package bboltrepo

import (
	"context"
	"errors"
	"testing"

	"github.com/JLugagne/chklist/internal/feature/domain"
	"github.com/JLugagne/chklist/internal/feature/domain/ports"
)

func TestTaskRepo_Save_and_FindByID(t *testing.T) {
	db := openTestDB(t)
	repo := NewTaskRepo(db)
	ctx := context.Background()

	task := domain.Task{
		ID:          domain.NewID(),
		FeatureID:   "feat1",
		Title:       "task",
		Status:      domain.StatusPending,
		BlockReason: "",
	}

	if err := repo.Save(ctx, task); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := repo.FindByID(ctx, task.ID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.ID != task.ID {
		t.Errorf("ID: got %q, want %q", got.ID, task.ID)
	}
	if got.FeatureID != task.FeatureID {
		t.Errorf("FeatureID: got %q, want %q", got.FeatureID, task.FeatureID)
	}
	if got.Title != task.Title {
		t.Errorf("Title: got %q, want %q", got.Title, task.Title)
	}
	if got.Status != task.Status {
		t.Errorf("Status: got %q, want %q", got.Status, task.Status)
	}
	if got.BlockReason != task.BlockReason {
		t.Errorf("BlockReason: got %q, want %q", got.BlockReason, task.BlockReason)
	}

	_, err = repo.FindByID(ctx, "unknown-id")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("FindByID unknown: got %v, want ports.ErrNotFound", err)
	}
}

func TestTaskRepo_FindByFeatureID(t *testing.T) {
	db := openTestDB(t)
	repo := NewTaskRepo(db)
	ctx := context.Background()

	empty, err := repo.FindByFeatureID(ctx, "feat-A")
	if err != nil {
		t.Fatalf("FindByFeatureID empty: %v", err)
	}
	if empty == nil {
		t.Error("FindByFeatureID empty: got nil, want empty slice")
	}
	if len(empty) != 0 {
		t.Errorf("FindByFeatureID empty: got len %d, want 0", len(empty))
	}

	tasks := []domain.Task{
		{ID: domain.NewID(), FeatureID: "feat-A", Title: "a1", Status: domain.StatusPending},
		{ID: domain.NewID(), FeatureID: "feat-A", Title: "a2", Status: domain.StatusPending},
		{ID: domain.NewID(), FeatureID: "feat-B", Title: "b1", Status: domain.StatusPending},
	}
	for _, tk := range tasks {
		if err := repo.Save(ctx, tk); err != nil {
			t.Fatalf("Save %q: %v", tk.ID, err)
		}
	}

	featA, err := repo.FindByFeatureID(ctx, "feat-A")
	if err != nil {
		t.Fatalf("FindByFeatureID feat-A: %v", err)
	}
	if len(featA) != 2 {
		t.Errorf("FindByFeatureID feat-A: got len %d, want 2", len(featA))
	}

	featB, err := repo.FindByFeatureID(ctx, "feat-B")
	if err != nil {
		t.Fatalf("FindByFeatureID feat-B: %v", err)
	}
	if len(featB) != 1 {
		t.Errorf("FindByFeatureID feat-B: got len %d, want 1", len(featB))
	}

	featC, err := repo.FindByFeatureID(ctx, "feat-C")
	if err != nil {
		t.Fatalf("FindByFeatureID feat-C: %v", err)
	}
	if featC == nil {
		t.Error("FindByFeatureID feat-C: got nil, want empty slice")
	}
	if len(featC) != 0 {
		t.Errorf("FindByFeatureID feat-C: got len %d, want 0", len(featC))
	}
}

func TestTaskRepo_Delete(t *testing.T) {
	db := openTestDB(t)
	repo := NewTaskRepo(db)
	ctx := context.Background()

	task := domain.Task{
		ID:        domain.NewID(),
		FeatureID: "feat1",
		Title:     "to delete",
		Status:    domain.StatusPending,
	}

	if err := repo.Save(ctx, task); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if err := repo.Delete(ctx, task.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err := repo.FindByID(ctx, task.ID)
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("FindByID after Delete: got %v, want ports.ErrNotFound", err)
	}

	err = repo.Delete(ctx, "unknown-id")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("Delete unknown: got %v, want ports.ErrNotFound", err)
	}
}
