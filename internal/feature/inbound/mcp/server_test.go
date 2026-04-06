package mcp_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/JLugagne/chklist/internal/feature/app"
	mcpinbound "github.com/JLugagne/chklist/internal/feature/inbound/mcp"
	bboltrepo "github.com/JLugagne/chklist/internal/feature/outbound/bbolt"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// testClient wires a real in-process MCP server against a real bbolt DB
// in a temp directory and returns a connected MCP client session.
func testClient(t *testing.T) *sdkmcp.ClientSession {
	t.Helper()

	dir := t.TempDir()
	db, err := bboltrepo.Open(dir+"/.chklist/tasks.db", 2*time.Second)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	svc := app.New(app.Config{
		Features:   bboltrepo.NewFeatureRepo(db),
		Tasks:      bboltrepo.NewTaskRepo(db),
		MaxRetries: 3,
	})

	srv := mcpinbound.NewServer(svc, svc)

	serverTransport, clientTransport := sdkmcp.NewInMemoryTransports()

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	serverSession, err := srv.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { serverSession.Close() })

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "test", Version: "1.0"}, nil)
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { clientSession.Close() })

	return clientSession
}

// call invokes a tool and returns (text, isError).
func call(t *testing.T, cs *sdkmcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	ctx := context.Background()
	result, err := cs.CallTool(ctx, &sdkmcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool %q: %v", name, err)
	}
	var text string
	for _, c := range result.Content {
		if tc, ok := c.(*sdkmcp.TextContent); ok {
			text += tc.Text
		}
	}
	return text, result.IsError
}

func mustCall(t *testing.T, cs *sdkmcp.ClientSession, name string, args map[string]any) string {
	t.Helper()
	text, isErr := call(t, cs, name, args)
	if isErr {
		t.Fatalf("tool %q returned error: %s", name, text)
	}
	return text
}

func createFeature(t *testing.T, cs *sdkmcp.ClientSession, title string) string {
	t.Helper()
	out := mustCall(t, cs, "feature_create", map[string]any{
		"title": title, "description": "", "parent_ids": nil,
	})
	return strings.TrimSpace(out)
}

func createTask(t *testing.T, cs *sdkmcp.ClientSession, featID, title string) string {
	t.Helper()
	out := mustCall(t, cs, "task_create", map[string]any{
		"feature_id": featID, "title": title, "content": "", "depends_on": nil,
	})
	return strings.TrimSpace(out)
}

// --- tests ---

func TestMCPServer_ToolsList(t *testing.T) {
	cs := testClient(t)
	ctx := context.Background()

	result, err := cs.ListTools(ctx, &sdkmcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}

	names := make(map[string]bool)
	for _, tool := range result.Tools {
		names[tool.Name] = true
	}

	expected := []string{
		"feature_create", "feature_list", "feature_show", "feature_delete",
		"feature_link", "feature_unlink", "feature_check", "feature_next",
		"task_create", "task_list", "task_show", "task_delete",
		"task_done", "task_block", "task_unblock", "task_summarize",
		"task_link", "task_unlink", "task_next",
		"task_start", "task_inspect", "task_blocked", "task_update",
		"stats",
	}
	for _, name := range expected {
		if !names[name] {
			t.Errorf("expected tool %q in list", name)
		}
	}
	t.Logf("registered %d tools", len(result.Tools))
}

func TestMCPServer_FeatureCreate(t *testing.T) {
	cs := testClient(t)
	id := createFeature(t, cs, "My Feature")
	if len(id) != 26 {
		t.Errorf("expected 26-char ULID, got %q", id)
	}
}

func TestMCPServer_FeatureCreate_EmptyTitle(t *testing.T) {
	cs := testClient(t)
	_, isErr := call(t, cs, "feature_create", map[string]any{"title": "", "description": "", "parent_ids": nil})
	if !isErr {
		t.Fatal("expected isError=true for empty title")
	}
}

