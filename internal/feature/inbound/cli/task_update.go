package cli

import (
	"context"
	"io"
	"strings"

	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskUpdateCmd(svc tasksvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "update <taskID>",
		Short: "Update task content from stdin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			raw, err := io.ReadAll(cmd.InOrStdin())
			if err != nil {
				return err
			}
			content := strings.TrimRight(string(raw), "\r\n ")
			return svc.UpdateTask(context.Background(), args[0], content)
		},
	}
}
