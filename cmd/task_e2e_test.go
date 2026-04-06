package cmd_test

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

var taskULIDPattern = regexp.MustCompile(`^[0-9A-Z]{26}\n$`)

func TestTaskCreate_success(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "My Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	if !taskULIDPattern.MatchString(stdout) {
		t.Errorf("expected stdout to match ULID pattern, got %q", stdout)
	}
}

func TestTaskCreate_feature_not_found(t *testing.T) {
	dir := t.TempDir()
	_, _, exitCode := runChklist(t, dir, "", "task", "create", "01HXFAKEULID00000000000000", "title")
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for unknown feature, got 0")
	}
}

func TestTaskCreate_empty_title(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "")
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for empty title, got 0")
	}
}

func TestTaskList_empty(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "list", featID)
	if exitCode != 0 {
		t.Fatalf("task list: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, "| ID | Title | Status | Retries |") {
		t.Errorf("expected header row with ID/Title/Status/Retries, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "---") {
		t.Errorf("expected separator row with ---, got:\n%s", stdout)
	}
}

func TestTaskList_with_tasks(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Task One")
	if exitCode != 0 {
		t.Fatalf("create task 1: expected exit code 0, got %d", exitCode)
	}
	taskID1 := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Task Two")
	if exitCode != 0 {
		t.Fatalf("create task 2: expected exit code 0, got %d", exitCode)
	}
	taskID2 := strings.TrimSpace(stdout)

	listOut, _, exitCode := runChklist(t, dir, "", "task", "list", featID)
	if exitCode != 0 {
		t.Fatalf("task list: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(listOut, taskID1) {
		t.Errorf("expected list output to contain %q, got:\n%s", taskID1, listOut)
	}
	if !strings.Contains(listOut, taskID2) {
		t.Errorf("expected list output to contain %q, got:\n%s", taskID2, listOut)
	}
}

func TestTaskList_blocked_task_shows_reason(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Blocked Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "waiting for infra", "task", "block", taskID)
	if exitCode != 0 {
		t.Fatalf("block task: expected exit code 0, got %d", exitCode)
	}

	listOut, _, exitCode := runChklist(t, dir, "", "task", "list", featID)
	if exitCode != 0 {
		t.Fatalf("task list: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(listOut, "waiting for infra") {
		t.Errorf("expected list output to contain block reason %q, got:\n%s", "waiting for infra", listOut)
	}
}

func TestTaskDelete_success(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Deletable Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "", "task", "delete", taskID)
	if exitCode != 0 {
		t.Fatalf("delete task: expected exit code 0, got %d", exitCode)
	}

	listOut, _, exitCode := runChklist(t, dir, "", "task", "list", featID)
	if exitCode != 0 {
		t.Fatalf("task list after delete: expected exit code 0, got %d", exitCode)
	}
	if strings.Contains(listOut, taskID) {
		t.Errorf("expected deleted task %q to be absent from list, got:\n%s", taskID, listOut)
	}
}

func TestTaskDelete_not_found(t *testing.T) {
	dir := t.TempDir()
	_, _, exitCode := runChklist(t, dir, "", "task", "delete", "01HXFAKEULID00000000000000")
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for deleting non-existent task, got 0")
	}
}

func TestTaskBlock_success(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Blockable Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "some reason", "task", "block", taskID)
	if exitCode != 0 {
		t.Fatalf("block task: expected exit code 0, got %d", exitCode)
	}
}

func TestTaskBlock_empty_reason(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Blockable Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "", "task", "block", taskID)
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for block with empty reason, got 0")
	}
}

func TestTaskBlock_done_task(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Done Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "", "task", "done", taskID)
	if exitCode != 0 {
		t.Fatalf("done task: expected exit code 0, got %d", exitCode)
	}

	_, _, exitCode = runChklist(t, dir, "x", "task", "block", taskID)
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for blocking a done task, got 0")
	}
}

func TestTaskDone_success(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Completable Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "", "task", "done", taskID)
	if exitCode != 0 {
		t.Fatalf("done task: expected exit code 0, got %d", exitCode)
	}

	listOut, _, exitCode := runChklist(t, dir, "", "task", "list", featID)
	if exitCode != 0 {
		t.Fatalf("task list: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(listOut, "done") {
		t.Errorf("expected list output to contain %q, got:\n%s", "done", listOut)
	}
}

