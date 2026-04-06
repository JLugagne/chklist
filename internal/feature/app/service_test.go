package app

import (
	"context"
	"errors"
	"testing"

	"github.com/JLugagne/chklist/internal/feature/domain"
	"github.com/JLugagne/chklist/internal/feature/domain/ports"
	"github.com/JLugagne/chklist/internal/feature/domain/ports/repositorytest"
)

func TestService_CreateFeature_success(t *testing.T) {
	ctx := context.Background()

	var saved domain.Feature
	saveCalls := 0
	featureRepo := &repositorytest.MockFeatureRepository{
		SaveFunc: func(_ context.Context, f domain.Feature) error {
			saveCalls++
			saved = f
			return nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	got, err := svc.CreateFeature(ctx, "My Feature", "description", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID == "" {
		t.Errorf("expected non-empty ID, got empty")
	}
	if got.Title != "My Feature" {
		t.Errorf("expected Title %q, got %q", "My Feature", got.Title)
	}
	if got.Description != "description" {
		t.Errorf("expected Description %q, got %q", "description", got.Description)
	}
	if saveCalls != 1 {
		t.Errorf("expected SaveFunc called once, got %d", saveCalls)
	}
	if saved.ID != got.ID {
		t.Errorf("saved ID %q does not match returned ID %q", saved.ID, got.ID)
	}
}

func TestService_CreateFeature_empty_description(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		SaveFunc: func(_ context.Context, f domain.Feature) error {
			return nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	got, err := svc.CreateFeature(ctx, "Title", "", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Description != "" {
		t.Errorf("expected empty Description, got %q", got.Description)
	}
}

func TestService_CreateFeature_empty_title(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		SaveFunc: func(_ context.Context, f domain.Feature) error {
			panic("SaveFunc must not be called when title is empty")
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	_, err := svc.CreateFeature(ctx, "", "desc", nil)
	if !errors.Is(err, domain.ErrEmptyTitle) {
		t.Errorf("expected errors.Is(err, domain.ErrEmptyTitle), got %v", err)
	}
}

func TestService_CreateFeature_with_parents(t *testing.T) {
	ctx := context.Background()

	var saved domain.Feature
	featureRepo := &repositorytest.MockFeatureRepository{
		SaveFunc: func(_ context.Context, f domain.Feature) error {
			saved = f
			return nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	_, err := svc.CreateFeature(ctx, "Child", "", []string{"parent-1", "parent-2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []string{"parent-1", "parent-2"}
	if len(saved.ParentIDs) != len(want) {
		t.Fatalf("expected ParentIDs %v, got %v", want, saved.ParentIDs)
	}
	for i, id := range want {
		if saved.ParentIDs[i] != id {
			t.Errorf("ParentIDs[%d]: expected %q, got %q", i, id, saved.ParentIDs[i])
		}
	}
}

func TestService_ListFeatures_returns_all(t *testing.T) {
	ctx := context.Background()

	features := []domain.Feature{
		{ID: "1", Title: "Alpha"},
		{ID: "2", Title: "Beta"},
	}
	featureRepo := &repositorytest.MockFeatureRepository{
		FindAllFunc: func(_ context.Context) ([]domain.Feature, error) {
			return features, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	got, err := svc.ListFeatures(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("expected 2 features, got %d", len(got))
	}
}

func TestService_ListFeatures_empty(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindAllFunc: func(_ context.Context) ([]domain.Feature, error) {
			return []domain.Feature{}, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	got, err := svc.ListFeatures(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected 0 features, got %d", len(got))
	}
}

func TestService_ListFeatures_repo_error(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindAllFunc: func(_ context.Context) ([]domain.Feature, error) {
			return nil, errors.New("db error")
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	_, err := svc.ListFeatures(ctx)
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}

func TestService_DeleteFeature_success_with_tasks(t *testing.T) {
	ctx := context.Background()

	tasks := []domain.Task{
		{ID: "task-1", FeatureID: "feature-id"},
		{ID: "task-2", FeatureID: "feature-id"},
	}

	taskDeleteCalls := 0
	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			return tasks, nil
		},
		DeleteFunc: func(_ context.Context, id string) error {
			taskDeleteCalls++
			return nil
		},
	}

	featureDeleteCalls := 0
	featureRepo := &repositorytest.MockFeatureRepository{
		DeleteFunc: func(_ context.Context, id string) error {
			featureDeleteCalls++
			return nil
		},
		RemoveParentIDFromAllFunc: func(_ context.Context, _ string) error { return nil },
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	err := svc.DeleteFeature(ctx, "feature-id")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if taskDeleteCalls != 2 {
		t.Errorf("expected TaskRepo.Delete called 2 times, got %d", taskDeleteCalls)
	}
	if featureDeleteCalls != 1 {
		t.Errorf("expected FeatureRepo.Delete called once, got %d", featureDeleteCalls)
	}
}

func TestService_DeleteFeature_success_no_tasks(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			return []domain.Task{}, nil
		},
		DeleteFunc: func(_ context.Context, id string) error {
			panic("TaskRepo.Delete must not be called when there are no tasks")
		},
	}

	featureDeleteCalled := false
	featureRepo := &repositorytest.MockFeatureRepository{
		DeleteFunc: func(_ context.Context, id string) error {
			featureDeleteCalled = true
			return nil
		},
		RemoveParentIDFromAllFunc: func(_ context.Context, _ string) error { return nil },
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	err := svc.DeleteFeature(ctx, "feature-id")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !featureDeleteCalled {
		t.Errorf("expected FeatureRepo.Delete to be called")
	}
}

func TestService_DeleteFeature_feature_not_found(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			return []domain.Task{}, nil
		},
	}

	featureRepo := &repositorytest.MockFeatureRepository{
		DeleteFunc: func(_ context.Context, id string) error {
			return ports.ErrNotFound
		},
		RemoveParentIDFromAllFunc: func(_ context.Context, _ string) error { return nil },
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	err := svc.DeleteFeature(ctx, "nonexistent-id")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected errors.Is(err, ports.ErrNotFound), got %v", err)
	}
}

func TestService_CreateTask_success(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "feat1", Title: "f"}, nil
		},
	}

	var saved domain.Task
	saveCalls := 0
	taskRepo := &repositorytest.MockTaskRepository{
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saveCalls++
			saved = t
			return nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	got, err := svc.CreateTask(ctx, "feat1", "My Task", "", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID == "" {
		t.Errorf("expected non-empty ID, got empty")
	}
	if got.FeatureID != "feat1" {
		t.Errorf("expected FeatureID %q, got %q", "feat1", got.FeatureID)
	}
	if got.Title != "My Task" {
		t.Errorf("expected Title %q, got %q", "My Task", got.Title)
	}
	if got.Status != "pending" {
		t.Errorf("expected Status %q, got %q", "pending", got.Status)
	}
	if saveCalls != 1 {
		t.Errorf("expected SaveFunc called once, got %d", saveCalls)
	}
	_ = saved
}

func TestService_CreateTask_feature_not_found(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			return domain.Feature{}, ports.ErrNotFound
		},
	}

	taskRepo := &repositorytest.MockTaskRepository{
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called when feature is not found")
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	_, err := svc.CreateTask(ctx, "nonexistent", "title", "", nil)
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected errors.Is(err, ports.ErrNotFound), got %v", err)
	}
}

func TestService_CreateTask_empty_title(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "feat1", Title: "f"}, nil
		},
	}

	taskRepo := &repositorytest.MockTaskRepository{
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called when title is empty")
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	_, err := svc.CreateTask(ctx, "feat1", "", "", nil)
	if !errors.Is(err, domain.ErrEmptyTitle) {
		t.Errorf("expected errors.Is(err, domain.ErrEmptyTitle), got %v", err)
	}
}

func TestService_ListTasks_returns_all(t *testing.T) {
	ctx := context.Background()

	tasks := []domain.Task{
		{ID: "t1", FeatureID: "feat1", Title: "First"},
		{ID: "t2", FeatureID: "feat1", Title: "Second"},
	}
	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			return tasks, nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	got, err := svc.ListTasks(ctx, "feat1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(got))
	}
}

func TestService_ListTasks_empty(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			return []domain.Task{}, nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	got, err := svc.ListTasks(ctx, "feat1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected 0 tasks, got %d", len(got))
	}
}

func TestService_DeleteTask_success(t *testing.T) {
	ctx := context.Background()

	deleteCalled := false
	taskRepo := &repositorytest.MockTaskRepository{
		DeleteFunc: func(_ context.Context, id string) error {
			deleteCalled = true
			return nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.DeleteTask(ctx, "task1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !deleteCalled {
		t.Errorf("expected DeleteFunc to be called")
	}
}

func TestService_DeleteTask_not_found(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		DeleteFunc: func(_ context.Context, id string) error {
			return ports.ErrNotFound
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.DeleteTask(ctx, "bad")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected errors.Is(err, ports.ErrNotFound), got %v", err)
	}
}

func TestService_BlockTask_success(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: "t1", Status: "pending"}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			if t.Status != "blocked" {
				panic("expected saved Status to be blocked")
			}
			if t.BlockReason != "waiting for infra" {
				panic("expected saved BlockReason to be 'waiting for infra'")
			}
			return nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.BlockTask(ctx, "t1", "waiting for infra")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestService_BlockTask_done_task(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: "t1", Status: "done"}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called for a done task")
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.BlockTask(ctx, "t1", "reason")
	if !errors.Is(err, domain.ErrTaskDone) {
		t.Errorf("expected errors.Is(err, domain.ErrTaskDone), got %v", err)
	}
}

func TestService_BlockTask_updates_reason(t *testing.T) {
	ctx := context.Background()

	var saved domain.Task
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: "t1", Status: "blocked", BlockReason: "old"}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saved = t
			return nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.BlockTask(ctx, "t1", "new reason")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if saved.BlockReason != "new reason" {
		t.Errorf("expected BlockReason %q, got %q", "new reason", saved.BlockReason)
	}
}

func TestService_BlockTask_empty_reason(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: "t1", Status: "pending"}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called when reason is empty")
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.BlockTask(ctx, "t1", "")
	if !errors.Is(err, domain.ErrEmptyBlockReason) {
		t.Errorf("expected errors.Is(err, domain.ErrEmptyBlockReason), got %v", err)
	}
}

func TestService_DoneTask_success(t *testing.T) {
	ctx := context.Background()

	var saved domain.Task
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: "t1", Status: "pending"}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saved = t
			return nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.DoneTask(ctx, "t1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if saved.Status != "done" {
		t.Errorf("expected saved Status %q, got %q", "done", saved.Status)
	}
}

func TestService_DoneTask_already_done(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: "t1", Status: "done"}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called when task is already done")
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.DoneTask(ctx, "t1")
	if err != nil {
		t.Fatalf("expected nil error for already-done task (idempotent), got %v", err)
	}
}

func TestService_DoneTask_not_found(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{}, ports.ErrNotFound
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.DoneTask(ctx, "bad")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected errors.Is(err, ports.ErrNotFound), got %v", err)
	}
}

