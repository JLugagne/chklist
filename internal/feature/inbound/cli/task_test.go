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
// newTaskCmd
// ---------------------------------------------------------------------------

func TestNewTaskCmd_HasSubcommands(t *testing.T) {
	fmock := &featuretest.MockService{}
	tmock := &tasktest.MockService{}
	cmd := newTaskCmd(fmock, tmock)

	names := make(map[string]bool)
	for _, sub := range cmd.Commands() {
		names[sub.Name()] = true
	}

	expected := []string{
		"create", "list", "delete", "done", "block",
		"unblock", "inspect", "summarize", "link", "unlink",
	}
	for _, name := range expected {
		if !names[name] {
			t.Errorf("expected subcommand %q not found", name)
		}
	}
}

// ---------------------------------------------------------------------------
// newTaskCreateCmd
// ---------------------------------------------------------------------------

func TestNewTaskCreateCmd_Success_NoDeps(t *testing.T) {
	var gotFeatID, gotTitle, gotContent string
	var gotDeps []string

	mock := &tasktest.MockService{
		CreateTaskFunc: func(_ context.Context, featureID, title, content string, dependsOn []string) (domain.Task, error) {
			gotFeatID = featureID
			gotTitle = title
			gotContent = content
			gotDeps = dependsOn
			return domain.Task{ID: "TASK01", FeatureID: featureID, Title: title, Status: "pending"}, nil
		},
	}

	cmd := newTaskCreateCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01", "My Task"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotFeatID != "FEAT01" {
		t.Errorf("featureID = %q, want %q", gotFeatID, "FEAT01")
	}
	if gotTitle != "My Task" {
		t.Errorf("title = %q, want %q", gotTitle, "My Task")
	}
	if gotContent != "" {
		t.Errorf("content = %q, want empty", gotContent)
	}
	if len(gotDeps) != 0 {
		t.Errorf("deps = %v, want empty", gotDeps)
	}

	out := strings.TrimSpace(buf.String())
	if out != "TASK01" {
		t.Errorf("output = %q, want %q", out, "TASK01")
	}
}

// NOTE: Testing stdin content piping is not feasible in unit tests because
// task_create.go checks os.Stdin.Stat() for ModeCharDevice, which ignores
// cmd.SetIn(). This path is covered by the e2e tests in cmd/task_e2e_test.go.

func TestNewTaskCreateCmd_Success_WithDependsOnFlag(t *testing.T) {
	var gotDeps []string

	mock := &tasktest.MockService{
		CreateTaskFunc: func(_ context.Context, _, _, _ string, dependsOn []string) (domain.Task, error) {
			gotDeps = dependsOn
			return domain.Task{ID: "TASK03"}, nil
		},
	}

	cmd := newTaskCreateCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01", "Dep Task", "--depends-on", "DEP1,DEP2,DEP3"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(gotDeps) != 3 {
		t.Fatalf("deps len = %d, want 3; got %v", len(gotDeps), gotDeps)
	}
	want := []string{"DEP1", "DEP2", "DEP3"}
	for i, w := range want {
		if gotDeps[i] != w {
			t.Errorf("deps[%d] = %q, want %q", i, gotDeps[i], w)
		}
	}
}

func TestNewTaskCreateCmd_ServiceError(t *testing.T) {
	mock := &tasktest.MockService{
		CreateTaskFunc: func(_ context.Context, _, _, _ string, _ []string) (domain.Task, error) {
			return domain.Task{}, errors.New("create failed")
		},
	}

	cmd := newTaskCreateCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01", "Bad Task"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "create failed") {
		t.Errorf("error = %q, want to contain %q", err.Error(), "create failed")
	}
}

// ---------------------------------------------------------------------------
// newTaskListCmd
// ---------------------------------------------------------------------------

func TestNewTaskListCmd_EmptyList(t *testing.T) {
	mock := &tasktest.MockService{
		ListTasksFunc: func(_ context.Context, _ string) ([]domain.Task, error) {
			return nil, nil
		},
	}

	cmd := newTaskListCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "| ID |") {
		t.Errorf("expected header row, got: %q", out)
	}
	// Should have header + separator = 2 lines, no data rows
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Errorf("expected 2 lines (header only), got %d: %v", len(lines), lines)
	}
}