func TestMCPServer_FeatureList(t *testing.T) {
	cs := testClient(t)
	createFeature(t, cs, "Alpha")
	createFeature(t, cs, "Beta")

	out := mustCall(t, cs, "feature_list", map[string]any{})
	if !strings.Contains(out, "Alpha") {
		t.Errorf("expected 'Alpha' in list:\n%s", out)
	}
	if !strings.Contains(out, "Beta") {
		t.Errorf("expected 'Beta' in list:\n%s", out)
	}
}

func TestMCPServer_FeatureShow(t *testing.T) {
	cs := testClient(t)
	out := mustCall(t, cs, "feature_create", map[string]any{
		"title": "Show Me", "description": "my desc", "parent_ids": nil,
	})
	featID := strings.TrimSpace(out)

	out = mustCall(t, cs, "feature_show", map[string]any{"id": featID, "with_tasks": false})
	if !strings.Contains(out, "Show Me") {
		t.Errorf("expected title in output:\n%s", out)
	}
	if !strings.Contains(out, "my desc") {
		t.Errorf("expected description in output:\n%s", out)
	}
	if !strings.Contains(out, featID) {
		t.Errorf("expected ID in output:\n%s", out)
	}
}

func TestMCPServer_FeatureShow_WithTasks(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "Feature With Tasks")
	taskID := createTask(t, cs, featID, "Do something")

	out := mustCall(t, cs, "feature_show", map[string]any{"id": featID, "with_tasks": true})
	if !strings.Contains(out, taskID) {
		t.Errorf("expected task ID in output:\n%s", out)
	}
}

func TestMCPServer_FeatureDelete(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "Deletable")

	mustCall(t, cs, "feature_delete", map[string]any{"id": featID})

	_, isErr := call(t, cs, "feature_show", map[string]any{"id": featID, "with_tasks": false})
	if !isErr {
		t.Fatal("expected error fetching deleted feature")
	}
}

func TestMCPServer_FeatureLinkUnlink(t *testing.T) {
	cs := testClient(t)
	aID := createFeature(t, cs, "A")
	bID := createFeature(t, cs, "B")

	mustCall(t, cs, "feature_link", map[string]any{"parent_id": aID, "child_id": bID})

	out := mustCall(t, cs, "feature_check", map[string]any{"id": bID})
	if strings.TrimSpace(out) != "pending" {
		t.Errorf("expected pending after link, got %q", out)
	}

	mustCall(t, cs, "feature_unlink", map[string]any{"parent_id": aID, "child_id": bID})

	out = mustCall(t, cs, "feature_check", map[string]any{"id": bID})
	if strings.TrimSpace(out) != "ready" {
		t.Errorf("expected ready after unlink, got %q", out)
	}
}

func TestMCPServer_FeatureLink_Cycle(t *testing.T) {
	cs := testClient(t)
	aID := createFeature(t, cs, "A")
	bID := createFeature(t, cs, "B")

	mustCall(t, cs, "feature_link", map[string]any{"parent_id": aID, "child_id": bID})

	_, isErr := call(t, cs, "feature_link", map[string]any{"parent_id": bID, "child_id": aID})
	if !isErr {
		t.Fatal("expected cycle detection error")
	}
}

func TestMCPServer_FeatureCheck(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "Check Me")

	out := mustCall(t, cs, "feature_check", map[string]any{"id": featID})
	if strings.TrimSpace(out) != "ready" {
		t.Errorf("expected ready, got %q", out)
	}
}

func TestMCPServer_FeatureNext(t *testing.T) {
	cs := testClient(t)
	aID := createFeature(t, cs, "A")
	bID := createFeature(t, cs, "B")
	mustCall(t, cs, "feature_link", map[string]any{"parent_id": aID, "child_id": bID})

	out := mustCall(t, cs, "feature_next", map[string]any{})
	if !strings.Contains(out, aID) {
		t.Errorf("expected aID %q in next:\n%s", aID, out)
	}
	if strings.Contains(out, bID) {
		t.Errorf("expected bID %q NOT in next (blocked by A):\n%s", bID, out)
	}
}

