package cli

import (
	"context"

	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskLinkCmd(svc tasksvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "link <parentTaskID> <childTaskID>",
		Short: "Set a task dependency -- child depends on parent",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return svc.LinkTask(context.Background(), args[0], args[1])
		},
	}
}