func TestNewTaskListCmd_WithTasks(t *testing.T) {
	mock := &tasktest.MockService{
		ListTasksFunc: func(_ context.Context, _ string) ([]domain.Task, error) {
			return []domain.Task{
				{ID: "T1", Title: "First", Status: "pending", Retries: 0},
				{ID: "T2", Title: "Second", Status: "done", Retries: 2},
			}, nil
		},
	}

	cmd := newTaskListCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "| T1 |") {
		t.Errorf("missing T1 in output: %q", out)
	}
	if !strings.Contains(out, "| T2 |") {
		t.Errorf("missing T2 in output: %q", out)
	}
	if !strings.Contains(out, "pending") {
		t.Errorf("missing pending status: %q", out)
	}
	if !strings.Contains(out, "done") {
		t.Errorf("missing done status: %q", out)
	}
}

func TestNewTaskListCmd_BlockedShowsReason(t *testing.T) {
	mock := &tasktest.MockService{
		ListTasksFunc: func(_ context.Context, _ string) ([]domain.Task, error) {
			return []domain.Task{
				{ID: "T1", Title: "Stuck", Status: "blocked", BlockReason: "waiting on API"},
			}, nil
		},
	}

	cmd := newTaskListCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "blocked (reason: waiting on API)") {
		t.Errorf("expected block reason in output, got: %q", out)
	}
}

func TestNewTaskListCmd_StatusFilter(t *testing.T) {
	mock := &tasktest.MockService{
		ListTasksFunc: func(_ context.Context, _ string) ([]domain.Task, error) {
			return []domain.Task{
				{ID: "T1", Title: "Pending One", Status: "pending"},
				{ID: "T2", Title: "Done One", Status: "done"},
				{ID: "T3", Title: "Blocked One", Status: "blocked"},
			}, nil
		},
	}

	cmd := newTaskListCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01", "--status", "pending"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "T1") {
		t.Errorf("expected T1 (pending) in output: %q", out)
	}
	if strings.Contains(out, "T2") {
		t.Errorf("T2 (done) should be filtered out: %q", out)
	}
	if strings.Contains(out, "T3") {
		t.Errorf("T3 (blocked) should be filtered out: %q", out)
	}
}

func TestNewTaskListCmd_ServiceError(t *testing.T) {
	mock := &tasktest.MockService{
		ListTasksFunc: func(_ context.Context, _ string) ([]domain.Task, error) {
			return nil, errors.New("list failed")
		},
	}

	cmd := newTaskListCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "list failed") {
		t.Errorf("error = %q, want to contain %q", err.Error(), "list failed")
	}
}

// ---------------------------------------------------------------------------
// newTaskDeleteCmd
// ---------------------------------------------------------------------------

func TestNewTaskDeleteCmd_Success(t *testing.T) {
	var gotID string
	mock := &tasktest.MockService{
		DeleteTaskFunc: func(_ context.Context, taskID string) error {
			gotID = taskID
			return nil
		},
	}

	cmd := newTaskDeleteCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotID != "TASK01" {
		t.Errorf("taskID = %q, want %q", gotID, "TASK01")
	}
}