func TestService_UnblockTask_success(t *testing.T) {
	ctx := context.Background()

	var saved domain.Task
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: "t1", Status: "blocked", BlockReason: "x"}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saved = t
			return nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.UnblockTask(ctx, "t1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if saved.Status != "pending" {
		t.Errorf("expected saved Status %q, got %q", "pending", saved.Status)
	}
	if saved.BlockReason != "" {
		t.Errorf("expected saved BlockReason to be empty, got %q", saved.BlockReason)
	}
}

func TestService_UnblockTask_done_task(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: "t1", Status: "done"}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called for a done task")
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.UnblockTask(ctx, "t1")
	if !errors.Is(err, domain.ErrTaskDone) {
		t.Errorf("expected errors.Is(err, domain.ErrTaskDone), got %v", err)
	}
}

func TestService_UnblockTask_already_pending(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: "t1", Status: "pending"}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called when task is already pending")
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.UnblockTask(ctx, "t1")
	if err != nil {
		t.Fatalf("expected nil error for already-pending task (idempotent), got %v", err)
	}
}

// --- LinkFeature tests ---

func TestService_LinkFeature_success(t *testing.T) {
	ctx := context.Background()

	var saved domain.Feature
	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			switch id {
			case "p1":
				return domain.Feature{ID: "p1", Title: "Parent"}, nil
			case "c1":
				return domain.Feature{ID: "c1", Title: "Child", ParentIDs: nil}, nil
			}
			return domain.Feature{}, ports.ErrNotFound
		},
		SaveFunc: func(_ context.Context, f domain.Feature) error {
			saved = f
			return nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	err := svc.LinkFeature(ctx, "p1", "c1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if saved.ID != "c1" {
		t.Errorf("expected saved feature ID %q, got %q", "c1", saved.ID)
	}
	if !saved.HasParent("p1") {
		t.Errorf("expected saved feature to have parent %q, got ParentIDs %v", "p1", saved.ParentIDs)
	}
}

