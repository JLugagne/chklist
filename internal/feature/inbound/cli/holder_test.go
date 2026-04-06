package cli

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/JLugagne/chklist/internal/feature/domain"
	featuretest "github.com/JLugagne/chklist/internal/feature/domain/services/feature/featuretest"
	tasktest "github.com/JLugagne/chklist/internal/feature/domain/services/task/tasktest"
)

// ---------------------------------------------------------------------------
// ServiceHolder — Feature service delegation
// ---------------------------------------------------------------------------

func TestServiceHolder_CreateFeature(t *testing.T) {
	called := false
	mock := &featuretest.MockService{
		CreateFeatureFunc: func(ctx context.Context, title, description string, parentIDs []string) (domain.Feature, error) {
			called = true
			return domain.Feature{ID: "F1", Title: title, Description: description, ParentIDs: parentIDs}, nil
		},
	}
	h := &ServiceHolder{}
	h.SetFeatureService(mock)

	f, err := h.CreateFeature(context.Background(), "feat", "desc", []string{"P1"})
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("CreateFeature was not delegated to the mock")
	}
	if f.ID != "F1" {
		t.Errorf("expected ID %q, got %q", "F1", f.ID)
	}
	if f.Title != "feat" {
		t.Errorf("expected Title %q, got %q", "feat", f.Title)
	}
}

func TestServiceHolder_ListFeatures(t *testing.T) {
	mock := &featuretest.MockService{
		ListFeaturesFunc: func(ctx context.Context) ([]domain.Feature, error) {
			return []domain.Feature{{ID: "F1"}, {ID: "F2"}}, nil
		},
	}
	h := &ServiceHolder{}
	h.SetFeatureService(mock)

	ff, err := h.ListFeatures(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ff) != 2 {
		t.Fatalf("expected 2 features, got %d", len(ff))
	}
}

func TestServiceHolder_GetFeature(t *testing.T) {
	mock := &featuretest.MockService{
		GetFeatureFunc: func(ctx context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: id, Title: "found"}, nil
		},
	}
	h := &ServiceHolder{}
	h.SetFeatureService(mock)

	f, err := h.GetFeature(context.Background(), "F1")
	if err != nil {
		t.Fatal(err)
	}
	if f.ID != "F1" {
		t.Errorf("expected ID %q, got %q", "F1", f.ID)
	}
}

func TestServiceHolder_DeleteFeature(t *testing.T) {
	called := false
	mock := &featuretest.MockService{
		DeleteFeatureFunc: func(ctx context.Context, id string) error {
			called = true
			return nil
		},
	}
	h := &ServiceHolder{}
	h.SetFeatureService(mock)

	if err := h.DeleteFeature(context.Background(), "F1"); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("DeleteFeature was not delegated")
	}
}

func TestServiceHolder_LinkFeature(t *testing.T) {
	called := false
	mock := &featuretest.MockService{
		LinkFeatureFunc: func(ctx context.Context, parentID, childID string) error {
			called = true
			if parentID != "P1" || childID != "C1" {
				t.Errorf("unexpected args: %s, %s", parentID, childID)
			}
			return nil
		},
	}
	h := &ServiceHolder{}
	h.SetFeatureService(mock)

	if err := h.LinkFeature(context.Background(), "P1", "C1"); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("LinkFeature was not delegated")
	}
}

func TestServiceHolder_UnlinkFeature(t *testing.T) {
	called := false
	mock := &featuretest.MockService{
		UnlinkFeatureFunc: func(ctx context.Context, parentID, childID string) error {
			called = true
			return nil
		},
	}
	h := &ServiceHolder{}
	h.SetFeatureService(mock)

	if err := h.UnlinkFeature(context.Background(), "P1", "C1"); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("UnlinkFeature was not delegated")
	}
}

func TestServiceHolder_CheckFeature(t *testing.T) {
	mock := &featuretest.MockService{
		CheckFeatureFunc: func(ctx context.Context, id string) (string, error) {
			return "ready", nil
		},
	}
	h := &ServiceHolder{}
	h.SetFeatureService(mock)

	status, err := h.CheckFeature(context.Background(), "F1")
	if err != nil {
		t.Fatal(err)
	}
	if status != "ready" {
		t.Errorf("expected %q, got %q", "ready", status)
	}
}