func TestMCPServer_TaskCreate(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	taskID := createTask(t, cs, featID, "Do work")
	if len(taskID) != 26 {
		t.Errorf("expected 26-char ULID, got %q", taskID)
	}
}

func TestMCPServer_TaskList(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	createTask(t, cs, featID, "T1")
	createTask(t, cs, featID, "T2")

	out := mustCall(t, cs, "task_list", map[string]any{"feature_id": featID, "status_filter": ""})
	if !strings.Contains(out, "T1") || !strings.Contains(out, "T2") {
		t.Errorf("expected both tasks in list:\n%s", out)
	}
}

func TestMCPServer_TaskList_StatusFilter(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	createTask(t, cs, featID, "Pending")
	blockedID := createTask(t, cs, featID, "Blocked")
	mustCall(t, cs, "task_block", map[string]any{"task_id": blockedID, "reason": "waiting"})

	out := mustCall(t, cs, "task_list", map[string]any{"feature_id": featID, "status_filter": "blocked"})
	if !strings.Contains(out, "Blocked") {
		t.Errorf("expected 'Blocked' in filtered list:\n%s", out)
	}
	if strings.Contains(out, "Pending") {
		t.Errorf("expected 'Pending' filtered out:\n%s", out)
	}
}

func TestMCPServer_TaskShow(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	out := mustCall(t, cs, "task_create", map[string]any{
		"feature_id": featID, "title": "Show Task", "content": "do it", "depends_on": nil,
	})
	taskID := strings.TrimSpace(out)

	out = mustCall(t, cs, "task_show", map[string]any{"task_id": taskID, "with_deps": false})
	if !strings.Contains(out, "Show Task") {
		t.Errorf("expected title in output:\n%s", out)
	}
	if !strings.Contains(out, "do it") {
		t.Errorf("expected content in output:\n%s", out)
	}
}

func TestMCPServer_TaskDone(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	taskID := createTask(t, cs, featID, "T")

	mustCall(t, cs, "task_done", map[string]any{"task_id": taskID})

	out := mustCall(t, cs, "task_show", map[string]any{"task_id": taskID, "with_deps": false})
	if !strings.Contains(out, "done") {
		t.Errorf("expected status 'done':\n%s", out)
	}
}

func TestMCPServer_TaskDone_PrintsNextTasks(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	t1ID := createTask(t, cs, featID, "T1")
	t2ID := createTask(t, cs, featID, "T2")
	mustCall(t, cs, "task_link", map[string]any{"parent_task_id": t1ID, "child_task_id": t2ID})

	out := mustCall(t, cs, "task_done", map[string]any{"task_id": t1ID})
	if !strings.Contains(out, t2ID) {
		t.Errorf("expected next task %q in task_done output:\n%s", t2ID, out)
	}
}

func TestMCPServer_TaskDone_PrintsNextFeature(t *testing.T) {
	cs := testClient(t)
	fAID := createFeature(t, cs, "A")
	tAID := createTask(t, cs, fAID, "TA")
	fBID := createFeature(t, cs, "B")
	mustCall(t, cs, "feature_link", map[string]any{"parent_id": fAID, "child_id": fBID})

	out := mustCall(t, cs, "task_done", map[string]any{"task_id": tAID})
	if !strings.Contains(out, fBID) {
		t.Errorf("expected next feature %q in task_done output:\n%s", fBID, out)
	}
}

func TestMCPServer_TaskBlockUnblock(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	taskID := createTask(t, cs, featID, "T")

	mustCall(t, cs, "task_block", map[string]any{"task_id": taskID, "reason": "need approval"})

	out := mustCall(t, cs, "task_show", map[string]any{"task_id": taskID, "with_deps": false})
	if !strings.Contains(out, "blocked") {
		t.Errorf("expected status 'blocked':\n%s", out)
	}
	if !strings.Contains(out, "need approval") {
		t.Errorf("expected block reason:\n%s", out)
	}

	mustCall(t, cs, "task_unblock", map[string]any{"task_id": taskID})

	out = mustCall(t, cs, "task_show", map[string]any{"task_id": taskID, "with_deps": false})
	if !strings.Contains(out, "pending") {
		t.Errorf("expected status 'pending' after unblock:\n%s", out)
	}
}