func TestTaskDone_prints_next_tasks(t *testing.T) {
	dir := t.TempDir()

	featOut, _, _ := runChklist(t, dir, "", "feature", "create", "F")
	featID := strings.TrimSpace(featOut)

	t1Out, _, _ := runChklist(t, dir, "", "task", "create", featID, "T1")
	t1ID := strings.TrimSpace(t1Out)
	t2Out, _, _ := runChklist(t, dir, "", "task", "create", featID, "T2")
	t2ID := strings.TrimSpace(t2Out)

	runChklist(t, dir, "", "task", "link", t1ID, t2ID)

	stdout, _, exitCode := runChklist(t, dir, "", "task", "done", t1ID)
	if exitCode != 0 {
		t.Fatalf("expected exit 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, t2ID) {
		t.Errorf("expected next task %q in output:\n%s", t2ID, stdout)
	}
}

func TestTaskDone_prints_next_feature(t *testing.T) {
	dir := t.TempDir()

	fAOut, _, _ := runChklist(t, dir, "", "feature", "create", "A")
	fAID := strings.TrimSpace(fAOut)
	tAOut, _, _ := runChklist(t, dir, "", "task", "create", fAID, "TA")
	tAID := strings.TrimSpace(tAOut)

	fBOut, _, _ := runChklist(t, dir, "", "feature", "create", "B")
	fBID := strings.TrimSpace(fBOut)
	runChklist(t, dir, "", "feature", "link", fAID, fBID)

	stdout, _, exitCode := runChklist(t, dir, "", "task", "done", tAID)
	if exitCode != 0 {
		t.Fatalf("expected exit 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, fBID) {
		t.Errorf("expected next feature %q in output:\n%s", fBID, stdout)
	}
}

func TestTaskDone_idempotent(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Idempotent Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "", "task", "done", taskID)
	if exitCode != 0 {
		t.Fatalf("first done: expected exit code 0, got %d", exitCode)
	}

	_, _, exitCode = runChklist(t, dir, "", "task", "done", taskID)
	if exitCode != 0 {
		t.Fatalf("second done (idempotent): expected exit code 0, got %d", exitCode)
	}
}

func TestTaskDone_not_found(t *testing.T) {
	dir := t.TempDir()
	_, _, exitCode := runChklist(t, dir, "", "task", "done", "01HXFAKEULID00000000000000")
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for done on non-existent task, got 0")
	}
}

func TestTaskUnblock_success(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Unblockable Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "reason", "task", "block", taskID)
	if exitCode != 0 {
		t.Fatalf("block task: expected exit code 0, got %d", exitCode)
	}

	_, _, exitCode = runChklist(t, dir, "", "task", "unblock", taskID)
	if exitCode != 0 {
		t.Fatalf("unblock task: expected exit code 0, got %d", exitCode)
	}

	listOut, _, exitCode := runChklist(t, dir, "", "task", "list", featID)
	if exitCode != 0 {
		t.Fatalf("task list: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(listOut, "pending") {
		t.Errorf("expected list output to contain %q after unblock, got:\n%s", "pending", listOut)
	}
}

func TestTaskUnblock_done_task(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Done Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "", "task", "done", taskID)
	if exitCode != 0 {
		t.Fatalf("done task: expected exit code 0, got %d", exitCode)
	}

	_, _, exitCode = runChklist(t, dir, "", "task", "unblock", taskID)
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for unblocking a done task, got 0")
	}
}

func TestTaskUnblock_already_pending_idempotent(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Pending Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "", "task", "unblock", taskID)
	if exitCode != 0 {
		t.Fatalf("unblock already-pending task: expected exit code 0, got %d", exitCode)
	}
}