func TestService_LinkFeature_parent_not_found(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			if id == "p1" {
				return domain.Feature{}, ports.ErrNotFound
			}
			return domain.Feature{ID: id, Title: "X"}, nil
		},
		SaveFunc: func(_ context.Context, f domain.Feature) error {
			panic("SaveFunc must not be called when parent is not found")
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	err := svc.LinkFeature(ctx, "p1", "c1")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected errors.Is(err, ports.ErrNotFound), got %v", err)
	}
}

func TestService_LinkFeature_child_not_found(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			if id == "p1" {
				return domain.Feature{ID: "p1", Title: "Parent"}, nil
			}
			return domain.Feature{}, ports.ErrNotFound
		},
		SaveFunc: func(_ context.Context, f domain.Feature) error {
			panic("SaveFunc must not be called when child is not found")
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	err := svc.LinkFeature(ctx, "p1", "c1")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected errors.Is(err, ports.ErrNotFound), got %v", err)
	}
}

func TestService_LinkFeature_duplicate_noop(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			switch id {
			case "p1":
				return domain.Feature{ID: "p1", Title: "Parent"}, nil
			case "c1":
				return domain.Feature{ID: "c1", Title: "Child", ParentIDs: []string{"p1"}}, nil
			}
			return domain.Feature{}, ports.ErrNotFound
		},
		SaveFunc: func(_ context.Context, f domain.Feature) error {
			panic("SaveFunc must not be called when link already exists")
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	err := svc.LinkFeature(ctx, "p1", "c1")
	if err != nil {
		t.Fatalf("expected nil error for duplicate link, got %v", err)
	}
}

func TestService_LinkFeature_cycle_detected(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			switch id {
			case "B":
				return domain.Feature{ID: "B", Title: "B", ParentIDs: []string{"A"}}, nil
			case "A":
				return domain.Feature{ID: "A", Title: "A", ParentIDs: nil}, nil
			}
			return domain.Feature{}, ports.ErrNotFound
		},
		SaveFunc: func(_ context.Context, f domain.Feature) error {
			panic("SaveFunc must not be called when cycle is detected")
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	err := svc.LinkFeature(ctx, "B", "A")
	if !errors.Is(err, domain.ErrCycleDetected) {
		t.Errorf("expected errors.Is(err, domain.ErrCycleDetected), got %v", err)
	}
}

func TestService_LinkFeature_self_link(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "X", Title: "X", ParentIDs: nil}, nil
		},
		SaveFunc: func(_ context.Context, f domain.Feature) error {
			panic("SaveFunc must not be called when self-link is attempted")
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	err := svc.LinkFeature(ctx, "X", "X")
	if !errors.Is(err, domain.ErrCycleDetected) {
		t.Errorf("expected errors.Is(err, domain.ErrCycleDetected), got %v", err)
	}
}

// --- UnlinkFeature tests ---

