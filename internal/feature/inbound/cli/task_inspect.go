package cli

import (
	"context"
	"fmt"
	"strings"

	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskInspectCmd(svc tasksvc.Service) *cobra.Command {
	var withDeps bool

	cmd := &cobra.Command{
		Use:   "inspect <taskID>",
		Short: "Show full task details including content and summary",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			task, err := svc.GetTask(ctx, args[0])
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			fmt.Fprintf(w, "# %s\n\n", task.Title)
			fmt.Fprintf(w, "**ID:** %s\n", task.ID)
			fmt.Fprintf(w, "**Feature:** %s\n", task.FeatureID)
			fmt.Fprintf(w, "**Status:** %s\n", task.Status)
			fmt.Fprintf(w, "**Retries:** %d\n", task.Retries)
			if len(task.DependsOn) > 0 {
				fmt.Fprintf(w, "**Depends On:** %s\n", strings.Join(task.DependsOn, ", "))
			}
			if task.BlockReason != "" {
				fmt.Fprintf(w, "**Block Reason:** %s\n", task.BlockReason)
			}
			if task.Content != "" {
				fmt.Fprintf(w, "\n## Content\n\n%s\n", task.Content)
			}
			if task.Summary != "" {
				fmt.Fprintf(w, "\n## Summary\n\n%s\n", task.Summary)
			}

			if withDeps && len(task.DependsOn) > 0 {
				fmt.Fprintf(w, "\n## Dependency Summaries\n\n")
				for _, depID := range task.DependsOn {
					dep, err := svc.GetTask(ctx, depID)
					if err != nil {
						fmt.Fprintf(w, "### %s — error: %v\n\n", depID, err)
						continue
					}
					if dep.Status != "done" {
						continue
					}
					fmt.Fprintf(w, "### %s (%s) — done\n\n", dep.Title, dep.ID)
					if dep.Summary != "" {
						fmt.Fprintf(w, "%s\n\n", dep.Summary)
					} else {
						fmt.Fprintf(w, "(no summary)\n\n")
					}
				}
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&withDeps, "with-deps", false, "Include summaries of done dependencies")
	return cmd
}
