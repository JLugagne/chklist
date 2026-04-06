package cli

import (
	"context"
	"fmt"

	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskBlockedCmd(svc tasksvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "blocked",
		Short: "List all blocked tasks",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			tasks, err := svc.BlockedTasks(context.Background())
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			fmt.Fprintln(w, "| ID | Title | Feature | Retries |")
			fmt.Fprintln(w, "| --- | --- | --- | --- |")
			for _, t := range tasks {
				fmt.Fprintf(w, "| %s | %s | %s | %d |\n", t.ID, t.Title, t.FeatureID, t.Retries)
			}
			return nil
		},
	}
}