func TestNewTaskDeleteCmd_ServiceError(t *testing.T) {
	mock := &tasktest.MockService{
		DeleteTaskFunc: func(_ context.Context, _ string) error {
			return errors.New("delete failed")
		},
	}

	cmd := newTaskDeleteCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ---------------------------------------------------------------------------
// newTaskDoneCmd
// ---------------------------------------------------------------------------

func TestNewTaskDoneCmd_Success(t *testing.T) {
	var gotID string
	tmock := &tasktest.MockService{
		GetTaskFunc: func(_ context.Context, taskID string) (domain.Task, error) {
			return domain.Task{ID: taskID, FeatureID: "FEAT01", Status: "pending"}, nil
		},
		DoneTaskFunc: func(_ context.Context, taskID string) error {
			gotID = taskID
			return nil
		},
		NextTasksFunc: func(_ context.Context, _ string) ([]string, error) {
			return nil, nil
		},
	}
	fmock := &featuretest.MockService{
		NextFeaturesFunc: func(_ context.Context) ([]string, error) {
			return nil, nil
		},
	}

	cmd := newTaskDoneCmd(tmock, fmock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotID != "TASK01" {
		t.Errorf("taskID = %q, want %q", gotID, "TASK01")
	}
}

func TestNewTaskDoneCmd_PrintsNextTasks(t *testing.T) {
	tmock := &tasktest.MockService{
		GetTaskFunc: func(_ context.Context, taskID string) (domain.Task, error) {
			return domain.Task{ID: taskID, FeatureID: "FEAT01", Status: "pending"}, nil
		},
		DoneTaskFunc: func(_ context.Context, _ string) error { return nil },
		NextTasksFunc: func(_ context.Context, _ string) ([]string, error) {
			return []string{"NEXT01", "NEXT02"}, nil
		},
	}
	fmock := &featuretest.MockService{
		NextFeaturesFunc: func(_ context.Context) ([]string, error) {
			return []string{"FEAT02"}, nil
		},
	}

	buf := new(bytes.Buffer)
	cmd := newTaskDoneCmd(tmock, fmock)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "NEXT01") {
		t.Errorf("expected NEXT01 in output, got %q", out)
	}
	if !strings.Contains(out, "NEXT02") {
		t.Errorf("expected NEXT02 in output, got %q", out)
	}
	if !strings.Contains(out, "FEAT02") {
		t.Errorf("expected FEAT02 in output, got %q", out)
	}
}

func TestNewTaskDoneCmd_ServiceError(t *testing.T) {
	tmock := &tasktest.MockService{
		GetTaskFunc: func(_ context.Context, taskID string) (domain.Task, error) {
			return domain.Task{ID: taskID, FeatureID: "FEAT01", Status: "pending"}, nil
		},
		DoneTaskFunc: func(_ context.Context, _ string) error {
			return errors.New("done failed")
		},
	}
	fmock := &featuretest.MockService{}

	cmd := newTaskDoneCmd(tmock, fmock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01"})

	if err := cmd.Execute(); err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ---------------------------------------------------------------------------
// newTaskBlockCmd
// ---------------------------------------------------------------------------

func TestNewTaskBlockCmd_Success(t *testing.T) {
	var gotID, gotReason string
	mock := &tasktest.MockService{
		GetTaskFunc: func(_ context.Context, taskID string) (domain.Task, error) {
			return domain.Task{ID: taskID, FeatureID: "FEAT01", Status: "pending"}, nil
		},
		BlockTaskFunc: func(_ context.Context, taskID, reason string) error {
			gotID = taskID
			gotReason = reason
			return nil
		},
		NextTasksFunc: func(_ context.Context, _ string) ([]string, error) {
			return nil, nil
		},
	}
	fmock := &featuretest.MockService{
		NextFeaturesFunc: func(_ context.Context) ([]string, error) {
			return nil, nil
		},
	}

	cmd := newTaskBlockCmd(mock, fmock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetIn(strings.NewReader("waiting for dependency"))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotID != "TASK01" {
		t.Errorf("taskID = %q, want %q", gotID, "TASK01")
	}
	if gotReason != "waiting for dependency" {
		t.Errorf("reason = %q, want %q", gotReason, "waiting for dependency")
	}
}

func TestNewTaskBlockCmd_ServiceError(t *testing.T) {
	mock := &tasktest.MockService{
		GetTaskFunc: func(_ context.Context, taskID string) (domain.Task, error) {
			return domain.Task{ID: taskID, FeatureID: "FEAT01", Status: "pending"}, nil
		},
		BlockTaskFunc: func(_ context.Context, _, _ string) error {
			return errors.New("block failed")
		},
	}
	fmock := &featuretest.MockService{}

	cmd := newTaskBlockCmd(mock, fmock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetIn(strings.NewReader("reason"))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ---------------------------------------------------------------------------
// newTaskUnblockCmd
// ---------------------------------------------------------------------------

func TestNewTaskUnblockCmd_Success(t *testing.T) {
	var gotID string
	mock := &tasktest.MockService{
		UnblockTaskFunc: func(_ context.Context, taskID string) error {
			gotID = taskID
			return nil
		},
	}

	cmd := newTaskUnblockCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotID != "TASK01" {
		t.Errorf("taskID = %q, want %q", gotID, "TASK01")
	}
}

func TestNewTaskUnblockCmd_ServiceError(t *testing.T) {
	mock := &tasktest.MockService{
		UnblockTaskFunc: func(_ context.Context, _ string) error {
			return errors.New("unblock failed")
		},
	}

	cmd := newTaskUnblockCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ---------------------------------------------------------------------------
// newTaskSummarizeCmd
// ---------------------------------------------------------------------------

func TestNewTaskSummarizeCmd_Success(t *testing.T) {
	var gotID, gotSummary string
	mock := &tasktest.MockService{
		SummarizeTaskFunc: func(_ context.Context, taskID, summary string) error {
			gotID = taskID
			gotSummary = summary
			return nil
		},
	}

	cmd := newTaskSummarizeCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetIn(strings.NewReader("completed all items"))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotID != "TASK01" {
		t.Errorf("taskID = %q, want %q", gotID, "TASK01")
	}
	if gotSummary != "completed all items" {
		t.Errorf("summary = %q, want %q", gotSummary, "completed all items")
	}
}

func TestNewTaskSummarizeCmd_ServiceError(t *testing.T) {
	mock := &tasktest.MockService{
		SummarizeTaskFunc: func(_ context.Context, _, _ string) error {
			return errors.New("summarize failed")
		},
	}

	cmd := newTaskSummarizeCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetIn(strings.NewReader("summary"))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ---------------------------------------------------------------------------
// newTaskInspectCmd
// ---------------------------------------------------------------------------

func TestNewTaskInspectCmd_AllFields(t *testing.T) {
	mock := &tasktest.MockService{
		GetTaskFunc: func(_ context.Context, taskID string) (domain.Task, error) {
			return domain.Task{
				ID:          taskID,
				FeatureID:   "FEAT01",
				Title:       "Full Task",
				Content:     "do the thing",
				Summary:     "did the thing",
				Status:      "done",
				BlockReason: "was blocked",
				Retries:     2,
				DependsOn:   []string{"DEP1", "DEP2"},
			}, nil
		},
	}

	cmd := newTaskInspectCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	checks := []string{
		"# Full Task",
		"**ID:** TASK01",
		"**Feature:** FEAT01",
		"**Status:** done",
		"**Retries:** 2",
		"**Depends On:** DEP1, DEP2",
		"**Block Reason:** was blocked",
		"## Content",
		"do the thing",
		"## Summary",
		"did the thing",
	}
	for _, want := range checks {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\nfull output:\n%s", want, out)
		}
	}
}

func TestNewTaskInspectCmd_Minimal(t *testing.T) {
	mock := &tasktest.MockService{
		GetTaskFunc: func(_ context.Context, taskID string) (domain.Task, error) {
			return domain.Task{
				ID:        taskID,
				FeatureID: "FEAT01",
				Title:     "Simple",
				Status:    "pending",
			}, nil
		},
	}

	cmd := newTaskInspectCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "# Simple") {
		t.Errorf("missing title: %q", out)
	}
	// Optional fields should NOT appear
	if strings.Contains(out, "Depends On") {
		t.Errorf("should not show Depends On when empty: %q", out)
	}
	if strings.Contains(out, "Block Reason") {
		t.Errorf("should not show Block Reason when empty: %q", out)
	}
	if strings.Contains(out, "## Content") {
		t.Errorf("should not show Content section when empty: %q", out)
	}
	if strings.Contains(out, "## Summary") {
		t.Errorf("should not show Summary section when empty: %q", out)
	}
}

func TestNewTaskInspectCmd_WithDeps_DoneDependencies(t *testing.T) {
	callCount := 0
	mock := &tasktest.MockService{
		GetTaskFunc: func(_ context.Context, taskID string) (domain.Task, error) {
			callCount++
			if taskID == "TASK01" {
				return domain.Task{
					ID:        "TASK01",
					FeatureID: "FEAT01",
					Title:     "Main Task",
					Status:    "pending",
					DependsOn: []string{"DEP1"},
				}, nil
			}
			if taskID == "DEP1" {
				return domain.Task{
					ID:      "DEP1",
					Title:   "Dep Task",
					Status:  "done",
					Summary: "dep completed",
				}, nil
			}
			return domain.Task{}, errors.New("unknown task")
		},
	}

	cmd := newTaskInspectCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01", "--with-deps"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "## Dependency Summaries") {
		t.Errorf("missing dependency summaries section: %q", out)
	}
	if !strings.Contains(out, "### Dep Task (DEP1)") {
		t.Errorf("missing dep task header: %q", out)
	}
	if !strings.Contains(out, "dep completed") {
		t.Errorf("missing dep summary: %q", out)
	}
}

func TestNewTaskInspectCmd_WithDeps_SkipsNonDone(t *testing.T) {
	mock := &tasktest.MockService{
		GetTaskFunc: func(_ context.Context, taskID string) (domain.Task, error) {
			if taskID == "TASK01" {
				return domain.Task{
					ID:        "TASK01",
					FeatureID: "FEAT01",
					Title:     "Main",
					Status:    "pending",
					DependsOn: []string{"DEP1"},
				}, nil
			}
			if taskID == "DEP1" {
				return domain.Task{
					ID:     "DEP1",
					Title:  "Not Done",
					Status: "pending",
				}, nil
			}
			return domain.Task{}, errors.New("unknown")
		},
	}

	cmd := newTaskInspectCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01", "--with-deps"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	// Should have the section header but no dep entries
	if !strings.Contains(out, "## Dependency Summaries") {
		t.Errorf("missing dependency summaries section: %q", out)
	}
	if strings.Contains(out, "### Not Done") {
		t.Errorf("non-done dep should be skipped: %q", out)
	}
}

func TestNewTaskInspectCmd_WithDeps_ErrorOnDepLookup(t *testing.T) {
	mock := &tasktest.MockService{
		GetTaskFunc: func(_ context.Context, taskID string) (domain.Task, error) {
			if taskID == "TASK01" {
				return domain.Task{
					ID:        "TASK01",
					FeatureID: "FEAT01",
					Title:     "Main",
					Status:    "pending",
					DependsOn: []string{"BADID"},
				}, nil
			}
			return domain.Task{}, errors.New("task not found")
		},
	}

	cmd := newTaskInspectCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01", "--with-deps"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "### BADID") {
		t.Errorf("expected error entry for BADID: %q", out)
	}
	if !strings.Contains(out, "error:") {
		t.Errorf("expected error message in output: %q", out)
	}
}

func TestNewTaskInspectCmd_GetTaskError(t *testing.T) {
	mock := &tasktest.MockService{
		GetTaskFunc: func(_ context.Context, _ string) (domain.Task, error) {
			return domain.Task{}, errors.New("show failed")
		},
	}

	cmd := newTaskInspectCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "show failed") {
		t.Errorf("error = %q, want to contain %q", err.Error(), "show failed")
	}
}

// ---------------------------------------------------------------------------
// newTaskLinkCmd
// ---------------------------------------------------------------------------

func TestNewTaskLinkCmd_Success(t *testing.T) {
	var gotParent, gotChild string
	mock := &tasktest.MockService{
		LinkTaskFunc: func(_ context.Context, parentID, childID string) error {
			gotParent = parentID
			gotChild = childID
			return nil
		},
	}

	cmd := newTaskLinkCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"PARENT01", "CHILD01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotParent != "PARENT01" {
		t.Errorf("parentID = %q, want %q", gotParent, "PARENT01")
	}
	if gotChild != "CHILD01" {
		t.Errorf("childID = %q, want %q", gotChild, "CHILD01")
	}
}

func TestNewTaskLinkCmd_ServiceError(t *testing.T) {
	mock := &tasktest.MockService{
		LinkTaskFunc: func(_ context.Context, _, _ string) error {
			return errors.New("link failed")
		},
	}

	cmd := newTaskLinkCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"P1", "C1"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ---------------------------------------------------------------------------
// newTaskUnlinkCmd
// ---------------------------------------------------------------------------

func TestNewTaskUnlinkCmd_Success(t *testing.T) {
	var gotParent, gotChild string
	mock := &tasktest.MockService{
		UnlinkTaskFunc: func(_ context.Context, parentID, childID string) error {
			gotParent = parentID
			gotChild = childID
			return nil
		},
	}

	cmd := newTaskUnlinkCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"PARENT01", "CHILD01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotParent != "PARENT01" {
		t.Errorf("parentID = %q, want %q", gotParent, "PARENT01")
	}
	if gotChild != "CHILD01" {
		t.Errorf("childID = %q, want %q", gotChild, "CHILD01")
	}
}

func TestNewTaskUnlinkCmd_ServiceError(t *testing.T) {
	mock := &tasktest.MockService{
		UnlinkTaskFunc: func(_ context.Context, _, _ string) error {
			return errors.New("unlink failed")
		},
	}

	cmd := newTaskUnlinkCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"P1", "C1"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ---------------------------------------------------------------------------
// newTaskStartCmd
// ---------------------------------------------------------------------------

func TestNewTaskStartCmd_Success(t *testing.T) {
	mock := &tasktest.MockService{
		StartTaskFunc: func(_ context.Context, taskID string) (domain.Task, error) {
			return domain.Task{
				ID:        taskID,
				FeatureID: "FEAT01",
				Title:     "Start Me",
				Status:    domain.StatusRunning,
			}, nil
		},
	}

	cmd := newTaskStartCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "Start Me") {
		t.Errorf("expected title in output, got: %q", out)
	}
	if !strings.Contains(out, "running") {
		t.Errorf("expected status 'running' in output, got: %q", out)
	}
}

func TestNewTaskStartCmd_AlreadyRunning(t *testing.T) {
	mock := &tasktest.MockService{
		StartTaskFunc: func(_ context.Context, taskID string) (domain.Task, error) {
			return domain.Task{
				ID:        taskID,
				FeatureID: "FEAT01",
				Title:     "Already Running",
				Status:    domain.StatusRunning,
			}, nil
		},
	}

	cmd := newTaskStartCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("expected no error for already-running task, got: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "Already Running") {
		t.Errorf("expected title in output, got: %q", out)
	}
}

func TestNewTaskStartCmd_Error(t *testing.T) {
	mock := &tasktest.MockService{
		StartTaskFunc: func(_ context.Context, _ string) (domain.Task, error) {
			return domain.Task{}, errors.New("start failed")
		},
	}

	cmd := newTaskStartCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "start failed") {
		t.Errorf("error = %q, want to contain %q", err.Error(), "start failed")
	}
}

// ---------------------------------------------------------------------------
// newTaskBlockedCmd
// ---------------------------------------------------------------------------

func TestNewTaskBlockedCmd_Empty(t *testing.T) {
	mock := &tasktest.MockService{
		BlockedTasksFunc: func(_ context.Context) ([]domain.Task, error) {
			return nil, nil
		},
	}

	cmd := newTaskBlockedCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "| ID |") {
		t.Errorf("expected table header in output, got: %q", out)
	}
}

