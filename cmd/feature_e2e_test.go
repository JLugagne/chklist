package cmd_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

var binaryPath string

func TestMain(m *testing.M) {
	tmp, err := os.MkdirTemp("", "chklist-e2e-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)

	binaryPath = filepath.Join(tmp, "chklist")
	// Build from repo root
	_, thisFile, _, _ := runtime.Caller(0)
	repoRoot := filepath.Join(filepath.Dir(thisFile), "..")

	build := exec.Command("go", "build", "-o", binaryPath, "./cmd/chklist")
	build.Dir = repoRoot
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build failed: %s\n%s\n", err, out)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func runChklist(t *testing.T, dir string, stdin string, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	cmd := exec.Command(binaryPath, args...)
	cmd.Dir = dir
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	exitCode = 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("unexpected exec error: %v", err)
		}
	}
	return outBuf.String(), errBuf.String(), exitCode
}

var ulidPattern = regexp.MustCompile(`^[0-9A-Z]{26}\n$`)

func TestFeatureCreate_success(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "create", "My Feature")
	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", exitCode)
	}
	if !ulidPattern.MatchString(stdout) {
		t.Errorf("expected stdout to match ULID pattern, got %q", stdout)
	}
}

func TestFeatureCreate_with_description(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "some description", "feature", "create", "Described Feature")
	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", exitCode)
	}
	if !ulidPattern.MatchString(stdout) {
		t.Errorf("expected stdout to match ULID pattern, got %q", stdout)
	}
}

func TestFeatureCreate_empty_title(t *testing.T) {
	dir := t.TempDir()
	_, _, exitCode := runChklist(t, dir, "", "feature", "create", "")
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for empty title, got 0")
	}
}

func TestFeatureList_empty(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "list")
	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, "| ID | Title | Parent |") {
		t.Errorf("expected header row with ID/Title/Parent, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "---") {
		t.Errorf("expected separator row with ---, got:\n%s", stdout)
	}
}

func TestFeatureList_with_features(t *testing.T) {
	dir := t.TempDir()

	stdout1, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature Alpha")
	if exitCode != 0 {
		t.Fatalf("create feature 1: expected exit code 0, got %d", exitCode)
	}
	ulid1 := strings.TrimSpace(stdout1)

	stdout2, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature Beta")
	if exitCode != 0 {
		t.Fatalf("create feature 2: expected exit code 0, got %d", exitCode)
	}
	ulid2 := strings.TrimSpace(stdout2)

	listOut, _, exitCode := runChklist(t, dir, "", "feature", "list")
	if exitCode != 0 {
		t.Fatalf("list: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(listOut, ulid1) {
		t.Errorf("expected list output to contain %q, got:\n%s", ulid1, listOut)
	}
	if !strings.Contains(listOut, ulid2) {
		t.Errorf("expected list output to contain %q, got:\n%s", ulid2, listOut)
	}
	if !strings.Contains(listOut, "| ID | Title | Parent |") {
		t.Errorf("expected header row, got:\n%s", listOut)
	}
}

func TestFeatureList_content_flag(t *testing.T) {
	dir := t.TempDir()

	_, _, exitCode := runChklist(t, dir, "my desc", "feature", "create", "Content Feature")
	if exitCode != 0 {
		t.Fatalf("create: expected exit code 0, got %d", exitCode)
	}

	stdout, _, exitCode := runChklist(t, dir, "", "feature", "list", "--content")
	if exitCode != 0 {
		t.Fatalf("list --content: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, "| ID | Title | Description |") {
		t.Errorf("expected header with Description column, got:\n%s", stdout)
	}
	if !strings.Contains(stdout, "my desc") {
		t.Errorf("expected stdout to contain %q, got:\n%s", "my desc", stdout)
	}
}

func TestFeatureList_content_flag_empty(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "list", "--content")
	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, "| ID | Title | Description |") {
		t.Errorf("expected header with Description column, got:\n%s", stdout)
	}
}

