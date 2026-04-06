package domain

import "testing"

func TestFeature_AddParent(t *testing.T) {
	f := Feature{ID: "f1", Title: "test", ParentIDs: nil}

	f.AddParent("p1")

	if len(f.ParentIDs) != 1 {
		t.Fatalf("expected len(ParentIDs) == 1 after AddParent, got %d", len(f.ParentIDs))
	}
	if f.ParentIDs[0] != "p1" {
		t.Errorf("expected ParentIDs[0] == \"p1\", got %q", f.ParentIDs[0])
	}

	f.AddParent("p2")

	if len(f.ParentIDs) != 2 {
		t.Errorf("expected len(ParentIDs) == 2 after second AddParent, got %d", len(f.ParentIDs))
	}
}

func TestFeature_AddParent_idempotent(t *testing.T) {
	f := Feature{ID: "f1", Title: "test", ParentIDs: []string{"p1"}}

	f.AddParent("p1")

	if len(f.ParentIDs) != 1 {
		t.Errorf("expected len(ParentIDs) == 1 (no duplicate), got %d", len(f.ParentIDs))
	}
}

func TestFeature_RemoveParent(t *testing.T) {
	f := Feature{ID: "f1", Title: "test", ParentIDs: []string{"p1", "p2"}}

	f.RemoveParent("p1")

	if len(f.ParentIDs) != 1 {
		t.Fatalf("expected len(ParentIDs) == 1 after RemoveParent, got %d", len(f.ParentIDs))
	}
	if f.ParentIDs[0] != "p2" {
		t.Errorf("expected ParentIDs[0] == \"p2\", got %q", f.ParentIDs[0])
	}
}

func TestFeature_RemoveParent_not_present(t *testing.T) {
	f := Feature{ID: "f1", Title: "test", ParentIDs: []string{"p1"}}

	f.RemoveParent("p99")

	if len(f.ParentIDs) != 1 {
		t.Errorf("expected len(ParentIDs) == 1 (no-op), got %d", len(f.ParentIDs))
	}
}

func TestFeature_HasParent(t *testing.T) {
	f := Feature{ID: "f1", Title: "test", ParentIDs: []string{"p1", "p2"}}

	if !f.HasParent("p1") {
		t.Errorf("expected HasParent(\"p1\") == true, got false")
	}
	if f.HasParent("p99") {
		t.Errorf("expected HasParent(\"p99\") == false, got true")
	}
}

func TestFeature_HasParent_nil_parents(t *testing.T) {
	f := Feature{ID: "f1", Title: "test", ParentIDs: nil}

	if f.HasParent("p1") {
		t.Errorf("expected HasParent(\"p1\") == false on nil ParentIDs, got true")
	}
}

func TestNewFeature_success(t *testing.T) {
	f, err := NewFeature("My Feature", "desc", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f.ID == "" {
		t.Error("expected non-empty ID")
	}
	if f.Title != "My Feature" {
		t.Errorf("expected Title %q, got %q", "My Feature", f.Title)
	}
	if f.Description != "desc" {
		t.Errorf("expected Description %q, got %q", "desc", f.Description)
	}
}

func TestNewFeature_empty_title(t *testing.T) {
	_, err := NewFeature("", "desc", nil)
	if err != ErrEmptyTitle {
		t.Errorf("expected ErrEmptyTitle, got %v", err)
	}
}

func TestNewTask_success(t *testing.T) {
	task, err := NewTask("feat1", "My Task")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.ID == "" {
		t.Error("expected non-empty ID")
	}
	if task.FeatureID != "feat1" {
		t.Errorf("expected FeatureID %q, got %q", "feat1", task.FeatureID)
	}
	if task.Status != StatusPending {
		t.Errorf("expected Status %q, got %q", StatusPending, task.Status)
	}
}

func TestNewTask_empty_title(t *testing.T) {
	_, err := NewTask("feat1", "")
	if err != ErrEmptyTitle {
		t.Errorf("expected ErrEmptyTitle, got %v", err)
	}
}

func TestTask_Validate_invalid_status(t *testing.T) {
	task := Task{ID: "t1", FeatureID: "f1", Title: "T", Status: "invalid"}
	err := task.Validate()
	if err != ErrInvalidStatus {
		t.Errorf("expected ErrInvalidStatus, got %v", err)
	}
}

func TestTask_Validate_block_reason_on_non_blocked(t *testing.T) {
	task := Task{ID: "t1", FeatureID: "f1", Title: "T", Status: StatusPending, BlockReason: "reason"}
	err := task.Validate()
	if err != ErrBlockReasonSet {
		t.Errorf("expected ErrBlockReasonSet, got %v", err)
	}
}