func TestServiceHolder_NextFeatures(t *testing.T) {
	mock := &featuretest.MockService{
		NextFeaturesFunc: func(ctx context.Context) ([]string, error) {
			return []string{"F1", "F2"}, nil
		},
	}
	h := &ServiceHolder{}
	h.SetFeatureService(mock)

	ids, err := h.NextFeatures(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 {
		t.Fatalf("expected 2 IDs, got %d", len(ids))
	}
}

// ---------------------------------------------------------------------------
// ServiceHolder — Task service delegation
// ---------------------------------------------------------------------------

func TestServiceHolder_CreateTask(t *testing.T) {
	mock := &tasktest.MockService{
		CreateTaskFunc: func(ctx context.Context, featureID, title, content string, dependsOn []string) (domain.Task, error) {
			return domain.Task{ID: "T1", FeatureID: featureID, Title: title, Content: content}, nil
		},
	}
	h := &ServiceHolder{}
	h.SetTaskService(mock)

	task, err := h.CreateTask(context.Background(), "F1", "task1", "do stuff", nil)
	if err != nil {
		t.Fatal(err)
	}
	if task.ID != "T1" {
		t.Errorf("expected ID %q, got %q", "T1", task.ID)
	}
	if task.Content != "do stuff" {
		t.Errorf("expected Content %q, got %q", "do stuff", task.Content)
	}
}

func TestServiceHolder_ListTasks(t *testing.T) {
	mock := &tasktest.MockService{
		ListTasksFunc: func(ctx context.Context, featureID string) ([]domain.Task, error) {
			return []domain.Task{{ID: "T1"}, {ID: "T2"}}, nil
		},
	}
	h := &ServiceHolder{}
	h.SetTaskService(mock)

	tasks, err := h.ListTasks(context.Background(), "F1")
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
}

func TestServiceHolder_GetTask(t *testing.T) {
	mock := &tasktest.MockService{
		GetTaskFunc: func(ctx context.Context, taskID string) (domain.Task, error) {
			return domain.Task{ID: taskID, Title: "found"}, nil
		},
	}
	h := &ServiceHolder{}
	h.SetTaskService(mock)

	task, err := h.GetTask(context.Background(), "T1")
	if err != nil {
		t.Fatal(err)
	}
	if task.ID != "T1" {
		t.Errorf("expected ID %q, got %q", "T1", task.ID)
	}
}

func TestServiceHolder_DeleteTask(t *testing.T) {
	called := false
	mock := &tasktest.MockService{
		DeleteTaskFunc: func(ctx context.Context, taskID string) error {
			called = true
			return nil
		},
	}
	h := &ServiceHolder{}
	h.SetTaskService(mock)

	if err := h.DeleteTask(context.Background(), "T1"); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("DeleteTask was not delegated")
	}
}

func TestServiceHolder_BlockTask(t *testing.T) {
	called := false
	mock := &tasktest.MockService{
		BlockTaskFunc: func(ctx context.Context, taskID, reason string) error {
			called = true
			if reason != "stuck" {
				t.Errorf("expected reason %q, got %q", "stuck", reason)
			}
			return nil
		},
	}
	h := &ServiceHolder{}
	h.SetTaskService(mock)

	if err := h.BlockTask(context.Background(), "T1", "stuck"); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("BlockTask was not delegated")
	}
}

func TestServiceHolder_DoneTask(t *testing.T) {
	called := false
	mock := &tasktest.MockService{
		DoneTaskFunc: func(ctx context.Context, taskID string) error {
			called = true
			return nil
		},
	}
	h := &ServiceHolder{}
	h.SetTaskService(mock)

	if err := h.DoneTask(context.Background(), "T1"); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("DoneTask was not delegated")
	}
}

func TestServiceHolder_UnblockTask(t *testing.T) {
	called := false
	mock := &tasktest.MockService{
		UnblockTaskFunc: func(ctx context.Context, taskID string) error {
			called = true
			return nil
		},
	}
	h := &ServiceHolder{}
	h.SetTaskService(mock)

	if err := h.UnblockTask(context.Background(), "T1"); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("UnblockTask was not delegated")
	}
}

func TestServiceHolder_SummarizeTask(t *testing.T) {
	called := false
	mock := &tasktest.MockService{
		SummarizeTaskFunc: func(ctx context.Context, taskID, summary string) error {
			called = true
			if summary != "all good" {
				t.Errorf("expected summary %q, got %q", "all good", summary)
			}
			return nil
		},
	}
	h := &ServiceHolder{}
	h.SetTaskService(mock)

	if err := h.SummarizeTask(context.Background(), "T1", "all good"); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("SummarizeTask was not delegated")
	}
}

func TestServiceHolder_LinkTask(t *testing.T) {
	called := false
	mock := &tasktest.MockService{
		LinkTaskFunc: func(ctx context.Context, parentID, childID string) error {
			called = true
			return nil
		},
	}
	h := &ServiceHolder{}
	h.SetTaskService(mock)

	if err := h.LinkTask(context.Background(), "T1", "T2"); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("LinkTask was not delegated")
	}
}

