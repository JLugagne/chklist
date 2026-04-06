package cli

import (
	"context"

	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskUnblockCmd(svc tasksvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "unblock <taskID>",
		Short: "Unblock a task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return svc.UnblockTask(context.Background(), args[0])
		},
	}
}
