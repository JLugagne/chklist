package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskBlockCmd(taskSvc tasksvc.Service, featureSvc featuresvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "block <taskID>",
		Short: "Block a task with a reason from stdin",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			taskID := args[0]

			raw, err := io.ReadAll(cmd.InOrStdin())
			if err != nil {
				return err
			}
			reason := strings.TrimRight(string(raw), "\r\n ")

			task, err := taskSvc.GetTask(ctx, taskID)
			if err != nil {
				return err
			}
			if err := taskSvc.BlockTask(ctx, taskID, reason); err != nil {
				return err
			}

			w := cmd.OutOrStdout()

			nextTasks, err := taskSvc.NextTasks(ctx, task.FeatureID)
			if err != nil {
				return err
			}
			for _, id := range nextTasks {
				fmt.Fprintln(w, id)
			}

			nextFeatures, err := featureSvc.NextFeatures(ctx)
			if err != nil {
				return err
			}
			for _, id := range nextFeatures {
				fmt.Fprintln(w, id)
			}

			return nil
		},
	}
}
