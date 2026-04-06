// Package mcp provides an MCP server inbound adapter for chklist.
// It exposes the same operations as the CLI as MCP tools.
package mcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/JLugagne/chklist/internal/feature/domain"
	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// NewServer creates a fully configured MCP server exposing all chklist operations as tools.
func NewServer(featureSvc featuresvc.Service, taskSvc tasksvc.Service) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{
		Name:    "chklist",
		Version: "1.0.0",
	}, nil)

	registerFeatureTools(s, featureSvc, taskSvc)
	registerTaskTools(s, featureSvc, taskSvc)
	registerStatsTools(s, featureSvc, taskSvc)

	return s
}

// --- helpers ---

func textResult(text string) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}, nil, nil
}

func errResult(err error) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
		IsError: true,
	}, nil, nil
}

func featureToMarkdown(f domain.Feature, status string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", f.Title)
	fmt.Fprintf(&b, "**ID:** %s\n", f.ID)
	fmt.Fprintf(&b, "**Status:** %s\n", status)
	if len(f.ParentIDs) > 0 {
		fmt.Fprintf(&b, "**Parents:** %s\n", strings.Join(f.ParentIDs, ", "))
	}
	if f.Description != "" {
		fmt.Fprintf(&b, "\n## Description\n\n%s\n", f.Description)
	}
	return b.String()
}

func taskToMarkdown(t domain.Task) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", t.Title)
	fmt.Fprintf(&b, "**ID:** %s\n", t.ID)
	fmt.Fprintf(&b, "**Feature:** %s\n", t.FeatureID)
	fmt.Fprintf(&b, "**Status:** %s\n", t.Status)
	fmt.Fprintf(&b, "**Retries:** %d\n", t.Retries)
	if len(t.DependsOn) > 0 {
		fmt.Fprintf(&b, "**Depends On:** %s\n", strings.Join(t.DependsOn, ", "))
	}
	if t.BlockReason != "" {
		fmt.Fprintf(&b, "**Block Reason:** %s\n", t.BlockReason)
	}
	if t.Content != "" {
		fmt.Fprintf(&b, "\n## Content\n\n%s\n", t.Content)
	}
	if t.Summary != "" {
		fmt.Fprintf(&b, "\n## Summary\n\n%s\n", t.Summary)
	}
	return b.String()
}

func featureListMarkdown(features []domain.Feature) string {
	var b strings.Builder
	fmt.Fprintln(&b, "| ID | Title | Parents |")
	fmt.Fprintln(&b, "| --- | --- | --- |")
	for _, f := range features {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", f.ID, f.Title, strings.Join(f.ParentIDs, ","))
	}
	return b.String()
}