func TestFeatureDelete_success(t *testing.T) {
	dir := t.TempDir()

	createOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Deletable Feature")
	if exitCode != 0 {
		t.Fatalf("create: expected exit code 0, got %d", exitCode)
	}
	ulid := strings.TrimSpace(createOut)

	_, _, exitCode = runChklist(t, dir, "", "feature", "delete", ulid)
	if exitCode != 0 {
		t.Fatalf("delete: expected exit code 0, got %d", exitCode)
	}

	listOut, _, exitCode := runChklist(t, dir, "", "feature", "list")
	if exitCode != 0 {
		t.Fatalf("list after delete: expected exit code 0, got %d", exitCode)
	}
	if strings.Contains(listOut, ulid) {
		t.Errorf("expected deleted ULID %q to be absent from list, got:\n%s", ulid, listOut)
	}
}

func TestFeatureDelete_not_found(t *testing.T) {
	dir := t.TempDir()
	_, _, exitCode := runChklist(t, dir, "", "feature", "delete", "01HXFAKEULID00000000000000")
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for deleting non-existent feature, got 0")
	}
}

func TestFeatureLink_success(t *testing.T) {
	dir := t.TempDir()

	aOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature A")
	if exitCode != 0 {
		t.Fatalf("create feature A: expected exit code 0, got %d", exitCode)
	}
	aID := strings.TrimSpace(aOut)

	bOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature B")
	if exitCode != 0 {
		t.Fatalf("create feature B: expected exit code 0, got %d", exitCode)
	}
	bID := strings.TrimSpace(bOut)

	_, _, exitCode = runChklist(t, dir, "", "feature", "link", aID, bID)
	if exitCode != 0 {
		t.Fatalf("link A→B: expected exit code 0, got %d", exitCode)
	}

	listOut, _, exitCode := runChklist(t, dir, "", "feature", "list")
	if exitCode != 0 {
		t.Fatalf("list: expected exit code 0, got %d", exitCode)
	}
	// Find the row for B and confirm it contains aID in the Parent column.
	found := false
	for line := range strings.SplitSeq(listOut, "\n") {
		if strings.Contains(line, bID) && strings.Contains(line, aID) {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected list row for B (%s) to contain parent A (%s), got:\n%s", bID, aID, listOut)
	}
}

func TestFeatureLink_not_found(t *testing.T) {
	dir := t.TempDir()
	_, _, exitCode := runChklist(t, dir, "", "feature", "link", "01HXFAKEULID00000000000000", "01HXFAKEULID00000000000001")
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for linking non-existent features, got 0")
	}
}

func TestFeatureLink_cycle(t *testing.T) {
	dir := t.TempDir()

	aOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature A")
	if exitCode != 0 {
		t.Fatalf("create feature A: expected exit code 0, got %d", exitCode)
	}
	aID := strings.TrimSpace(aOut)

	bOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature B")
	if exitCode != 0 {
		t.Fatalf("create feature B: expected exit code 0, got %d", exitCode)
	}
	bID := strings.TrimSpace(bOut)

	_, _, exitCode = runChklist(t, dir, "", "feature", "link", aID, bID)
	if exitCode != 0 {
		t.Fatalf("link A→B: expected exit code 0, got %d", exitCode)
	}

	_, _, exitCode = runChklist(t, dir, "", "feature", "link", bID, aID)
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for cycle B→A, got 0")
	}
}

func TestFeatureLink_self(t *testing.T) {
	dir := t.TempDir()

	aOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature A")
	if exitCode != 0 {
		t.Fatalf("create feature A: expected exit code 0, got %d", exitCode)
	}
	aID := strings.TrimSpace(aOut)

	_, _, exitCode = runChklist(t, dir, "", "feature", "link", aID, aID)
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for self-link, got 0")
	}
}

func TestFeatureUnlink_success(t *testing.T) {
	dir := t.TempDir()

	aOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature A")
	if exitCode != 0 {
		t.Fatalf("create feature A: expected exit code 0, got %d", exitCode)
	}
	aID := strings.TrimSpace(aOut)

	bOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature B")
	if exitCode != 0 {
		t.Fatalf("create feature B: expected exit code 0, got %d", exitCode)
	}
	bID := strings.TrimSpace(bOut)

	_, _, exitCode = runChklist(t, dir, "", "feature", "link", aID, bID)
	if exitCode != 0 {
		t.Fatalf("link A→B: expected exit code 0, got %d", exitCode)
	}

	_, _, exitCode = runChklist(t, dir, "", "feature", "unlink", aID, bID)
	if exitCode != 0 {
		t.Fatalf("unlink A→B: expected exit code 0, got %d", exitCode)
	}

	listOut, _, exitCode := runChklist(t, dir, "", "feature", "list")
	if exitCode != 0 {
		t.Fatalf("list: expected exit code 0, got %d", exitCode)
	}
	for line := range strings.SplitSeq(listOut, "\n") {
		if strings.Contains(line, bID) && strings.Contains(line, aID) {
			t.Errorf("expected B's row to no longer contain parent A (%s) after unlink, got:\n%s", aID, listOut)
			break
		}
	}
}

