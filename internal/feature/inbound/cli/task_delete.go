package cli

import (
	"context"

	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskDeleteCmd(svc tasksvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "delete <taskID>",
		Short: "Delete a task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return svc.DeleteTask(context.Background(), args[0])
		},
	}
}
