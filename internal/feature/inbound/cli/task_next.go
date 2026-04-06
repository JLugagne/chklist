package cli

import (
	"context"
	"fmt"

	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskNextCmd(svc tasksvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "next <featID>",
		Short: "List IDs of pending tasks whose dependencies are all done",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ids, err := svc.NextTasks(context.Background(), args[0])
			if err != nil {
				return err
			}
			for _, id := range ids {
				fmt.Fprintln(cmd.OutOrStdout(), id)
			}
			return nil
		},
	}
}