func TestService_UnlinkFeature_success(t *testing.T) {
	ctx := context.Background()

	var saved domain.Feature
	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			switch id {
			case "p1":
				return domain.Feature{ID: "p1", Title: "Parent"}, nil
			case "c1":
				return domain.Feature{ID: "c1", Title: "Child", ParentIDs: []string{"p1", "p2"}}, nil
			}
			return domain.Feature{}, ports.ErrNotFound
		},
		SaveFunc: func(_ context.Context, f domain.Feature) error {
			saved = f
			return nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	err := svc.UnlinkFeature(ctx, "p1", "c1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(saved.ParentIDs) != 1 || saved.ParentIDs[0] != "p2" {
		t.Errorf("expected saved ParentIDs [\"p2\"], got %v", saved.ParentIDs)
	}
}

func TestService_UnlinkFeature_not_linked_noop(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			switch id {
			case "p1":
				return domain.Feature{ID: "p1", Title: "Parent"}, nil
			case "c1":
				return domain.Feature{ID: "c1", Title: "Child", ParentIDs: []string{"other"}}, nil
			}
			return domain.Feature{}, ports.ErrNotFound
		},
		SaveFunc: func(_ context.Context, f domain.Feature) error {
			panic("SaveFunc must not be called when parent is not linked")
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	err := svc.UnlinkFeature(ctx, "p1", "c1")
	if err != nil {
		t.Fatalf("expected nil error for not-linked unlink, got %v", err)
	}
}

func TestService_UnlinkFeature_parent_not_found(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			if id == "p1" {
				return domain.Feature{}, ports.ErrNotFound
			}
			return domain.Feature{ID: id, Title: "X"}, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	err := svc.UnlinkFeature(ctx, "p1", "c1")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected errors.Is(err, ports.ErrNotFound), got %v", err)
	}
}

func TestService_UnlinkFeature_child_not_found(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			if id == "p1" {
				return domain.Feature{ID: "p1", Title: "Parent"}, nil
			}
			return domain.Feature{}, ports.ErrNotFound
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	err := svc.UnlinkFeature(ctx, "p1", "c1")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected errors.Is(err, ports.ErrNotFound), got %v", err)
	}
}

// --- CheckFeature tests ---

func TestService_CheckFeature_ready_no_parents_no_tasks(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "f1", Title: "F1", ParentIDs: nil}, nil
		},
	}

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			return []domain.Task{}, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	status, err := svc.CheckFeature(ctx, "f1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != "ready" {
		t.Errorf("expected status %q, got %q", "ready", status)
	}
}

func TestService_CheckFeature_ready_with_pending_tasks(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "f1", Title: "F1", ParentIDs: nil}, nil
		},
	}

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			return []domain.Task{{Status: "pending"}}, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	status, err := svc.CheckFeature(ctx, "f1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != "ready" {
		t.Errorf("expected status %q, got %q", "ready", status)
	}
}

func TestService_CheckFeature_pending_parent_not_done(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			switch id {
			case "B":
				return domain.Feature{ID: "B", Title: "B", ParentIDs: []string{"A"}}, nil
			case "A":
				return domain.Feature{ID: "A", Title: "A", ParentIDs: nil}, nil
			}
			return domain.Feature{}, ports.ErrNotFound
		},
	}

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			if featureID == "A" {
				return []domain.Task{{Status: "pending"}}, nil
			}
			return []domain.Task{}, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	status, err := svc.CheckFeature(ctx, "B")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != "pending" {
		t.Errorf("expected status %q, got %q", "pending", status)
	}
}

func TestService_CheckFeature_blocked_task(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "f1", Title: "F1", ParentIDs: nil}, nil
		},
	}

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			return []domain.Task{{Status: "blocked"}}, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	status, err := svc.CheckFeature(ctx, "f1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != "blocked" {
		t.Errorf("expected status %q, got %q", "blocked", status)
	}
}

func TestService_CheckFeature_done_all_tasks_done(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "f1", Title: "F1", ParentIDs: nil}, nil
		},
	}

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			return []domain.Task{{Status: "done"}, {Status: "done"}}, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	status, err := svc.CheckFeature(ctx, "f1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != "done" {
		t.Errorf("expected status %q, got %q", "done", status)
	}
}

func TestService_CheckFeature_not_found(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			return domain.Feature{}, ports.ErrNotFound
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	_, err := svc.CheckFeature(ctx, "bad")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected errors.Is(err, ports.ErrNotFound), got %v", err)
	}
}

func TestService_CheckFeature_pending_overrides_blocked(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			switch id {
			case "B":
				return domain.Feature{ID: "B", Title: "B", ParentIDs: []string{"A"}}, nil
			case "A":
				return domain.Feature{ID: "A", Title: "A"}, nil
			}
			return domain.Feature{}, ports.ErrNotFound
		},
	}

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			switch featureID {
			case "A":
				return []domain.Task{{Status: "pending"}}, nil
			case "B":
				return []domain.Task{{Status: "blocked"}}, nil
			}
			return []domain.Task{}, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	status, err := svc.CheckFeature(ctx, "B")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != "pending" {
		t.Errorf("expected status %q, got %q", "pending", status)
	}
}

func TestService_CheckFeature_deep_chain(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			switch id {
			case "A":
				return domain.Feature{ID: "A", Title: "A"}, nil
			case "B":
				return domain.Feature{ID: "B", Title: "B", ParentIDs: []string{"A"}}, nil
			case "C":
				return domain.Feature{ID: "C", Title: "C", ParentIDs: []string{"B"}}, nil
			}
			return domain.Feature{}, ports.ErrNotFound
		},
	}

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			switch featureID {
			case "A":
				return []domain.Task{{Status: "done"}}, nil
			case "B":
				return []domain.Task{{Status: "done"}}, nil
			}
			return []domain.Task{}, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	status, err := svc.CheckFeature(ctx, "C")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != "ready" {
		t.Errorf("expected status %q, got %q", "ready", status)
	}
}

