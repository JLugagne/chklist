package cli

import (
	"context"

	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskUnlinkCmd(svc tasksvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "unlink <parentTaskID> <childTaskID>",
		Short: "Remove a task dependency",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return svc.UnlinkTask(context.Background(), args[0], args[1])
		},
	}
}