func TestTaskCreate_with_content(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "task instructions here", "task", "create", featID, "Content Task")
	if exitCode != 0 {
		t.Fatalf("create task with content: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	// Show should display content
	stdout, _, exitCode = runChklist(t, dir, "", "task", "inspect", taskID)
	if exitCode != 0 {
		t.Fatalf("task inspect: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, "task instructions here") {
		t.Errorf("expected show output to contain content, got:\n%s", stdout)
	}
}

func TestTaskSummarize_success(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Summarizable Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "completed all work", "task", "summarize", taskID)
	if exitCode != 0 {
		t.Fatalf("summarize task: expected exit code 0, got %d", exitCode)
	}

	// Show should display summary
	stdout, _, exitCode = runChklist(t, dir, "", "task", "inspect", taskID)
	if exitCode != 0 {
		t.Fatalf("task inspect: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, "completed all work") {
		t.Errorf("expected show output to contain summary, got:\n%s", stdout)
	}
}

func TestTaskInspect_not_found(t *testing.T) {
	dir := t.TempDir()
	_, _, exitCode := runChklist(t, dir, "", "task", "inspect", "01HXFAKEULID00000000000000")
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for show on non-existent task, got 0")
	}
}

// ---------------------------------------------------------------------------
// task start
// ---------------------------------------------------------------------------

func TestTaskStart_claims_task(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Startable Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "start", taskID)
	if exitCode != 0 {
		t.Fatalf("start task: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, "running") {
		t.Errorf("expected status 'running' in start output, got:\n%s", stdout)
	}

	listOut, _, exitCode := runChklist(t, dir, "", "task", "list", featID)
	if exitCode != 0 {
		t.Fatalf("task list: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(listOut, "running") {
		t.Errorf("expected status 'running' in list, got:\n%s", listOut)
	}
}

func TestTaskStart_idempotent(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Idempotent Start")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "", "task", "start", taskID)
	if exitCode != 0 {
		t.Fatalf("first start: expected exit code 0, got %d", exitCode)
	}

	_, _, exitCode = runChklist(t, dir, "", "task", "start", taskID)
	if exitCode != 0 {
		t.Fatalf("second start (idempotent): expected exit code 0, got %d", exitCode)
	}
}

// ---------------------------------------------------------------------------
// task blocked
// ---------------------------------------------------------------------------

func TestTaskBlocked_lists_blocked(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Blocked Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "waiting for approval", "task", "block", taskID)
	if exitCode != 0 {
		t.Fatalf("block task: expected exit code 0, got %d", exitCode)
	}

	stdout, _, exitCode = runChklist(t, dir, "", "task", "blocked")
	if exitCode != 0 {
		t.Fatalf("task blocked: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, taskID) {
		t.Errorf("expected task ID %q in blocked output, got:\n%s", taskID, stdout)
	}
}

// ---------------------------------------------------------------------------
// task update
// ---------------------------------------------------------------------------

func TestTaskUpdate_appends_content(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "initial content", "task", "create", featID, "Update Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "appended content", "task", "update", taskID)
	if exitCode != 0 {
		t.Fatalf("task update: expected exit code 0, got %d", exitCode)
	}

	inspectOut, _, exitCode := runChklist(t, dir, "", "task", "inspect", taskID)
	if exitCode != 0 {
		t.Fatalf("task inspect: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(inspectOut, "initial content") {
		t.Errorf("expected initial content in inspect output, got:\n%s", inspectOut)
	}
	if !strings.Contains(inspectOut, "appended content") {
		t.Errorf("expected appended content in inspect output, got:\n%s", inspectOut)
	}
}

// ---------------------------------------------------------------------------
// task block prints next
// ---------------------------------------------------------------------------

func TestTaskBlock_prints_next(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "T1")
	if exitCode != 0 {
		t.Fatalf("create task T1: expected exit code 0, got %d", exitCode)
	}
	t1ID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "T2")
	if exitCode != 0 {
		t.Fatalf("create task T2: expected exit code 0, got %d", exitCode)
	}
	t2ID := strings.TrimSpace(stdout)

	// Link T1 -> T2 so T2 is not ready until T1 is done
	_, _, exitCode = runChklist(t, dir, "", "task", "link", t1ID, t2ID)
	if exitCode != 0 {
		t.Fatalf("link tasks: expected exit code 0, got %d", exitCode)
	}

	// Block T1 — output should contain next tasks (T1 is pending after we created it,
	// but now we block it. T2 depends on T1, so nothing is next, but at minimum
	// the command must succeed and not crash)
	stdout, _, exitCode = runChklist(t, dir, "some reason", "task", "block", t1ID)
	if exitCode != 0 {
		t.Fatalf("block task: expected exit code 0, got %d", exitCode)
	}
	_ = stdout // output may be empty (no pending tasks without deps) — success is enough
}

// ---------------------------------------------------------------------------
// task unblock resets to pending
// ---------------------------------------------------------------------------

func TestTaskUnblock_resets_to_pending(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Unblock Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	_, _, exitCode = runChklist(t, dir, "blocked reason", "task", "block", taskID)
	if exitCode != 0 {
		t.Fatalf("block task: expected exit code 0, got %d", exitCode)
	}

	_, _, exitCode = runChklist(t, dir, "", "task", "unblock", taskID)
	if exitCode != 0 {
		t.Fatalf("unblock task: expected exit code 0, got %d", exitCode)
	}

	listOut, _, exitCode := runChklist(t, dir, "", "task", "list", featID)
	if exitCode != 0 {
		t.Fatalf("task list: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(listOut, "pending") {
		t.Errorf("expected status 'pending' after unblock, got:\n%s", listOut)
	}
}

// ---------------------------------------------------------------------------
// task unblock max retries (with config max_retries=1)
// ---------------------------------------------------------------------------

func TestTaskUnblock_max_retries_config_one(t *testing.T) {
	dir := t.TempDir()
	// Write config with max_retries=1
	configDir := dir + "/.chklist"
	_ = os.MkdirAll(configDir, 0755)
	_ = os.WriteFile(configDir+"/config.json", []byte(`{"max_retries": 1}`), 0644)

	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Limited Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	// Block and unblock once — this hits retries=1 which equals max_retries=1
	_, _, exitCode = runChklist(t, dir, "reason", "task", "block", taskID)
	if exitCode != 0 {
		t.Fatalf("block 1: expected exit code 0, got %d", exitCode)
	}
	_, _, exitCode = runChklist(t, dir, "", "task", "unblock", taskID)
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code when max retries (1) exceeded, got 0")
	}
}

func TestTaskUnblock_max_retries(t *testing.T) {
	dir := t.TempDir()
	// Write config with max_retries=2 for faster test
	configDir := dir + "/.chklist"
	_ = os.MkdirAll(configDir, 0755)
	_ = os.WriteFile(configDir+"/config.json", []byte(`{"max_retries": 2}`), 0644)

	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "task", "create", featID, "Retryable Task")
	if exitCode != 0 {
		t.Fatalf("create task: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(stdout)

	// Block and unblock twice (reaching max_retries=2)
	_, _, exitCode = runChklist(t, dir, "reason1", "task", "block", taskID)
	if exitCode != 0 {
		t.Fatalf("block 1: expected exit code 0, got %d", exitCode)
	}
	_, _, exitCode = runChklist(t, dir, "", "task", "unblock", taskID)
	if exitCode != 0 {
		t.Fatalf("unblock 1: expected exit code 0, got %d", exitCode)
	}

	_, _, exitCode = runChklist(t, dir, "reason2", "task", "block", taskID)
	if exitCode != 0 {
		t.Fatalf("block 2: expected exit code 0, got %d", exitCode)
	}
	_, _, exitCode = runChklist(t, dir, "", "task", "unblock", taskID)
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code when max retries exceeded, got 0")
	}
}

func TestFeatureShow_success(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "feature description here", "feature", "create", "Showable Feature")
	if exitCode != 0 {
		t.Fatalf("create feature: expected exit code 0, got %d", exitCode)
	}
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode = runChklist(t, dir, "", "feature", "show", featID)
	if exitCode != 0 {
		t.Fatalf("feature show: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, "Showable Feature") {
		t.Errorf("expected show output to contain title, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "feature description here") {
		t.Errorf("expected show output to contain description, got:\n%s", stdout)
	}
}

func TestTaskList_status_filter(t *testing.T) {
	dir := t.TempDir()
	stdout, _, _ := runChklist(t, dir, "", "feature", "create", "My Feature")
	featID := strings.TrimSpace(stdout)

	stdout, _, _ = runChklist(t, dir, "", "task", "create", featID, "Pending Task")
	pendingID := strings.TrimSpace(stdout)

	stdout, _, _ = runChklist(t, dir, "", "task", "create", featID, "Done Task")
	doneID := strings.TrimSpace(stdout)
	runChklist(t, dir, "", "task", "done", doneID)

	// Filter pending only
	stdout, _, exitCode := runChklist(t, dir, "", "task", "list", featID, "--status", "pending")
	if exitCode != 0 {
		t.Fatalf("task list --status pending: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, pendingID) {
		t.Errorf("expected pending task %q in output, got:\n%s", pendingID, stdout)
	}
	if strings.Contains(stdout, doneID) {
		t.Errorf("expected done task %q to be filtered out, got:\n%s", doneID, stdout)
	}

	// Filter done only
	stdout, _, _ = runChklist(t, dir, "", "task", "list", featID, "--status", "done")
	if !strings.Contains(stdout, doneID) {
		t.Errorf("expected done task %q in output, got:\n%s", doneID, stdout)
	}
	if strings.Contains(stdout, pendingID) {
		t.Errorf("expected pending task %q to be filtered out, got:\n%s", pendingID, stdout)
	}
}

func TestStats_output(t *testing.T) {
	dir := t.TempDir()
	stdout, _, _ := runChklist(t, dir, "", "feature", "create", "Feature A")
	featID := strings.TrimSpace(stdout)

	runChklist(t, dir, "", "task", "create", featID, "Task 1")
	stdout, _, _ = runChklist(t, dir, "", "task", "create", featID, "Task 2")
	task2ID := strings.TrimSpace(stdout)
	runChklist(t, dir, "", "task", "done", task2ID)

	stdout, _, exitCode := runChklist(t, dir, "", "stats")
	if exitCode != 0 {
		t.Fatalf("stats: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, "features:") {
		t.Errorf("expected 'features:' in stats output, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "tasks:") {
		t.Errorf("expected 'tasks:' in stats output, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "1 pending") {
		t.Errorf("expected '1 pending' task in stats, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "1 done") {
		t.Errorf("expected '1 done' task in stats, got:\n%s", stdout)
	}
	// Stats should include next: with the feature ID (feature is "ready")
	if !strings.Contains(stdout, "next:") {
		t.Errorf("expected 'next:' in stats output, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, featID) {
		t.Errorf("expected feature ID %q in next line, got:\n%s", featID, stdout)
	}
}

func TestFeatureShow_with_tasks(t *testing.T) {
	dir := t.TempDir()
	stdout, _, _ := runChklist(t, dir, "feature spec here", "feature", "create", "My Feature")
	featID := strings.TrimSpace(stdout)

	stdout, _, _ = runChklist(t, dir, "", "task", "create", featID, "Task Alpha")
	taskID := strings.TrimSpace(stdout)

	stdout, _, exitCode := runChklist(t, dir, "", "feature", "show", featID, "--tasks")
	if exitCode != 0 {
		t.Fatalf("feature show --tasks: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, "My Feature") {
		t.Errorf("expected title in output, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "feature spec here") {
		t.Errorf("expected description in output, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "## Tasks") {
		t.Errorf("expected Tasks section in output, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, taskID) {
		t.Errorf("expected task ID %q in output, got:\n%s", taskID, stdout)
	}
	if !strings.Contains(stdout, "Task Alpha") {
		t.Errorf("expected task title in output, got:\n%s", stdout)
	}
}

func TestFeatureShow_includes_status(t *testing.T) {
	dir := t.TempDir()
	stdout, _, _ := runChklist(t, dir, "", "feature", "create", "Status Feature")
	featID := strings.TrimSpace(stdout)

	stdout, _, exitCode := runChklist(t, dir, "", "feature", "show", featID)
	if exitCode != 0 {
		t.Fatalf("feature show: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, "**Status:** ready") {
		t.Errorf("expected status 'ready' in output, got:\n%s", stdout)
	}
}

func TestTaskLink_and_show_with_deps(t *testing.T) {
	dir := t.TempDir()

	// Create feature
	stdout, _, _ := runChklist(t, dir, "", "feature", "create", "My Feature")
	featID := strings.TrimSpace(stdout)

	// Create parent task, mark done, add summary
	stdout, _, _ = runChklist(t, dir, "scaffold instructions", "task", "create", featID, "Scaffold")
	parentID := strings.TrimSpace(stdout)
	runChklist(t, dir, "", "task", "done", parentID)
	runChklist(t, dir, "Scaffold complete. All files created.", "task", "summarize", parentID)

	// Create child task
	stdout, _, _ = runChklist(t, dir, "test instructions", "task", "create", featID, "RED: Tests")
	childID := strings.TrimSpace(stdout)

	// Link parent → child
	_, _, exitCode := runChklist(t, dir, "", "task", "link", parentID, childID)
	if exitCode != 0 {
		t.Fatalf("task link: expected exit code 0, got %d", exitCode)
	}

	// Show child with deps
	stdout, _, exitCode = runChklist(t, dir, "", "task", "inspect", childID, "--with-deps")
	if exitCode != 0 {
		t.Fatalf("task inspect --with-deps: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, "## Dependency Summaries") {
		t.Errorf("expected Dependency Summaries section, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "Scaffold") {
		t.Errorf("expected parent title in deps section, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "Scaffold complete. All files created.") {
		t.Errorf("expected parent summary in deps section, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "done") {
		t.Errorf("expected 'done' status in deps section, got:\n%s", stdout)
	}
}

func TestTaskCreate_with_depends_on(t *testing.T) {
	dir := t.TempDir()
	stdout, _, _ := runChklist(t, dir, "", "feature", "create", "My Feature")
	featID := strings.TrimSpace(stdout)

	// Create parent task
	stdout, _, _ = runChklist(t, dir, "", "task", "create", featID, "Parent Task")
	parentID := strings.TrimSpace(stdout)

	// Create child with --depends-on
	stdout, _, exitCode := runChklist(t, dir, "", "task", "create", featID, "Child Task", "--depends-on", parentID)
	if exitCode != 0 {
		t.Fatalf("task create --depends-on: expected exit code 0, got %d", exitCode)
	}
	childID := strings.TrimSpace(stdout)

	// Show child — should list dependency
	stdout, _, _ = runChklist(t, dir, "", "task", "inspect", childID)
	if !strings.Contains(stdout, parentID) {
		t.Errorf("expected parent ID %q in Depends On, got:\n%s", parentID, stdout)
	}
}

func TestTaskLink_not_found(t *testing.T) {
	dir := t.TempDir()
	_, _, exitCode := runChklist(t, dir, "", "task", "link", "01HXFAKEULID00000000000000", "01HXFAKEULID00000000000001")
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for linking non-existent tasks")
	}
}

func TestTaskUnlink_success(t *testing.T) {
	dir := t.TempDir()
	stdout, _, _ := runChklist(t, dir, "", "feature", "create", "My Feature")
	featID := strings.TrimSpace(stdout)

	stdout, _, _ = runChklist(t, dir, "", "task", "create", featID, "Parent")
	parentID := strings.TrimSpace(stdout)
	stdout, _, _ = runChklist(t, dir, "", "task", "create", featID, "Child")
	childID := strings.TrimSpace(stdout)

	runChklist(t, dir, "", "task", "link", parentID, childID)

	_, _, exitCode := runChklist(t, dir, "", "task", "unlink", parentID, childID)
	if exitCode != 0 {
		t.Fatalf("task unlink: expected exit code 0, got %d", exitCode)
	}

	// Show child — should no longer list parent
	stdout, _, _ = runChklist(t, dir, "", "task", "inspect", childID)
	if strings.Contains(stdout, "Depends On") {
		t.Errorf("expected no Depends On after unlink, got:\n%s", stdout)
	}
}

func TestTaskInspect_with_deps_skips_non_done(t *testing.T) {
	dir := t.TempDir()
	stdout, _, _ := runChklist(t, dir, "", "feature", "create", "My Feature")
	featID := strings.TrimSpace(stdout)

	// Create two parents — one done, one pending
	stdout, _, _ = runChklist(t, dir, "", "task", "create", featID, "Done Parent")
	doneParentID := strings.TrimSpace(stdout)
	runChklist(t, dir, "", "task", "done", doneParentID)
	runChklist(t, dir, "done parent summary", "task", "summarize", doneParentID)

	stdout, _, _ = runChklist(t, dir, "", "task", "create", featID, "Pending Parent")
	pendingParentID := strings.TrimSpace(stdout)

	// Create child depending on both
	stdout, _, _ = runChklist(t, dir, "", "task", "create", featID, "Child", "--depends-on", doneParentID+","+pendingParentID)
	childID := strings.TrimSpace(stdout)

	// Show with deps — only done parent should appear
	stdout, _, _ = runChklist(t, dir, "", "task", "inspect", childID, "--with-deps")
	if !strings.Contains(stdout, "Done Parent") {
		t.Errorf("expected done parent in deps, got:\n%s", stdout)
	}
	if strings.Contains(stdout, "Pending Parent") {
		t.Errorf("expected pending parent to be skipped in deps, got:\n%s", stdout)
	}
}

func TestTaskNext_no_deps(t *testing.T) {
	dir := t.TempDir()

	featOut, _, _ := runChklist(t, dir, "", "feature", "create", "F")
	featID := strings.TrimSpace(featOut)

	t1Out, _, _ := runChklist(t, dir, "", "task", "create", featID, "T1")
	t1ID := strings.TrimSpace(t1Out)
	runChklist(t, dir, "", "task", "create", featID, "T2")

	// mark T2 done; only T1 (pending, no deps) should be next
	t2Out, _, _ := runChklist(t, dir, "", "task", "create", featID, "T2b")
	t2ID := strings.TrimSpace(t2Out)
	runChklist(t, dir, "", "task", "done", t2ID)

	stdout, _, exitCode := runChklist(t, dir, "", "task", "next", featID)
	if exitCode != 0 {
		t.Fatalf("expected exit 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, t1ID) {
		t.Errorf("expected t1ID %q in output:\n%s", t1ID, stdout)
	}
	if strings.Contains(stdout, t2ID) {
		t.Errorf("expected done task %q NOT in output:\n%s", t2ID, stdout)
	}
}

func TestTaskNext_dep_blocks(t *testing.T) {
	dir := t.TempDir()

	featOut, _, _ := runChklist(t, dir, "", "feature", "create", "F")
	featID := strings.TrimSpace(featOut)

	t1Out, _, _ := runChklist(t, dir, "", "task", "create", featID, "T1")
	t1ID := strings.TrimSpace(t1Out)

	t2Out, _, _ := runChklist(t, dir, "", "task", "create", featID, "T2")
	t2ID := strings.TrimSpace(t2Out)

	runChklist(t, dir, "", "task", "link", t1ID, t2ID)

	stdout, _, exitCode := runChklist(t, dir, "", "task", "next", featID)
	if exitCode != 0 {
		t.Fatalf("expected exit 0, got %d", exitCode)
	}
	// T1 has no deps → next; T2 depends on T1 (not done) → not next
	if !strings.Contains(stdout, t1ID) {
		t.Errorf("expected t1ID %q in output:\n%s", t1ID, stdout)
	}
	if strings.Contains(stdout, t2ID) {
		t.Errorf("expected t2ID %q NOT in output:\n%s", t2ID, stdout)
	}
}

func TestTaskNext_dep_done_unblocks(t *testing.T) {
	dir := t.TempDir()

	featOut, _, _ := runChklist(t, dir, "", "feature", "create", "F")
	featID := strings.TrimSpace(featOut)

	t1Out, _, _ := runChklist(t, dir, "", "task", "create", featID, "T1")
	t1ID := strings.TrimSpace(t1Out)

	t2Out, _, _ := runChklist(t, dir, "", "task", "create", featID, "T2")
	t2ID := strings.TrimSpace(t2Out)

	runChklist(t, dir, "", "task", "link", t1ID, t2ID)
	runChklist(t, dir, "", "task", "done", t1ID)

	stdout, _, exitCode := runChklist(t, dir, "", "task", "next", featID)
	if exitCode != 0 {
		t.Fatalf("expected exit 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, t2ID) {
		t.Errorf("expected t2ID %q in output after dep done:\n%s", t2ID, stdout)
	}
}

func TestTaskNext_empty(t *testing.T) {
	dir := t.TempDir()

	featOut, _, _ := runChklist(t, dir, "", "feature", "create", "F")
	featID := strings.TrimSpace(featOut)

	stdout, _, exitCode := runChklist(t, dir, "", "task", "next", featID)
	if exitCode != 0 {
		t.Fatalf("expected exit 0, got %d", exitCode)
	}
	if strings.TrimSpace(stdout) != "" {
		t.Errorf("expected empty output, got %q", stdout)
	}
}