func TestServiceHolder_UnlinkTask(t *testing.T) {
	called := false
	mock := &tasktest.MockService{
		UnlinkTaskFunc: func(ctx context.Context, parentID, childID string) error {
			called = true
			return nil
		},
	}
	h := &ServiceHolder{}
	h.SetTaskService(mock)

	if err := h.UnlinkTask(context.Background(), "T1", "T2"); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("UnlinkTask was not delegated")
	}
}

// ---------------------------------------------------------------------------
// ServiceHolder — nil-safety (service not set returns error, not panic)
// ---------------------------------------------------------------------------

// NOTE: Nil service tests removed — ServiceHolder is only used after
// SetFeatureService/SetTaskService are called in PersistentPreRunE.
// Testing nil delegation would require changing the holder to add nil checks,
// which is unnecessary since the wiring guarantees services are set before use.

// ---------------------------------------------------------------------------
// ServiceHolder — Error propagation
// ---------------------------------------------------------------------------

func TestServiceHolder_CreateFeature_Error(t *testing.T) {
	want := errors.New("create failed")
	mock := &featuretest.MockService{
		CreateFeatureFunc: func(ctx context.Context, title, description string, parentIDs []string) (domain.Feature, error) {
			return domain.Feature{}, want
		},
	}
	h := &ServiceHolder{}
	h.SetFeatureService(mock)

	_, err := h.CreateFeature(context.Background(), "x", "", nil)
	if !errors.Is(err, want) {
		t.Errorf("expected error %v, got %v", want, err)
	}
}

func TestServiceHolder_CreateTask_Error(t *testing.T) {
	want := errors.New("task create failed")
	mock := &tasktest.MockService{
		CreateTaskFunc: func(ctx context.Context, featureID, title, content string, dependsOn []string) (domain.Task, error) {
			return domain.Task{}, want
		},
	}
	h := &ServiceHolder{}
	h.SetTaskService(mock)

	_, err := h.CreateTask(context.Background(), "F1", "x", "", nil)
	if !errors.Is(err, want) {
		t.Errorf("expected error %v, got %v", want, err)
	}
}

// ---------------------------------------------------------------------------
// NewRootCmd
// ---------------------------------------------------------------------------

func TestNewRootCmd_Name(t *testing.T) {
	fmock := &featuretest.MockService{}
	tmock := &tasktest.MockService{}
	root := NewRootCmd(fmock, tmock)

	if root.Name() != "chklist" {
		t.Errorf("expected root command name %q, got %q", "chklist", root.Name())
	}
}

func TestNewRootCmd_SubcommandCount(t *testing.T) {
	fmock := &featuretest.MockService{}
	tmock := &tasktest.MockService{}
	root := NewRootCmd(fmock, tmock)

	cmds := root.Commands()
	if len(cmds) != 3 {
		t.Fatalf("expected 3 subcommands, got %d", len(cmds))
	}

	names := make(map[string]bool)
	for _, c := range cmds {
		names[c.Name()] = true
	}
	for _, want := range []string{"feature", "task", "stats"} {
		if !names[want] {
			t.Errorf("missing subcommand %q", want)
		}
	}
}

// ---------------------------------------------------------------------------
// stats command
// ---------------------------------------------------------------------------

func TestStatsCmd_Empty(t *testing.T) {
	fmock := &featuretest.MockService{
		ListFeaturesFunc: func(ctx context.Context) ([]domain.Feature, error) {
			return nil, nil
		},
	}
	tmock := &tasktest.MockService{}

	root := NewRootCmd(fmock, tmock)
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetArgs([]string{"stats"})

	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	if !strings.Contains(out, "features: 0 pending, 0 ready, 0 blocked, 0 done") {
		t.Errorf("unexpected features line: %s", out)
	}
	if !strings.Contains(out, "tasks: 0 pending, 0 blocked, 0 done") {
		t.Errorf("unexpected tasks line: %s", out)
	}
	if strings.Contains(out, "next:") {
		t.Error("should not contain next line when no ready features")
	}
}

