package cli

import (
	"context"
	"io"
	"strings"

	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskSummarizeCmd(svc tasksvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "summarize <taskID>",
		Short: "Store a completion summary for a task (reads from stdin)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			raw, err := io.ReadAll(cmd.InOrStdin())
			if err != nil {
				return err
			}
			summary := strings.TrimRight(string(raw), "\r\n ")
			return svc.SummarizeTask(context.Background(), args[0], summary)
		},
	}
}