func taskListMarkdown(tasks []domain.Task, statusFilter string) string {
	var allowed map[string]bool
	if statusFilter != "" {
		allowed = make(map[string]bool)
		for part := range strings.SplitSeq(statusFilter, ",") {
			allowed[strings.TrimSpace(part)] = true
		}
	}
	var b strings.Builder
	fmt.Fprintln(&b, "| ID | Title | Status | Retries |")
	fmt.Fprintln(&b, "| --- | --- | --- | --- |")
	for _, t := range tasks {
		if allowed != nil && !allowed[t.Status] {
			continue
		}
		status := t.Status
		if t.Status == "blocked" && t.BlockReason != "" {
			status = fmt.Sprintf("blocked (reason: %s)", t.BlockReason)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %d |\n", t.ID, t.Title, status, t.Retries)
	}
	return b.String()
}

// --- feature tools ---

func registerFeatureTools(s *mcp.Server, featureSvc featuresvc.Service, taskSvc tasksvc.Service) {
	type featureCreateArgs struct {
		Title       string   `json:"title" jsonschema:"required,the feature title"`
		Description string   `json:"description" jsonschema:"the feature description"`
		ParentIDs   []string `json:"parent_ids" jsonschema:"parent feature IDs (DAG dependencies)"`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "feature_create",
		Description: "Create a new feature",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args featureCreateArgs) (*mcp.CallToolResult, any, error) {
		f, err := featureSvc.CreateFeature(ctx, args.Title, args.Description, args.ParentIDs)
		if err != nil {
			return errResult(err)
		}
		return textResult(f.ID)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "feature_list",
		Description: "List all features",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		features, err := featureSvc.ListFeatures(ctx)
		if err != nil {
			return errResult(err)
		}
		return textResult(featureListMarkdown(features))
	})

	type featureIDArgs struct {
		ID string `json:"id" jsonschema:"required,the feature ID"`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "feature_show",
		Description: "Show full feature details including description and optional tasks",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args struct {
		ID        string `json:"id" jsonschema:"required,the feature ID"`
		WithTasks bool   `json:"with_tasks" jsonschema:"include task list in output"`
	}) (*mcp.CallToolResult, any, error) {
		f, err := featureSvc.GetFeature(ctx, args.ID)
		if err != nil {
			return errResult(err)
		}
		status, err := featureSvc.CheckFeature(ctx, f.ID)
		if err != nil {
			return errResult(err)
		}
		out := featureToMarkdown(f, status)
		if args.WithTasks {
			tasks, err := taskSvc.ListTasks(ctx, f.ID)
			if err != nil {
				return errResult(err)
			}
			out += "\n## Tasks\n\n" + taskListMarkdown(tasks, "")
		}
		return textResult(out)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "feature_delete",
		Description: "Delete a feature and all its tasks",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args featureIDArgs) (*mcp.CallToolResult, any, error) {
		if err := featureSvc.DeleteFeature(ctx, args.ID); err != nil {
			return errResult(err)
		}
		return textResult("deleted")
	})

	type featureLinkArgs struct {
		ParentID string `json:"parent_id" jsonschema:"required,parent feature ID"`
		ChildID  string `json:"child_id" jsonschema:"required,child feature ID"`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "feature_link",
		Description: "Add a parent dependency between two features",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args featureLinkArgs) (*mcp.CallToolResult, any, error) {
		if err := featureSvc.LinkFeature(ctx, args.ParentID, args.ChildID); err != nil {
			return errResult(err)
		}
		return textResult("linked")
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "feature_unlink",
		Description: "Remove a parent dependency between two features",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args featureLinkArgs) (*mcp.CallToolResult, any, error) {
		if err := featureSvc.UnlinkFeature(ctx, args.ParentID, args.ChildID); err != nil {
			return errResult(err)
		}
		return textResult("unlinked")
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "feature_check",
		Description: "Get the computed status of a feature (pending/ready/blocked/done)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args featureIDArgs) (*mcp.CallToolResult, any, error) {
		status, err := featureSvc.CheckFeature(ctx, args.ID)
		if err != nil {
			return errResult(err)
		}
		return textResult(status)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "feature_next",
		Description: "Get IDs of all features that are ready to work on",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		ids, err := featureSvc.NextFeatures(ctx)
		if err != nil {
			return errResult(err)
		}
		return textResult(strings.Join(ids, "\n"))
	})
}

// --- task tools ---