func TestNewTaskBlockedCmd_WithTasks(t *testing.T) {
	mock := &tasktest.MockService{
		BlockedTasksFunc: func(_ context.Context) ([]domain.Task, error) {
			return []domain.Task{
				{ID: "T1", Title: "Stuck Task", FeatureID: "FEAT01", Status: domain.StatusBlocked, Retries: 1},
				{ID: "T2", Title: "Also Stuck", FeatureID: "FEAT02", Status: domain.StatusBlocked, Retries: 2},
			}, nil
		},
	}

	cmd := newTaskBlockedCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "T1") {
		t.Errorf("expected T1 in output, got: %q", out)
	}
	if !strings.Contains(out, "Stuck Task") {
		t.Errorf("expected title 'Stuck Task' in output, got: %q", out)
	}
	if !strings.Contains(out, "T2") {
		t.Errorf("expected T2 in output, got: %q", out)
	}
	if !strings.Contains(out, "Also Stuck") {
		t.Errorf("expected title 'Also Stuck' in output, got: %q", out)
	}
}

// ---------------------------------------------------------------------------
// newTaskUpdateCmd
// ---------------------------------------------------------------------------

func TestNewTaskUpdateCmd_Success(t *testing.T) {
	var gotID, gotContent string
	mock := &tasktest.MockService{
		UpdateTaskFunc: func(_ context.Context, taskID, content string) error {
			gotID = taskID
			gotContent = content
			return nil
		},
	}

	cmd := newTaskUpdateCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetIn(strings.NewReader("new task content"))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotID != "TASK01" {
		t.Errorf("taskID = %q, want %q", gotID, "TASK01")
	}
	if gotContent != "new task content" {
		t.Errorf("content = %q, want %q", gotContent, "new task content")
	}
}

func TestNewTaskUpdateCmd_Error(t *testing.T) {
	mock := &tasktest.MockService{
		UpdateTaskFunc: func(_ context.Context, _, _ string) error {
			return errors.New("update failed")
		},
	}

	cmd := newTaskUpdateCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetIn(strings.NewReader("content"))
	cmd.SetArgs([]string{"TASK01"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "update failed") {
		t.Errorf("error = %q, want to contain %q", err.Error(), "update failed")
	}
}