func TestMCPServer_TaskSummarize(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	taskID := createTask(t, cs, featID, "T")
	mustCall(t, cs, "task_done", map[string]any{"task_id": taskID})

	mustCall(t, cs, "task_summarize", map[string]any{"task_id": taskID, "summary": "completed via refactor"})

	out := mustCall(t, cs, "task_show", map[string]any{"task_id": taskID, "with_deps": false})
	if !strings.Contains(out, "completed via refactor") {
		t.Errorf("expected summary in output:\n%s", out)
	}
}

func TestMCPServer_TaskLinkUnlink(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	t1ID := createTask(t, cs, featID, "T1")
	t2ID := createTask(t, cs, featID, "T2")

	mustCall(t, cs, "task_link", map[string]any{"parent_task_id": t1ID, "child_task_id": t2ID})

	out := mustCall(t, cs, "task_show", map[string]any{"task_id": t2ID, "with_deps": false})
	if !strings.Contains(out, t1ID) {
		t.Errorf("expected t1ID in t2 deps:\n%s", out)
	}

	mustCall(t, cs, "task_unlink", map[string]any{"parent_task_id": t1ID, "child_task_id": t2ID})
}

func TestMCPServer_TaskDelete(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	taskID := createTask(t, cs, featID, "T")

	mustCall(t, cs, "task_delete", map[string]any{"task_id": taskID})

	_, isErr := call(t, cs, "task_show", map[string]any{"task_id": taskID, "with_deps": false})
	if !isErr {
		t.Fatal("expected error fetching deleted task")
	}
}

func TestMCPServer_Stats(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	createTask(t, cs, featID, "T")

	out := mustCall(t, cs, "stats", map[string]any{})
	if !strings.Contains(out, "features:") {
		t.Errorf("expected 'features:' in stats:\n%s", out)
	}
	if !strings.Contains(out, "tasks:") {
		t.Errorf("expected 'tasks:' in stats:\n%s", out)
	}
}

func TestMCPServer_TaskNext_no_deps(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	t1ID := createTask(t, cs, featID, "T1")
	t2ID := createTask(t, cs, featID, "T2")
	mustCall(t, cs, "task_done", map[string]any{"task_id": t2ID})

	out := mustCall(t, cs, "task_next", map[string]any{"feature_id": featID})
	if !strings.Contains(out, t1ID) {
		t.Errorf("expected t1ID %q in next output:\n%s", t1ID, out)
	}
	if strings.Contains(out, t2ID) {
		t.Errorf("expected done task %q NOT in next output:\n%s", t2ID, out)
	}
}

func TestMCPServer_TaskNext_dep_blocks(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	t1ID := createTask(t, cs, featID, "T1")
	t2ID := createTask(t, cs, featID, "T2")
	mustCall(t, cs, "task_link", map[string]any{"parent_task_id": t1ID, "child_task_id": t2ID})

	out := mustCall(t, cs, "task_next", map[string]any{"feature_id": featID})
	if !strings.Contains(out, t1ID) {
		t.Errorf("expected t1ID %q in next:\n%s", t1ID, out)
	}
	if strings.Contains(out, t2ID) {
		t.Errorf("expected t2ID %q NOT in next (dep not done):\n%s", t2ID, out)
	}
}

func TestMCPServer_TaskNext_dep_done_unblocks(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	t1ID := createTask(t, cs, featID, "T1")
	t2ID := createTask(t, cs, featID, "T2")
	mustCall(t, cs, "task_link", map[string]any{"parent_task_id": t1ID, "child_task_id": t2ID})
	mustCall(t, cs, "task_done", map[string]any{"task_id": t1ID})

	out := mustCall(t, cs, "task_next", map[string]any{"feature_id": featID})
	if !strings.Contains(out, t2ID) {
		t.Errorf("expected t2ID %q in next after dep done:\n%s", t2ID, out)
	}
}