func TestFeatureUnlink_not_linked(t *testing.T) {
	dir := t.TempDir()

	aOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature A")
	if exitCode != 0 {
		t.Fatalf("create feature A: expected exit code 0, got %d", exitCode)
	}
	aID := strings.TrimSpace(aOut)

	bOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature B")
	if exitCode != 0 {
		t.Fatalf("create feature B: expected exit code 0, got %d", exitCode)
	}
	bID := strings.TrimSpace(bOut)

	_, _, exitCode = runChklist(t, dir, "", "feature", "unlink", aID, bID)
	if exitCode != 0 {
		t.Fatalf("unlink (not linked): expected exit code 0 (no-op), got %d", exitCode)
	}
}

func TestFeatureCheck_ready(t *testing.T) {
	dir := t.TempDir()

	aOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature A")
	if exitCode != 0 {
		t.Fatalf("create feature A: expected exit code 0, got %d", exitCode)
	}
	aID := strings.TrimSpace(aOut)

	stdout, _, exitCode := runChklist(t, dir, "", "feature", "check", aID)
	if exitCode != 0 {
		t.Fatalf("check: expected exit code 0, got %d", exitCode)
	}
	if strings.TrimSpace(stdout) != "ready" {
		t.Errorf("expected stdout %q, got %q", "ready", strings.TrimSpace(stdout))
	}
}

func TestFeatureCheck_pending(t *testing.T) {
	dir := t.TempDir()

	aOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature A")
	if exitCode != 0 {
		t.Fatalf("create feature A: expected exit code 0, got %d", exitCode)
	}
	aID := strings.TrimSpace(aOut)

	bOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature B")
	if exitCode != 0 {
		t.Fatalf("create feature B: expected exit code 0, got %d", exitCode)
	}
	bID := strings.TrimSpace(bOut)

	_, _, exitCode = runChklist(t, dir, "", "feature", "link", aID, bID)
	if exitCode != 0 {
		t.Fatalf("link A→B: expected exit code 0, got %d", exitCode)
	}

	stdout, _, exitCode := runChklist(t, dir, "", "feature", "check", bID)
	if exitCode != 0 {
		t.Fatalf("check: expected exit code 0, got %d", exitCode)
	}
	if strings.TrimSpace(stdout) != "pending" {
		t.Errorf("expected stdout %q, got %q", "pending", strings.TrimSpace(stdout))
	}
}