func registerTaskTools(s *mcp.Server, featureSvc featuresvc.Service, taskSvc tasksvc.Service) {

	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_next",
		Description: "List IDs of pending tasks for a feature whose dependencies are all done",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args struct {
		FeatureID string `json:"feature_id" jsonschema:"required,the feature ID"`
	}) (*mcp.CallToolResult, any, error) {
		ids, err := taskSvc.NextTasks(ctx, args.FeatureID)
		if err != nil {
			return errResult(err)
		}
		return textResult(strings.Join(ids, "\n"))
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_start",
		Description: "Claim a task (marks it running) and return full details. If already running, returns current details. Prints content including full update trace.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args struct {
		TaskID   string `json:"task_id" jsonschema:"required,the task ID"`
		WithDeps bool   `json:"with_deps" jsonschema:"include summaries of done dependencies"`
	}) (*mcp.CallToolResult, any, error) {
		task, err := taskSvc.StartTask(ctx, args.TaskID)
		if err != nil {
			return errResult(err)
		}
		out := taskToMarkdown(task)
		if args.WithDeps && len(task.DependsOn) > 0 {
			var b strings.Builder
			b.WriteString("\n## Dependency Summaries\n\n")
			for _, depID := range task.DependsOn {
				dep, err := taskSvc.GetTask(ctx, depID)
				if err != nil {
					fmt.Fprintf(&b, "### %s — error: %v\n\n", depID, err)
					continue
				}
				if dep.Status != "done" {
					continue
				}
				fmt.Fprintf(&b, "### %s (%s) — done\n\n", dep.Title, dep.ID)
				if dep.Summary != "" {
					fmt.Fprintf(&b, "%s\n\n", dep.Summary)
				} else {
					b.WriteString("(no summary)\n\n")
				}
			}
			out += b.String()
		}
		return textResult(out)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_create",
		Description: "Create a new task under a feature",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args struct {
		FeatureID string   `json:"feature_id" jsonschema:"required,the feature ID to attach this task to"`
		Title     string   `json:"title" jsonschema:"required,the task title"`
		Content   string   `json:"content" jsonschema:"task instructions or details"`
		DependsOn []string `json:"depends_on" jsonschema:"task IDs this task depends on"`
	}) (*mcp.CallToolResult, any, error) {
		task, err := taskSvc.CreateTask(ctx, args.FeatureID, args.Title, args.Content, args.DependsOn)
		if err != nil {
			return errResult(err)
		}
		return textResult(task.ID)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_list",
		Description: "List tasks for a feature, optionally filtered by status",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args struct {
		FeatureID    string `json:"feature_id" jsonschema:"required,the feature ID"`
		StatusFilter string `json:"status_filter" jsonschema:"comma-separated statuses to filter by: pending,running,blocked,done"`
	}) (*mcp.CallToolResult, any, error) {
		tasks, err := taskSvc.ListTasks(ctx, args.FeatureID)
		if err != nil {
			return errResult(err)
		}
		return textResult(taskListMarkdown(tasks, args.StatusFilter))
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_show",
		Description: "Show full task details including content, summary, and optional dependency summaries",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args struct {
		TaskID   string `json:"task_id" jsonschema:"required,the task ID"`
		WithDeps bool   `json:"with_deps" jsonschema:"include summaries of done dependencies"`
	}) (*mcp.CallToolResult, any, error) {
		task, err := taskSvc.GetTask(ctx, args.TaskID)
		if err != nil {
			return errResult(err)
		}
		out := taskToMarkdown(task)
		if args.WithDeps && len(task.DependsOn) > 0 {
			var b strings.Builder
			b.WriteString("\n## Dependency Summaries\n\n")
			for _, depID := range task.DependsOn {
				dep, err := taskSvc.GetTask(ctx, depID)
				if err != nil {
					fmt.Fprintf(&b, "### %s — error: %v\n\n", depID, err)
					continue
				}
				if dep.Status != "done" {
					continue
				}
				fmt.Fprintf(&b, "### %s (%s) — done\n\n", dep.Title, dep.ID)
				if dep.Summary != "" {
					fmt.Fprintf(&b, "%s\n\n", dep.Summary)
				} else {
					b.WriteString("(no summary)\n\n")
				}
			}
			out += b.String()
		}
		return textResult(out)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_inspect",
		Description: "Inspect full task details including content, summary, and optional dependency summaries",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args struct {
		TaskID   string `json:"task_id" jsonschema:"required,the task ID"`
		WithDeps bool   `json:"with_deps" jsonschema:"include summaries of done dependencies"`
	}) (*mcp.CallToolResult, any, error) {
		task, err := taskSvc.GetTask(ctx, args.TaskID)
		if err != nil {
			return errResult(err)
		}
		out := taskToMarkdown(task)
		if args.WithDeps && len(task.DependsOn) > 0 {
			var b strings.Builder
			b.WriteString("\n## Dependency Summaries\n\n")
			for _, depID := range task.DependsOn {
				dep, err := taskSvc.GetTask(ctx, depID)
				if err != nil {
					fmt.Fprintf(&b, "### %s — error: %v\n\n", depID, err)
					continue
				}
				if dep.Status != "done" {
					continue
				}
				fmt.Fprintf(&b, "### %s (%s) — done\n\n", dep.Title, dep.ID)
				if dep.Summary != "" {
					fmt.Fprintf(&b, "%s\n\n", dep.Summary)
				} else {
					b.WriteString("(no summary)\n\n")
				}
			}
			out += b.String()
		}
		return textResult(out)
	})

	type taskIDArgs struct {
		TaskID string `json:"task_id" jsonschema:"required,the task ID"`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_delete",
		Description: "Delete a task",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args taskIDArgs) (*mcp.CallToolResult, any, error) {
		if err := taskSvc.DeleteTask(ctx, args.TaskID); err != nil {
			return errResult(err)
		}
		return textResult("deleted")
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_done",
		Description: "Mark a task as done. Returns next ready task IDs for the feature and next ready feature IDs (same as task_next and feature_next).",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args taskIDArgs) (*mcp.CallToolResult, any, error) {
		task, err := taskSvc.GetTask(ctx, args.TaskID)
		if err != nil {
			return errResult(err)
		}
		if err := taskSvc.DoneTask(ctx, args.TaskID); err != nil {
			return errResult(err)
		}
		nextTasks, err := taskSvc.NextTasks(ctx, task.FeatureID)
		if err != nil {
			return errResult(err)
		}
		nextFeatures, err := featureSvc.NextFeatures(ctx)
		if err != nil {
			return errResult(err)
		}
		all := append(nextTasks, nextFeatures...)
		return textResult(strings.Join(all, "\n"))
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_block",
		Description: "Block a task with a reason. Returns next task IDs and next feature IDs after blocking.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args struct {
		TaskID string `json:"task_id" jsonschema:"required,the task ID"`
		Reason string `json:"reason" jsonschema:"required,the reason the task is blocked"`
	}) (*mcp.CallToolResult, any, error) {
		task, err := taskSvc.GetTask(ctx, args.TaskID)
		if err != nil {
			return errResult(err)
		}
		if err := taskSvc.BlockTask(ctx, args.TaskID, args.Reason); err != nil {
			return errResult(err)
		}
		nextTasks, err := taskSvc.NextTasks(ctx, task.FeatureID)
		if err != nil {
			return errResult(err)
		}
		nextFeatures, err := featureSvc.NextFeatures(ctx)
		if err != nil {
			return errResult(err)
		}
		all := append(nextTasks, nextFeatures...)
		return textResult(strings.Join(all, "\n"))
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_unblock",
		Description: "Unblock a task (increments retry counter)",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args taskIDArgs) (*mcp.CallToolResult, any, error) {
		if err := taskSvc.UnblockTask(ctx, args.TaskID); err != nil {
			return errResult(err)
		}
		return textResult("unblocked")
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_blocked",
		Description: "List all blocked tasks across all features",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		tasks, err := taskSvc.BlockedTasks(ctx)
		if err != nil {
			return errResult(err)
		}
		var b strings.Builder
		fmt.Fprintln(&b, "| ID | Title | Feature | Retries |")
		fmt.Fprintln(&b, "| --- | --- | --- | --- |")
		for _, t := range tasks {
			fmt.Fprintf(&b, "| %s | %s | %s | %d |\n", t.ID, t.Title, t.FeatureID, t.Retries)
		}
		return textResult(b.String())
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_update",
		Description: "Update the content (instructions) of a task",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args struct {
		TaskID  string `json:"task_id" jsonschema:"required,the task ID"`
		Content string `json:"content" jsonschema:"required,the new task content"`
	}) (*mcp.CallToolResult, any, error) {
		if err := taskSvc.UpdateTask(ctx, args.TaskID, args.Content); err != nil {
			return errResult(err)
		}
		return textResult("updated")
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_summarize",
		Description: "Store a completion summary for a task",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args struct {
		TaskID  string `json:"task_id" jsonschema:"required,the task ID"`
		Summary string `json:"summary" jsonschema:"required,the completion summary"`
	}) (*mcp.CallToolResult, any, error) {
		if err := taskSvc.SummarizeTask(ctx, args.TaskID, args.Summary); err != nil {
			return errResult(err)
		}
		return textResult("summarized")
	})

	type taskLinkArgs struct {
		ParentTaskID string `json:"parent_task_id" jsonschema:"required,parent task ID"`
		ChildTaskID  string `json:"child_task_id" jsonschema:"required,child task ID"`
	}
	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_link",
		Description: "Add a dependency between two tasks",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args taskLinkArgs) (*mcp.CallToolResult, any, error) {
		if err := taskSvc.LinkTask(ctx, args.ParentTaskID, args.ChildTaskID); err != nil {
			return errResult(err)
		}
		return textResult("linked")
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "task_unlink",
		Description: "Remove a dependency between two tasks",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args taskLinkArgs) (*mcp.CallToolResult, any, error) {
		if err := taskSvc.UnlinkTask(ctx, args.ParentTaskID, args.ChildTaskID); err != nil {
			return errResult(err)
		}
		return textResult("unlinked")
	})
}