// --- NextFeatures tests ---

func TestService_NextFeatures_returns_ready(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindAllFunc: func(_ context.Context) ([]domain.Feature, error) {
			return []domain.Feature{
				{ID: "A", Title: "A"},
				{ID: "B", Title: "B", ParentIDs: []string{"A"}},
				{ID: "C", Title: "C"},
			}, nil
		},
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			switch id {
			case "A":
				return domain.Feature{ID: "A", Title: "A"}, nil
			case "B":
				return domain.Feature{ID: "B", Title: "B", ParentIDs: []string{"A"}}, nil
			case "C":
				return domain.Feature{ID: "C", Title: "C"}, nil
			}
			return domain.Feature{}, ports.ErrNotFound
		},
	}

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			if featureID == "C" {
				return []domain.Task{{Status: "done"}}, nil
			}
			return []domain.Task{}, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	got, err := svc.NextFeatures(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != "A" {
		t.Errorf("expected [\"A\"], got %v", got)
	}
}

func TestService_NextFeatures_empty(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindAllFunc: func(_ context.Context) ([]domain.Feature, error) {
			return []domain.Feature{}, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	got, err := svc.NextFeatures(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty slice, got %v", got)
	}
}

func TestService_NextFeatures_all_pending(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindAllFunc: func(_ context.Context) ([]domain.Feature, error) {
			return []domain.Feature{
				{ID: "A", Title: "A", ParentIDs: []string{"X"}},
			}, nil
		},
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			switch id {
			case "A":
				return domain.Feature{ID: "A", Title: "A", ParentIDs: []string{"X"}}, nil
			case "X":
				return domain.Feature{ID: "X", Title: "X", ParentIDs: nil}, nil
			}
			return domain.Feature{}, ports.ErrNotFound
		},
	}

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			if featureID == "X" {
				return []domain.Task{{Status: "pending"}}, nil
			}
			return []domain.Task{}, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	got, err := svc.NextFeatures(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty slice, got %v", got)
	}
}

// --- DeleteFeature cleanup test ---

func TestService_DeleteFeature_cleans_up_parent_refs(t *testing.T) {
	ctx := context.Background()

	var removedParentID string
	removeCalled := false

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, featureID string) ([]domain.Task, error) {
			return []domain.Task{}, nil
		},
	}

	featureRepo := &repositorytest.MockFeatureRepository{
		DeleteFunc: func(_ context.Context, id string) error {
			return nil
		},
		RemoveParentIDFromAllFunc: func(_ context.Context, parentID string) error {
			removeCalled = true
			removedParentID = parentID
			return nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    taskRepo,
	})

	err := svc.DeleteFeature(ctx, "feature-id")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !removeCalled {
		t.Errorf("expected RemoveParentIDFromAllFunc to be called")
	}
	if removedParentID != "feature-id" {
		t.Errorf("expected RemoveParentIDFromAllFunc called with %q, got %q", "feature-id", removedParentID)
	}
}

// --- Retry tests ---

func TestService_UnblockTask_increments_retries(t *testing.T) {
	ctx := context.Background()

	var saved domain.Task
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: "t1", FeatureID: "f1", Title: "T", Status: "blocked", BlockReason: "x", Retries: 0}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saved = t
			return nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.UnblockTask(ctx, "t1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if saved.Retries != 1 {
		t.Errorf("expected Retries 1, got %d", saved.Retries)
	}
	if saved.Status != domain.StatusPending {
		t.Errorf("expected status pending, got %q", saved.Status)
	}
}

func TestService_UnblockTask_max_retries(t *testing.T) {
	ctx := context.Background()

	var saved domain.Task
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: "t1", FeatureID: "f1", Title: "T", Status: "blocked", BlockReason: "x", Retries: 2}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saved = t
			return nil
		},
	}

	svc := New(Config{
		Features:   &repositorytest.MockFeatureRepository{},
		Tasks:      taskRepo,
		MaxRetries: 3,
	})

	err := svc.UnblockTask(ctx, "t1")
	if !errors.Is(err, domain.ErrMaxRetries) {
		t.Errorf("expected ErrMaxRetries, got %v", err)
	}
	if saved.Retries != 3 {
		t.Errorf("expected Retries 3 (saved before error), got %d", saved.Retries)
	}
}

// --- Content tests ---

func TestService_CreateTask_with_content(t *testing.T) {
	ctx := context.Background()

	var saved domain.Task
	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "feat1", Title: "F"}, nil
		},
	}
	taskRepo := &repositorytest.MockTaskRepository{
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saved = t
			return nil
		},
	}

	svc := New(Config{Features: featureRepo, Tasks: taskRepo})

	got, err := svc.CreateTask(ctx, "feat1", "My Task", "task instructions here", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Content != "task instructions here" {
		t.Errorf("expected Content %q, got %q", "task instructions here", got.Content)
	}
	if saved.Content != "task instructions here" {
		t.Errorf("expected saved Content %q, got %q", "task instructions here", saved.Content)
	}
}

// --- Summarize tests ---

