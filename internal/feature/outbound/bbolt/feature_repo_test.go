package bboltrepo

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/JLugagne/chklist/internal/feature/domain"
	"github.com/JLugagne/chklist/internal/feature/domain/ports"
	bbolt "go.etcd.io/bbolt"
)

func openTestDB(t *testing.T) *bbolt.DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "test.db"), 1*time.Second)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestFeatureRepo_Save_and_FindByID(t *testing.T) {
	db := openTestDB(t)
	repo := NewFeatureRepo(db)
	ctx := context.Background()

	f := domain.Feature{
		ID:          domain.NewID(),
		Title:       "Test",
		Description: "desc",
		ParentIDs:   []string{"p1", "p2"},
	}

	if err := repo.Save(ctx, f); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := repo.FindByID(ctx, f.ID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.ID != f.ID {
		t.Errorf("ID: got %q, want %q", got.ID, f.ID)
	}
	if got.Title != f.Title {
		t.Errorf("Title: got %q, want %q", got.Title, f.Title)
	}
	if got.Description != f.Description {
		t.Errorf("Description: got %q, want %q", got.Description, f.Description)
	}
	if len(got.ParentIDs) != len(f.ParentIDs) {
		t.Errorf("ParentIDs len: got %d, want %d", len(got.ParentIDs), len(f.ParentIDs))
	} else {
		for i := range f.ParentIDs {
			if got.ParentIDs[i] != f.ParentIDs[i] {
				t.Errorf("ParentIDs[%d]: got %q, want %q", i, got.ParentIDs[i], f.ParentIDs[i])
			}
		}
	}

	_, err = repo.FindByID(ctx, "unknown-id")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("FindByID unknown: got %v, want ports.ErrNotFound", err)
	}
}

func TestFeatureRepo_FindAll(t *testing.T) {
	db := openTestDB(t)
	repo := NewFeatureRepo(db)
	ctx := context.Background()

	all, err := repo.FindAll(ctx)
	if err != nil {
		t.Fatalf("FindAll empty: %v", err)
	}
	if all == nil {
		t.Error("FindAll empty: got nil, want empty slice")
	}
	if len(all) != 0 {
		t.Errorf("FindAll empty: got len %d, want 0", len(all))
	}

	f1 := domain.Feature{ID: domain.NewID(), Title: "Feature 1"}
	f2 := domain.Feature{ID: domain.NewID(), Title: "Feature 2"}

	if err := repo.Save(ctx, f1); err != nil {
		t.Fatalf("Save f1: %v", err)
	}
	if err := repo.Save(ctx, f2); err != nil {
		t.Fatalf("Save f2: %v", err)
	}

	all, err = repo.FindAll(ctx)
	if err != nil {
		t.Fatalf("FindAll after saves: %v", err)
	}
	if len(all) != 2 {
		t.Errorf("FindAll after saves: got len %d, want 2", len(all))
	}
}

func TestFeatureRepo_Delete(t *testing.T) {
	db := openTestDB(t)
	repo := NewFeatureRepo(db)
	ctx := context.Background()

	f := domain.Feature{ID: domain.NewID(), Title: "To Delete"}

	if err := repo.Save(ctx, f); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if err := repo.Delete(ctx, f.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err := repo.FindByID(ctx, f.ID)
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("FindByID after Delete: got %v, want ports.ErrNotFound", err)
	}

	err = repo.Delete(ctx, "unknown-id")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("Delete unknown: got %v, want ports.ErrNotFound", err)
	}
}

func TestFeatureRepo_Save_overwrites(t *testing.T) {
	db := openTestDB(t)
	repo := NewFeatureRepo(db)
	ctx := context.Background()

	id := domain.NewID()
	f := domain.Feature{ID: id, Title: "Original"}

	if err := repo.Save(ctx, f); err != nil {
		t.Fatalf("Save original: %v", err)
	}

	updated := domain.Feature{ID: id, Title: "Updated"}
	if err := repo.Save(ctx, updated); err != nil {
		t.Fatalf("Save updated: %v", err)
	}

	got, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.Title != "Updated" {
		t.Errorf("Title after overwrite: got %q, want %q", got.Title, "Updated")
	}
}

func TestFeatureRepo_RemoveParentIDFromAll(t *testing.T) {
	db := openTestDB(t)
	repo := NewFeatureRepo(db)
	ctx := context.Background()

	f1 := domain.Feature{ID: "f1", Title: "F1", ParentIDs: nil}
	f2 := domain.Feature{ID: "f2", Title: "F2", ParentIDs: []string{"f1", "f3"}}
	f3 := domain.Feature{ID: "f3", Title: "F3", ParentIDs: []string{"f1"}}

	for _, f := range []domain.Feature{f1, f2, f3} {
		if err := repo.Save(ctx, f); err != nil {
			t.Fatalf("Save %s: %v", f.ID, err)
		}
	}

	if err := repo.RemoveParentIDFromAll(ctx, "f1"); err != nil {
		t.Fatalf("RemoveParentIDFromAll: %v", err)
	}

	got1, err := repo.FindByID(ctx, "f1")
	if err != nil {
		t.Fatalf("FindByID f1: %v", err)
	}
	if len(got1.ParentIDs) != 0 {
		t.Errorf("f1 ParentIDs: got %v, want empty", got1.ParentIDs)
	}

	got2, err := repo.FindByID(ctx, "f2")
	if err != nil {
		t.Fatalf("FindByID f2: %v", err)
	}
	if len(got2.ParentIDs) != 1 || got2.ParentIDs[0] != "f3" {
		t.Errorf("f2 ParentIDs: got %v, want [f3]", got2.ParentIDs)
	}

	got3, err := repo.FindByID(ctx, "f3")
	if err != nil {
		t.Fatalf("FindByID f3: %v", err)
	}
	if len(got3.ParentIDs) != 0 {
		t.Errorf("f3 ParentIDs: got %v, want empty", got3.ParentIDs)
	}
}