// --- stats tools ---

func registerStatsTools(s *mcp.Server, featureSvc featuresvc.Service, taskSvc tasksvc.Service) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "stats",
		Description: "Show global status summary of all features and tasks",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		features, err := featureSvc.ListFeatures(ctx)
		if err != nil {
			return errResult(err)
		}

		fCounts := map[string]int{"pending": 0, "ready": 0, "blocked": 0, "done": 0}
		tCounts := map[string]int{"pending": 0, "blocked": 0, "done": 0}
		var readyIDs []string

		for _, f := range features {
			status, err := featureSvc.CheckFeature(ctx, f.ID)
			if err != nil {
				return errResult(err)
			}
			fCounts[status]++
			if status == "ready" {
				readyIDs = append(readyIDs, f.ID)
			}
			tasks, err := taskSvc.ListTasks(ctx, f.ID)
			if err != nil {
				return errResult(err)
			}
			for _, t := range tasks {
				tCounts[t.Status]++
			}
		}

		var b strings.Builder
		fmt.Fprintf(&b, "features: %d pending, %d ready, %d blocked, %d done\n",
			fCounts["pending"], fCounts["ready"], fCounts["blocked"], fCounts["done"])
		fmt.Fprintf(&b, "tasks: %d pending, %d blocked, %d done\n",
			tCounts["pending"], tCounts["blocked"], tCounts["done"])
		if len(readyIDs) > 0 {
			fmt.Fprintf(&b, "next: %s\n", strings.Join(readyIDs, " "))
		}
		return textResult(b.String())
	})
}