func TestService_SummarizeTask_success(t *testing.T) {
	ctx := context.Background()

	var saved domain.Task
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: "t1", FeatureID: "f1", Title: "T", Status: "done"}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saved = t
			return nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.SummarizeTask(ctx, "t1", "completed successfully")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if saved.Summary != "completed successfully" {
		t.Errorf("expected Summary %q, got %q", "completed successfully", saved.Summary)
	}
}

func TestService_SummarizeTask_not_found(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{}, ports.ErrNotFound
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.SummarizeTask(ctx, "bad", "summary")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// --- GetTask / GetFeature tests ---

func TestService_GetTask_success(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: "t1", Title: "My Task"}, nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	task, err := svc.GetTask(ctx, "t1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.ID != "t1" {
		t.Errorf("expected ID %q, got %q", "t1", task.ID)
	}
}

func TestService_GetFeature_success(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "f1", Title: "My Feature"}, nil
		},
	}

	svc := New(Config{
		Features: featureRepo,
		Tasks:    &repositorytest.MockTaskRepository{},
	})

	f, err := svc.GetFeature(ctx, "f1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f.ID != "f1" {
		t.Errorf("expected ID %q, got %q", "f1", f.ID)
	}
}

// --- LinkTask tests ---

func TestService_LinkTask_success(t *testing.T) {
	ctx := context.Background()

	var saved domain.Task
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			switch id {
			case "p1":
				return domain.Task{ID: "p1", FeatureID: "f1", Title: "Parent", Status: "done"}, nil
			case "c1":
				return domain.Task{ID: "c1", FeatureID: "f1", Title: "Child", Status: "pending"}, nil
			}
			return domain.Task{}, ports.ErrNotFound
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saved = t
			return nil
		},
	}

	svc := New(Config{Features: &repositorytest.MockFeatureRepository{}, Tasks: taskRepo})

	err := svc.LinkTask(ctx, "p1", "c1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(saved.DependsOn) != 1 || saved.DependsOn[0] != "p1" {
		t.Errorf("expected DependsOn [p1], got %v", saved.DependsOn)
	}
}

func TestService_LinkTask_parent_not_found(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			if id == "p1" {
				return domain.Task{}, ports.ErrNotFound
			}
			return domain.Task{ID: id, FeatureID: "f1", Title: "X", Status: "pending"}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called")
		},
	}

	svc := New(Config{Features: &repositorytest.MockFeatureRepository{}, Tasks: taskRepo})

	err := svc.LinkTask(ctx, "p1", "c1")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestService_LinkTask_child_not_found(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			if id == "p1" {
				return domain.Task{ID: "p1", FeatureID: "f1", Title: "Parent", Status: "done"}, nil
			}
			return domain.Task{}, ports.ErrNotFound
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called")
		},
	}

	svc := New(Config{Features: &repositorytest.MockFeatureRepository{}, Tasks: taskRepo})

	err := svc.LinkTask(ctx, "p1", "c1")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestService_LinkTask_duplicate_noop(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			switch id {
			case "p1":
				return domain.Task{ID: "p1", FeatureID: "f1", Title: "Parent", Status: "done"}, nil
			case "c1":
				return domain.Task{ID: "c1", FeatureID: "f1", Title: "Child", Status: "pending", DependsOn: []string{"p1"}}, nil
			}
			return domain.Task{}, ports.ErrNotFound
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called for duplicate link")
		},
	}

	svc := New(Config{Features: &repositorytest.MockFeatureRepository{}, Tasks: taskRepo})

	err := svc.LinkTask(ctx, "p1", "c1")
	if err != nil {
		t.Fatalf("expected nil for duplicate link, got %v", err)
	}
}

// --- UnlinkTask tests ---

func TestService_UnlinkTask_success(t *testing.T) {
	ctx := context.Background()

	var saved domain.Task
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			switch id {
			case "p1":
				return domain.Task{ID: "p1", FeatureID: "f1", Title: "Parent", Status: "done"}, nil
			case "c1":
				return domain.Task{ID: "c1", FeatureID: "f1", Title: "Child", Status: "pending", DependsOn: []string{"p1", "p2"}}, nil
			}
			return domain.Task{}, ports.ErrNotFound
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saved = t
			return nil
		},
	}

	svc := New(Config{Features: &repositorytest.MockFeatureRepository{}, Tasks: taskRepo})

	err := svc.UnlinkTask(ctx, "p1", "c1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(saved.DependsOn) != 1 || saved.DependsOn[0] != "p2" {
		t.Errorf("expected DependsOn [p2], got %v", saved.DependsOn)
	}
}

func TestService_UnlinkTask_not_linked_noop(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			switch id {
			case "p1":
				return domain.Task{ID: "p1", FeatureID: "f1", Title: "Parent", Status: "done"}, nil
			case "c1":
				return domain.Task{ID: "c1", FeatureID: "f1", Title: "Child", Status: "pending", DependsOn: []string{"other"}}, nil
			}
			return domain.Task{}, ports.ErrNotFound
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called for noop unlink")
		},
	}

	svc := New(Config{Features: &repositorytest.MockFeatureRepository{}, Tasks: taskRepo})

	err := svc.UnlinkTask(ctx, "p1", "c1")
	if err != nil {
		t.Fatalf("expected nil for noop unlink, got %v", err)
	}
}