func TestMCPServer_TaskShow_WithDeps(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")

	depID := createTask(t, cs, featID, "Dep")
	mustCall(t, cs, "task_done", map[string]any{"task_id": depID})
	mustCall(t, cs, "task_summarize", map[string]any{"task_id": depID, "summary": "dep done"})

	childID := strings.TrimSpace(mustCall(t, cs, "task_create", map[string]any{
		"feature_id": featID, "title": "Child", "content": "", "depends_on": []string{depID},
	}))

	out := mustCall(t, cs, "task_show", map[string]any{"task_id": childID, "with_deps": true})
	if !strings.Contains(out, "dep done") {
		t.Errorf("expected dep summary in output:\n%s", out)
	}
}

func TestMCPServer_TaskStart(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	taskID := createTask(t, cs, featID, "Start Me")

	out := mustCall(t, cs, "task_start", map[string]any{"task_id": taskID, "with_deps": false})
	if !strings.Contains(out, "Start Me") {
		t.Errorf("expected title in task_start output:\n%s", out)
	}
	if !strings.Contains(out, "running") {
		t.Errorf("expected status 'running' in task_start output:\n%s", out)
	}
}

func TestMCPServer_TaskStart_Idempotent(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	taskID := createTask(t, cs, featID, "Idempotent Start")

	mustCall(t, cs, "task_start", map[string]any{"task_id": taskID, "with_deps": false})
	// Second call should also succeed (no error)
	out := mustCall(t, cs, "task_start", map[string]any{"task_id": taskID, "with_deps": false})
	if !strings.Contains(out, "running") {
		t.Errorf("expected status 'running' on second task_start call:\n%s", out)
	}
}

func TestMCPServer_TaskBlocked(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	taskID := createTask(t, cs, featID, "Blocked Task")
	mustCall(t, cs, "task_block", map[string]any{"task_id": taskID, "reason": "waiting for review"})

	out := mustCall(t, cs, "task_blocked", map[string]any{})
	if !strings.Contains(out, taskID) {
		t.Errorf("expected task ID %q in task_blocked output:\n%s", taskID, out)
	}
}

func TestMCPServer_TaskUpdate(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	taskID := strings.TrimSpace(mustCall(t, cs, "task_create", map[string]any{
		"feature_id": featID, "title": "Update Me", "content": "original", "depends_on": nil,
	}))

	mustCall(t, cs, "task_update", map[string]any{"task_id": taskID, "content": "appended"})

	out := mustCall(t, cs, "task_inspect", map[string]any{"task_id": taskID, "with_deps": false})
	if !strings.Contains(out, "original") {
		t.Errorf("expected original content in inspect output:\n%s", out)
	}
	if !strings.Contains(out, "appended") {
		t.Errorf("expected appended content in inspect output:\n%s", out)
	}
}

func TestMCPServer_TaskBlock_PrintsNext(t *testing.T) {
	cs := testClient(t)
	featID := createFeature(t, cs, "F")
	t1ID := createTask(t, cs, featID, "T1")
	t2ID := createTask(t, cs, featID, "T2")

	// T2 depends on T1, so blocking T1 should yield no next tasks (T2 blocked by dep)
	mustCall(t, cs, "task_link", map[string]any{"parent_task_id": t1ID, "child_task_id": t2ID})

	// Block T1. The output is next tasks + next features.
	out := mustCall(t, cs, "task_block", map[string]any{"task_id": t1ID, "reason": "blocked reason"})
	// T2 is not ready (depends on T1 which is now blocked), so it should NOT appear
	if strings.Contains(out, t2ID) {
		t.Errorf("expected t2ID %q NOT in task_block next output (T2 depends on blocked T1):\n%s", t2ID, out)
	}
	_ = out // success is the key assertion
}