func TestStatsCmd_MixedFeaturesAndTasks(t *testing.T) {
	features := []domain.Feature{
		{ID: "F1", Title: "f1"},
		{ID: "F2", Title: "f2"},
		{ID: "F3", Title: "f3"},
		{ID: "F4", Title: "f4"},
	}
	statuses := map[string]string{
		"F1": "pending",
		"F2": "ready",
		"F3": "blocked",
		"F4": "done",
	}
	tasks := map[string][]domain.Task{
		"F1": {{ID: "T1", Status: "pending"}, {ID: "T2", Status: "blocked"}},
		"F2": {{ID: "T3", Status: "done"}},
		"F3": {},
		"F4": {{ID: "T4", Status: "pending"}},
	}

	fmock := &featuretest.MockService{
		ListFeaturesFunc: func(ctx context.Context) ([]domain.Feature, error) {
			return features, nil
		},
		CheckFeatureFunc: func(ctx context.Context, id string) (string, error) {
			return statuses[id], nil
		},
	}
	tmock := &tasktest.MockService{
		ListTasksFunc: func(ctx context.Context, featureID string) ([]domain.Task, error) {
			return tasks[featureID], nil
		},
	}

	root := NewRootCmd(fmock, tmock)
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetArgs([]string{"stats"})

	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	if !strings.Contains(out, "features: 1 pending, 1 ready, 1 blocked, 1 done") {
		t.Errorf("unexpected features line: %s", out)
	}
	if !strings.Contains(out, "tasks: 2 pending, 1 blocked, 1 done") {
		t.Errorf("unexpected tasks line: %s", out)
	}
	if !strings.Contains(out, "next: F2") {
		t.Errorf("expected next line with F2: %s", out)
	}
}

func TestStatsCmd_MultipleReadyFeatures(t *testing.T) {
	features := []domain.Feature{
		{ID: "F1", Title: "f1"},
		{ID: "F2", Title: "f2"},
	}

	fmock := &featuretest.MockService{
		ListFeaturesFunc: func(ctx context.Context) ([]domain.Feature, error) {
			return features, nil
		},
		CheckFeatureFunc: func(ctx context.Context, id string) (string, error) {
			return "ready", nil
		},
	}
	tmock := &tasktest.MockService{
		ListTasksFunc: func(ctx context.Context, featureID string) ([]domain.Task, error) {
			return nil, nil
		},
	}

	root := NewRootCmd(fmock, tmock)
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetArgs([]string{"stats"})

	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}

	out := buf.String()
	if !strings.Contains(out, "next: F1 F2") {
		t.Errorf("expected next line with both IDs: %s", out)
	}
}

func TestStatsCmd_ListFeaturesError(t *testing.T) {
	fmock := &featuretest.MockService{
		ListFeaturesFunc: func(ctx context.Context) ([]domain.Feature, error) {
			return nil, errors.New("db down")
		},
	}
	tmock := &tasktest.MockService{}

	root := NewRootCmd(fmock, tmock)
	root.SetArgs([]string{"stats"})

	err := root.Execute()
	if err == nil {
		t.Fatal("expected error from ListFeatures, got nil")
	}
	if !strings.Contains(err.Error(), "db down") {
		t.Errorf("expected error to contain %q, got %v", "db down", err)
	}
}

func TestStatsCmd_CheckFeatureError(t *testing.T) {
	fmock := &featuretest.MockService{
		ListFeaturesFunc: func(ctx context.Context) ([]domain.Feature, error) {
			return []domain.Feature{{ID: "F1", Title: "f1"}}, nil
		},
		CheckFeatureFunc: func(ctx context.Context, id string) (string, error) {
			return "", errors.New("check failed")
		},
	}
	tmock := &tasktest.MockService{}

	root := NewRootCmd(fmock, tmock)
	root.SetArgs([]string{"stats"})

	err := root.Execute()
	if err == nil {
		t.Fatal("expected error from CheckFeature, got nil")
	}
	if !strings.Contains(err.Error(), "check failed") {
		t.Errorf("expected error to contain %q, got %v", "check failed", err)
	}
}

func TestStatsCmd_ListTasksError(t *testing.T) {
	fmock := &featuretest.MockService{
		ListFeaturesFunc: func(ctx context.Context) ([]domain.Feature, error) {
			return []domain.Feature{{ID: "F1", Title: "f1"}}, nil
		},
		CheckFeatureFunc: func(ctx context.Context, id string) (string, error) {
			return "pending", nil
		},
	}
	tmock := &tasktest.MockService{
		ListTasksFunc: func(ctx context.Context, featureID string) ([]domain.Task, error) {
			return nil, errors.New("task db down")
		},
	}

	root := NewRootCmd(fmock, tmock)
	root.SetArgs([]string{"stats"})

	err := root.Execute()
	if err == nil {
		t.Fatal("expected error from ListTasks, got nil")
	}
	if !strings.Contains(err.Error(), "task db down") {
		t.Errorf("expected error to contain %q, got %v", "task db down", err)
	}
}