func TestService_UnlinkTask_parent_not_found(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			if id == "p1" {
				return domain.Task{}, ports.ErrNotFound
			}
			return domain.Task{ID: id, FeatureID: "f1", Title: "X", Status: "pending"}, nil
		},
	}

	svc := New(Config{Features: &repositorytest.MockFeatureRepository{}, Tasks: taskRepo})

	err := svc.UnlinkTask(ctx, "p1", "c1")
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

// --- CreateTask with deps ---

func TestService_CreateTask_with_deps(t *testing.T) {
	ctx := context.Background()

	var saved domain.Task
	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "feat1", Title: "F"}, nil
		},
	}
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			if id == "dep1" || id == "dep2" {
				return domain.Task{ID: id, FeatureID: "feat1", Title: "Dep", Status: "done"}, nil
			}
			return domain.Task{}, ports.ErrNotFound
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saved = t
			return nil
		},
	}

	svc := New(Config{Features: featureRepo, Tasks: taskRepo})

	got, err := svc.CreateTask(ctx, "feat1", "Child", "", []string{"dep1", "dep2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.DependsOn) != 2 {
		t.Errorf("expected 2 deps, got %d", len(got.DependsOn))
	}
	if len(saved.DependsOn) != 2 {
		t.Errorf("expected saved 2 deps, got %d", len(saved.DependsOn))
	}
}

func TestService_CreateTask_dep_not_found(t *testing.T) {
	ctx := context.Background()

	featureRepo := &repositorytest.MockFeatureRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "feat1", Title: "F"}, nil
		},
	}
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{}, ports.ErrNotFound
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called when dep not found")
		},
	}

	svc := New(Config{Features: featureRepo, Tasks: taskRepo})

	_, err := svc.CreateTask(ctx, "feat1", "Child", "", []string{"nonexistent"})
	if !errors.Is(err, ports.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestService_NextTasks_no_deps(t *testing.T) {
	ctx := context.Background()
	tasks := []domain.Task{
		{ID: "T1", FeatureID: "F1", Status: domain.StatusPending},
		{ID: "T2", FeatureID: "F1", Status: domain.StatusDone},
		{ID: "T3", FeatureID: "F1", Status: domain.StatusBlocked},
	}
	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks: &repositorytest.MockTaskRepository{
			FindByFeatureIDFunc: func(_ context.Context, _ string) ([]domain.Task, error) {
				return tasks, nil
			},
		},
	})
	ids, err := svc.NextTasks(ctx, "F1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ids) != 1 || ids[0] != "T1" {
		t.Errorf("expected [T1], got %v", ids)
	}
}

func TestService_NextTasks_with_deps_all_done(t *testing.T) {
	ctx := context.Background()
	tasks := []domain.Task{
		{ID: "T1", FeatureID: "F1", Status: domain.StatusDone},
		{ID: "T2", FeatureID: "F1", Status: domain.StatusPending, DependsOn: []string{"T1"}},
	}
	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks: &repositorytest.MockTaskRepository{
			FindByFeatureIDFunc: func(_ context.Context, _ string) ([]domain.Task, error) {
				return tasks, nil
			},
		},
	})
	ids, err := svc.NextTasks(ctx, "F1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ids) != 1 || ids[0] != "T2" {
		t.Errorf("expected [T2], got %v", ids)
	}
}

func TestService_NextTasks_dep_not_done(t *testing.T) {
	ctx := context.Background()
	tasks := []domain.Task{
		{ID: "T1", FeatureID: "F1", Status: domain.StatusPending},
		{ID: "T2", FeatureID: "F1", Status: domain.StatusPending, DependsOn: []string{"T1"}},
	}
	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks: &repositorytest.MockTaskRepository{
			FindByFeatureIDFunc: func(_ context.Context, _ string) ([]domain.Task, error) {
				return tasks, nil
			},
		},
	})
	ids, err := svc.NextTasks(ctx, "F1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// T1 is next (no deps); T2 is blocked by T1 not being done
	if len(ids) != 1 || ids[0] != "T1" {
		t.Errorf("expected [T1], got %v", ids)
	}
}

func TestService_NextTasks_empty(t *testing.T) {
	ctx := context.Background()
	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks: &repositorytest.MockTaskRepository{
			FindByFeatureIDFunc: func(_ context.Context, _ string) ([]domain.Task, error) {
				return nil, nil
			},
		},
	})
	ids, err := svc.NextTasks(ctx, "F1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ids) != 0 {
		t.Errorf("expected empty, got %v", ids)
	}
}

// ---------------------------------------------------------------------------
// StartTask
// ---------------------------------------------------------------------------

func TestService_StartTask_pending(t *testing.T) {
	ctx := context.Background()

	saved := domain.Task{}
	saveCalls := 0
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: id, FeatureID: "F1", Title: "T", Status: domain.StatusPending}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saveCalls++
			saved = t
			return nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	got, err := svc.StartTask(ctx, "TASK01")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Status != domain.StatusRunning {
		t.Errorf("expected status %q, got %q", domain.StatusRunning, got.Status)
	}
	if saveCalls != 1 {
		t.Errorf("expected Save called once, got %d", saveCalls)
	}
	if saved.Status != domain.StatusRunning {
		t.Errorf("saved status = %q, want %q", saved.Status, domain.StatusRunning)
	}
}

