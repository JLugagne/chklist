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
// newFeatureCmd
// ---------------------------------------------------------------------------

func TestFeatureCmd_hasSubcommands(t *testing.T) {
	fmock := &featuretest.MockService{}
	tmock := &tasktest.MockService{}
	cmd := newFeatureCmd(fmock, tmock)

	if len(cmd.Commands()) == 0 {
		t.Fatal("expected feature command to have subcommands")
	}
}

// ---------------------------------------------------------------------------
// newFeatureCreateCmd
// ---------------------------------------------------------------------------

func TestFeatureCreateCmd_success_no_stdin(t *testing.T) {
	var gotTitle, gotDesc string
	mock := &featuretest.MockService{
		CreateFeatureFunc: func(ctx context.Context, title, description string, parentIDs []string) (domain.Feature, error) {
			gotTitle = title
			gotDesc = description
			return domain.Feature{ID: "FEAT01", Title: title, Description: description}, nil
		},
	}
	cmd := newFeatureCreateCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetIn(strings.NewReader(""))
	cmd.SetArgs([]string{"My Feature"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotTitle != "My Feature" {
		t.Errorf("expected title %q, got %q", "My Feature", gotTitle)
	}
	if gotDesc != "" {
		t.Errorf("expected empty description, got %q", gotDesc)
	}
	if !strings.Contains(buf.String(), "FEAT01") {
		t.Errorf("expected output to contain ID FEAT01, got %q", buf.String())
	}
}

// NOTE: Testing stdin description piping is not feasible in unit tests because
// feature_create.go checks os.Stdin.Stat() for ModeCharDevice, which ignores
// cmd.SetIn(). This path is covered by the e2e tests in cmd/feature_e2e_test.go.

func TestFeatureCreateCmd_service_error(t *testing.T) {
	mock := &featuretest.MockService{
		CreateFeatureFunc: func(ctx context.Context, title, description string, parentIDs []string) (domain.Feature, error) {
			return domain.Feature{}, errors.New("db failure")
		},
	}
	cmd := newFeatureCreateCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetIn(strings.NewReader(""))
	cmd.SetArgs([]string{"Fail Feature"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "db failure") {
		t.Errorf("expected error to contain 'db failure', got %q", err.Error())
	}
}

// ---------------------------------------------------------------------------
// newFeatureListCmd
// ---------------------------------------------------------------------------

func TestFeatureListCmd_empty_list(t *testing.T) {
	mock := &featuretest.MockService{
		ListFeaturesFunc: func(ctx context.Context) ([]domain.Feature, error) {
			return nil, nil
		},
	}
	cmd := newFeatureListCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "| ID | Title | Parent |") {
		t.Errorf("expected header row, got %q", out)
	}
	// Should only have header + separator, no data rows
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		t.Errorf("expected 2 lines (header + separator), got %d: %q", len(lines), out)
	}
}

func TestFeatureListCmd_with_features(t *testing.T) {
	mock := &featuretest.MockService{
		ListFeaturesFunc: func(ctx context.Context) ([]domain.Feature, error) {
			return []domain.Feature{
				{ID: "F1", Title: "Alpha", ParentIDs: nil},
				{ID: "F2", Title: "Beta", ParentIDs: []string{"F1"}},
			}, nil
		},
	}
	cmd := newFeatureListCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "F1") {
		t.Errorf("expected output to contain F1, got %q", out)
	}
	if !strings.Contains(out, "F2") {
		t.Errorf("expected output to contain F2, got %q", out)
	}
	if !strings.Contains(out, "Alpha") {
		t.Errorf("expected output to contain Alpha, got %q", out)
	}
	if !strings.Contains(out, "Beta") {
		t.Errorf("expected output to contain Beta, got %q", out)
	}
}

func TestFeatureListCmd_content_flag(t *testing.T) {
	mock := &featuretest.MockService{
		ListFeaturesFunc: func(ctx context.Context) ([]domain.Feature, error) {
			return []domain.Feature{
				{ID: "F1", Title: "Alpha", Description: "First feature"},
			}, nil
		},
	}
	cmd := newFeatureListCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"--content"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "| ID | Title | Description |") {
		t.Errorf("expected Description header, got %q", out)
	}
	if !strings.Contains(out, "First feature") {
		t.Errorf("expected output to contain description, got %q", out)
	}
}

func TestFeatureListCmd_service_error(t *testing.T) {
	mock := &featuretest.MockService{
		ListFeaturesFunc: func(ctx context.Context) ([]domain.Feature, error) {
			return nil, errors.New("list failed")
		},
	}
	cmd := newFeatureListCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "list failed") {
		t.Errorf("expected 'list failed' in error, got %q", err.Error())
	}
}

// ---------------------------------------------------------------------------
// newFeatureDeleteCmd
// ---------------------------------------------------------------------------