func TestFeatureCheck_blocked(t *testing.T) {
	dir := t.TempDir()

	aOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature A")
	if exitCode != 0 {
		t.Fatalf("create feature A: expected exit code 0, got %d", exitCode)
	}
	aID := strings.TrimSpace(aOut)

	taskOut, _, exitCode := runChklist(t, dir, "", "task", "create", aID, "task title")
	if exitCode != 0 {
		t.Fatalf("task create: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(taskOut)

	_, _, exitCode = runChklist(t, dir, "reason", "task", "block", taskID)
	if exitCode != 0 {
		t.Fatalf("task block: expected exit code 0, got %d", exitCode)
	}

	stdout, _, exitCode := runChklist(t, dir, "", "feature", "check", aID)
	if exitCode != 0 {
		t.Fatalf("check: expected exit code 0, got %d", exitCode)
	}
	if strings.TrimSpace(stdout) != "blocked" {
		t.Errorf("expected stdout %q, got %q", "blocked", strings.TrimSpace(stdout))
	}
}

func TestFeatureCheck_done(t *testing.T) {
	dir := t.TempDir()

	aOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature A")
	if exitCode != 0 {
		t.Fatalf("create feature A: expected exit code 0, got %d", exitCode)
	}
	aID := strings.TrimSpace(aOut)

	taskOut, _, exitCode := runChklist(t, dir, "", "task", "create", aID, "task title")
	if exitCode != 0 {
		t.Fatalf("task create: expected exit code 0, got %d", exitCode)
	}
	taskID := strings.TrimSpace(taskOut)

	_, _, exitCode = runChklist(t, dir, "", "task", "done", taskID)
	if exitCode != 0 {
		t.Fatalf("task done: expected exit code 0, got %d", exitCode)
	}

	stdout, _, exitCode := runChklist(t, dir, "", "feature", "check", aID)
	if exitCode != 0 {
		t.Fatalf("check: expected exit code 0, got %d", exitCode)
	}
	if strings.TrimSpace(stdout) != "done" {
		t.Errorf("expected stdout %q, got %q", "done", strings.TrimSpace(stdout))
	}
}

func TestFeatureCheck_not_found(t *testing.T) {
	dir := t.TempDir()
	_, _, exitCode := runChklist(t, dir, "", "feature", "check", "01HXFAKEULID00000000000000")
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code for checking non-existent feature, got 0")
	}
}

func TestFeatureNext_returns_ready(t *testing.T) {
	dir := t.TempDir()

	aOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature A")
	if exitCode != 0 {
		t.Fatalf("create feature A: expected exit code 0, got %d", exitCode)
	}
	aID := strings.TrimSpace(aOut)

	bOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature B")
	if exitCode != 0 {
		t.Fatalf("create feature B: expected exit code 0, got %d", exitCode)
	}
	bID := strings.TrimSpace(bOut)

	_, _, exitCode = runChklist(t, dir, "", "feature", "link", aID, bID)
	if exitCode != 0 {
		t.Fatalf("link A→B: expected exit code 0, got %d", exitCode)
	}

	stdout, _, exitCode := runChklist(t, dir, "", "feature", "next")
	if exitCode != 0 {
		t.Fatalf("feature next: expected exit code 0, got %d", exitCode)
	}
	if !strings.Contains(stdout, aID) {
		t.Errorf("expected stdout to contain aID %q, got:\n%s", aID, stdout)
	}
	if strings.Contains(stdout, bID) {
		t.Errorf("expected stdout NOT to contain bID %q (blocked by A), got:\n%s", bID, stdout)
	}
}

func TestFeatureNext_empty(t *testing.T) {
	dir := t.TempDir()
	stdout, _, exitCode := runChklist(t, dir, "", "feature", "next")
	if exitCode != 0 {
		t.Fatalf("feature next: expected exit code 0, got %d", exitCode)
	}
	if strings.TrimSpace(stdout) != "" {
		t.Errorf("expected empty stdout for fresh dir, got %q", stdout)
	}
}

func TestFeatureDelete_cleans_parent_refs(t *testing.T) {
	dir := t.TempDir()

	aOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature A")
	if exitCode != 0 {
		t.Fatalf("create feature A: expected exit code 0, got %d", exitCode)
	}
	aID := strings.TrimSpace(aOut)

	bOut, _, exitCode := runChklist(t, dir, "", "feature", "create", "Feature B")
	if exitCode != 0 {
		t.Fatalf("create feature B: expected exit code 0, got %d", exitCode)
	}
	bID := strings.TrimSpace(bOut)

	_, _, exitCode = runChklist(t, dir, "", "feature", "link", aID, bID)
	if exitCode != 0 {
		t.Fatalf("link A→B: expected exit code 0, got %d", exitCode)
	}

	_, _, exitCode = runChklist(t, dir, "", "feature", "delete", aID)
	if exitCode != 0 {
		t.Fatalf("delete A: expected exit code 0, got %d", exitCode)
	}

	stdout, _, exitCode := runChklist(t, dir, "", "feature", "check", bID)
	if exitCode != 0 {
		t.Fatalf("check B after delete A: expected exit code 0, got %d", exitCode)
	}
	if strings.TrimSpace(stdout) != "ready" {
		t.Errorf("expected stdout %q after parent deleted, got %q", "ready", strings.TrimSpace(stdout))
	}
}