func TestService_StartTask_already_running(t *testing.T) {
	ctx := context.Background()

	saveCalled := false
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: id, FeatureID: "F1", Title: "T", Status: domain.StatusRunning}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saveCalled = true
			return nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	got, err := svc.StartTask(ctx, "TASK01")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Status != domain.StatusRunning {
		t.Errorf("expected status %q, got %q", domain.StatusRunning, got.Status)
	}
	if saveCalled {
		t.Error("expected Save NOT to be called for already-running task")
	}
}

func TestService_StartTask_done(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: id, FeatureID: "F1", Title: "T", Status: domain.StatusDone}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called for done task")
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	_, err := svc.StartTask(ctx, "TASK01")
	if !errors.Is(err, domain.ErrTaskDone) {
		t.Errorf("expected errors.Is(err, domain.ErrTaskDone), got %v", err)
	}
}

// ---------------------------------------------------------------------------
// BlockTask
// ---------------------------------------------------------------------------

func TestService_BlockTask_sets_blocked(t *testing.T) {
	ctx := context.Background()

	var saved domain.Task
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: id, FeatureID: "F1", Title: "T", Status: domain.StatusPending}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saved = t
			return nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.BlockTask(ctx, "TASK01", "waiting on infra")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if saved.Status != domain.StatusBlocked {
		t.Errorf("saved status = %q, want %q", saved.Status, domain.StatusBlocked)
	}
	if saved.BlockReason != "waiting on infra" {
		t.Errorf("saved BlockReason = %q, want %q", saved.BlockReason, "waiting on infra")
	}
}

func TestService_BlockTask_done(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: id, FeatureID: "F1", Title: "T", Status: domain.StatusDone}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			panic("SaveFunc must not be called for done task")
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.BlockTask(ctx, "TASK01", "some reason")
	if !errors.Is(err, domain.ErrTaskDone) {
		t.Errorf("expected errors.Is(err, domain.ErrTaskDone), got %v", err)
	}
}

// ---------------------------------------------------------------------------
// UpdateTask
// ---------------------------------------------------------------------------

func TestService_UpdateTask_empty_content(t *testing.T) {
	ctx := context.Background()

	var saved domain.Task
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: id, FeatureID: "F1", Title: "T", Status: domain.StatusPending, Content: ""}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saved = t
			return nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.UpdateTask(ctx, "TASK01", "first content")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if saved.Content != "first content" {
		t.Errorf("saved Content = %q, want %q", saved.Content, "first content")
	}
}

func TestService_UpdateTask_appends_with_separator(t *testing.T) {
	ctx := context.Background()

	var saved domain.Task
	taskRepo := &repositorytest.MockTaskRepository{
		FindByIDFunc: func(_ context.Context, id string) (domain.Task, error) {
			return domain.Task{ID: id, FeatureID: "F1", Title: "T", Status: domain.StatusPending, Content: "original"}, nil
		},
		SaveFunc: func(_ context.Context, t domain.Task) error {
			saved = t
			return nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	err := svc.UpdateTask(ctx, "TASK01", "appended")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "original\n\n---\n\nappended"
	if saved.Content != want {
		t.Errorf("saved Content = %q, want %q", saved.Content, want)
	}
}

// ---------------------------------------------------------------------------
// BlockedTasks
// ---------------------------------------------------------------------------

func TestService_BlockedTasks_returns_only_blocked(t *testing.T) {
	ctx := context.Background()

	allTasks := []domain.Task{
		{ID: "T1", FeatureID: "F1", Title: "Pending", Status: domain.StatusPending},
		{ID: "T2", FeatureID: "F1", Title: "Blocked One", Status: domain.StatusBlocked},
		{ID: "T3", FeatureID: "F1", Title: "Done", Status: domain.StatusDone},
		{ID: "T4", FeatureID: "F1", Title: "Blocked Two", Status: domain.StatusBlocked},
	}

	taskRepo := &repositorytest.MockTaskRepository{
		FindAllFunc: func(_ context.Context) ([]domain.Task, error) {
			return allTasks, nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	got, err := svc.BlockedTasks(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 blocked tasks, got %d: %v", len(got), got)
	}
	for _, task := range got {
		if task.Status != domain.StatusBlocked {
			t.Errorf("expected all returned tasks to be blocked, got status %q for %q", task.Status, task.ID)
		}
	}
}

// ---------------------------------------------------------------------------
// NextTasks excludes running
// ---------------------------------------------------------------------------

func TestService_NextTasks_excludes_running(t *testing.T) {
	ctx := context.Background()

	taskRepo := &repositorytest.MockTaskRepository{
		FindByFeatureIDFunc: func(_ context.Context, _ string) ([]domain.Task, error) {
			return []domain.Task{
				{ID: "T1", Title: "Pending", Status: domain.StatusPending, DependsOn: nil},
				{ID: "T2", Title: "Running", Status: domain.StatusRunning, DependsOn: nil},
				{ID: "T3", Title: "Done", Status: domain.StatusDone, DependsOn: nil},
			}, nil
		},
	}

	svc := New(Config{
		Features: &repositorytest.MockFeatureRepository{},
		Tasks:    taskRepo,
	})

	ids, err := svc.NextTasks(ctx, "F1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, id := range ids {
		if id == "T2" {
			t.Errorf("expected running task T2 NOT in next tasks, but it was returned")
		}
		if id == "T3" {
			t.Errorf("expected done task T3 NOT in next tasks, but it was returned")
		}
	}
	found := false
	for _, id := range ids {
		if id == "T1" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected pending task T1 in next tasks, got %v", ids)
	}
}
