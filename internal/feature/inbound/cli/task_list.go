package cli

import (
	"context"
	"fmt"
	"strings"

	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskListCmd(svc tasksvc.Service) *cobra.Command {
	var statusFilter string

	cmd := &cobra.Command{
		Use:   "list <featID>",
		Short: "List tasks for a feature",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			featID := args[0]
			tasks, err := svc.ListTasks(context.Background(), featID)
			if err != nil {
				return err
			}

			// Parse status filter
			var allowed map[string]bool
			if statusFilter != "" {
				allowed = make(map[string]bool)
				for part := range strings.SplitSeq(statusFilter, ",") {
					allowed[strings.TrimSpace(part)] = true
				}
			}

			w := cmd.OutOrStdout()
			fmt.Fprintln(w, "| ID | Title | Status | Retries |")
			fmt.Fprintln(w, "| --- | --- | --- | --- |")
			for _, t := range tasks {
				if allowed != nil && !allowed[t.Status] {
					continue
				}
				status := t.Status
				if t.Status == "blocked" && t.BlockReason != "" {
					status = fmt.Sprintf("blocked (reason: %s)", t.BlockReason)
				}
				fmt.Fprintf(w, "| %s | %s | %s | %d |\n", t.ID, t.Title, status, t.Retries)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&statusFilter, "status", "", "Filter by status (comma-separated: pending,running,blocked,done)")
	return cmd
}