func TestFeatureDeleteCmd_success(t *testing.T) {
	var gotID string
	mock := &featuretest.MockService{
		DeleteFeatureFunc: func(ctx context.Context, id string) error {
			gotID = id
			return nil
		},
	}
	cmd := newFeatureDeleteCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotID != "FEAT01" {
		t.Errorf("expected id FEAT01, got %q", gotID)
	}
}

func TestFeatureDeleteCmd_service_error(t *testing.T) {
	mock := &featuretest.MockService{
		DeleteFeatureFunc: func(ctx context.Context, id string) error {
			return errors.New("not found")
		},
	}
	cmd := newFeatureDeleteCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"MISSING"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ---------------------------------------------------------------------------
// newFeatureLinkCmd
// ---------------------------------------------------------------------------

func TestFeatureLinkCmd_success(t *testing.T) {
	var gotParent, gotChild string
	mock := &featuretest.MockService{
		LinkFeatureFunc: func(ctx context.Context, parentID, childID string) error {
			gotParent = parentID
			gotChild = childID
			return nil
		},
	}
	cmd := newFeatureLinkCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"PARENT1", "CHILD1"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotParent != "PARENT1" {
		t.Errorf("expected parent PARENT1, got %q", gotParent)
	}
	if gotChild != "CHILD1" {
		t.Errorf("expected child CHILD1, got %q", gotChild)
	}
}

func TestFeatureLinkCmd_service_error(t *testing.T) {
	mock := &featuretest.MockService{
		LinkFeatureFunc: func(ctx context.Context, parentID, childID string) error {
			return errors.New("cycle detected")
		},
	}
	cmd := newFeatureLinkCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"A", "B"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ---------------------------------------------------------------------------
// newFeatureUnlinkCmd
// ---------------------------------------------------------------------------

func TestFeatureUnlinkCmd_success(t *testing.T) {
	var gotParent, gotChild string
	mock := &featuretest.MockService{
		UnlinkFeatureFunc: func(ctx context.Context, parentID, childID string) error {
			gotParent = parentID
			gotChild = childID
			return nil
		},
	}
	cmd := newFeatureUnlinkCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"P1", "C1"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotParent != "P1" {
		t.Errorf("expected parent P1, got %q", gotParent)
	}
	if gotChild != "C1" {
		t.Errorf("expected child C1, got %q", gotChild)
	}
}

func TestFeatureUnlinkCmd_service_error(t *testing.T) {
	mock := &featuretest.MockService{
		UnlinkFeatureFunc: func(ctx context.Context, parentID, childID string) error {
			return errors.New("not linked")
		},
	}
	cmd := newFeatureUnlinkCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"X", "Y"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ---------------------------------------------------------------------------
// newFeatureCheckCmd
// ---------------------------------------------------------------------------

func TestFeatureCheckCmd_success(t *testing.T) {
	mock := &featuretest.MockService{
		CheckFeatureFunc: func(ctx context.Context, id string) (string, error) {
			return "pending", nil
		},
	}
	cmd := newFeatureCheckCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "pending") {
		t.Errorf("expected output to contain 'pending', got %q", buf.String())
	}
}

func TestFeatureCheckCmd_service_error(t *testing.T) {
	mock := &featuretest.MockService{
		CheckFeatureFunc: func(ctx context.Context, id string) (string, error) {
			return "", errors.New("check failed")
		},
	}
	cmd := newFeatureCheckCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"BAD"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ---------------------------------------------------------------------------
// newFeatureNextCmd
// ---------------------------------------------------------------------------

func TestFeatureNextCmd_success_with_ids(t *testing.T) {
	mock := &featuretest.MockService{
		NextFeaturesFunc: func(ctx context.Context) ([]string, error) {
			return []string{"F1", "F2", "F3"}, nil
		},
	}
	cmd := newFeatureNextCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	for _, id := range []string{"F1", "F2", "F3"} {
		if !strings.Contains(out, id) {
			t.Errorf("expected output to contain %q, got %q", id, out)
		}
	}
}

func TestFeatureNextCmd_success_empty(t *testing.T) {
	mock := &featuretest.MockService{
		NextFeaturesFunc: func(ctx context.Context) ([]string, error) {
			return nil, nil
		},
	}
	cmd := newFeatureNextCmd(mock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if buf.String() != "" {
		t.Errorf("expected empty output, got %q", buf.String())
	}
}

func TestFeatureNextCmd_service_error(t *testing.T) {
	mock := &featuretest.MockService{
		NextFeaturesFunc: func(ctx context.Context) ([]string, error) {
			return nil, errors.New("next failed")
		},
	}
	cmd := newFeatureNextCmd(mock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ---------------------------------------------------------------------------
// newFeatureShowCmd
// ---------------------------------------------------------------------------

func TestFeatureShowCmd_success_with_description(t *testing.T) {
	fmock := &featuretest.MockService{
		GetFeatureFunc: func(ctx context.Context, id string) (domain.Feature, error) {
			return domain.Feature{
				ID:          "FEAT01",
				Title:       "Show Me",
				Description: "A detailed description",
				ParentIDs:   []string{"P1"},
			}, nil
		},
		CheckFeatureFunc: func(ctx context.Context, id string) (string, error) {
			return "pending", nil
		},
	}
	tmock := &tasktest.MockService{}
	cmd := newFeatureShowCmd(fmock, tmock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "# Show Me") {
		t.Errorf("expected title heading, got %q", out)
	}
	if !strings.Contains(out, "FEAT01") {
		t.Errorf("expected ID in output, got %q", out)
	}
	if !strings.Contains(out, "pending") {
		t.Errorf("expected status, got %q", out)
	}
	if !strings.Contains(out, "P1") {
		t.Errorf("expected parent ID, got %q", out)
	}
	if !strings.Contains(out, "A detailed description") {
		t.Errorf("expected description, got %q", out)
	}
}

func TestFeatureShowCmd_success_without_description(t *testing.T) {
	fmock := &featuretest.MockService{
		GetFeatureFunc: func(ctx context.Context, id string) (domain.Feature, error) {
			return domain.Feature{
				ID:    "FEAT02",
				Title: "No Desc",
			}, nil
		},
		CheckFeatureFunc: func(ctx context.Context, id string) (string, error) {
			return "done", nil
		},
	}
	tmock := &tasktest.MockService{}
	cmd := newFeatureShowCmd(fmock, tmock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT02"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "# No Desc") {
		t.Errorf("expected title heading, got %q", out)
	}
	if strings.Contains(out, "## Description") {
		t.Errorf("expected no description section, got %q", out)
	}
}

func TestFeatureShowCmd_with_tasks_flag(t *testing.T) {
	fmock := &featuretest.MockService{
		GetFeatureFunc: func(ctx context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "FEAT01", Title: "Tasked"}, nil
		},
		CheckFeatureFunc: func(ctx context.Context, id string) (string, error) {
			return "pending", nil
		},
	}
	tmock := &tasktest.MockService{
		ListTasksFunc: func(ctx context.Context, featureID string) ([]domain.Task, error) {
			return []domain.Task{
				{ID: "T1", Title: "Task One", Status: "pending", Retries: 0},
				{ID: "T2", Title: "Task Two", Status: "done", Retries: 1},
			}, nil
		},
	}
	cmd := newFeatureShowCmd(fmock, tmock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01", "--tasks"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "## Tasks") {
		t.Errorf("expected Tasks section, got %q", out)
	}
	if !strings.Contains(out, "T1") {
		t.Errorf("expected task T1 in output, got %q", out)
	}
	if !strings.Contains(out, "T2") {
		t.Errorf("expected task T2 in output, got %q", out)
	}
}

func TestFeatureShowCmd_with_tasks_blocked_reason(t *testing.T) {
	fmock := &featuretest.MockService{
		GetFeatureFunc: func(ctx context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "FEAT01", Title: "Blocked"}, nil
		},
		CheckFeatureFunc: func(ctx context.Context, id string) (string, error) {
			return "blocked", nil
		},
	}
	tmock := &tasktest.MockService{
		ListTasksFunc: func(ctx context.Context, featureID string) ([]domain.Task, error) {
			return []domain.Task{
				{ID: "T1", Title: "Stuck", Status: "blocked", BlockReason: "waiting on API", Retries: 2},
			}, nil
		},
	}
	cmd := newFeatureShowCmd(fmock, tmock)
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01", "--tasks"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "waiting on API") {
		t.Errorf("expected block reason in output, got %q", out)
	}
	if !strings.Contains(out, "blocked (reason: waiting on API)") {
		t.Errorf("expected formatted block reason, got %q", out)
	}
}

func TestFeatureShowCmd_get_feature_error(t *testing.T) {
	fmock := &featuretest.MockService{
		GetFeatureFunc: func(ctx context.Context, id string) (domain.Feature, error) {
			return domain.Feature{}, errors.New("feature not found")
		},
	}
	tmock := &tasktest.MockService{}
	cmd := newFeatureShowCmd(fmock, tmock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"MISSING"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "feature not found") {
		t.Errorf("expected 'feature not found' in error, got %q", err.Error())
	}
}

func TestFeatureShowCmd_check_feature_error(t *testing.T) {
	fmock := &featuretest.MockService{
		GetFeatureFunc: func(ctx context.Context, id string) (domain.Feature, error) {
			return domain.Feature{ID: "FEAT01", Title: "Exists"}, nil
		},
		CheckFeatureFunc: func(ctx context.Context, id string) (string, error) {
			return "", errors.New("check failed")
		},
	}
	tmock := &tasktest.MockService{}
	cmd := newFeatureShowCmd(fmock, tmock)
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"FEAT01"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "check failed") {
		t.Errorf("expected 'check failed' in error, got %q", err.Error())
	}
}
