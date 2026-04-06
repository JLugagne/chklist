package cli

import (
	"context"
	"fmt"

	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskDoneCmd(taskSvc tasksvc.Service, featureSvc featuresvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "done <taskID>",
		Short: "Mark a task as done",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			taskID := args[0]

			task, err := taskSvc.GetTask(ctx, taskID)
			if err != nil {
				return err
			}
			if err := taskSvc.DoneTask(ctx, taskID); err != nil {
				return err
			}

			w := cmd.OutOrStdout()

			// Print next pending tasks for this feature (same format as task next).
			nextTasks, err := taskSvc.NextTasks(ctx, task.FeatureID)
			if err != nil {
				return err
			}
			for _, id := range nextTasks {
				fmt.Fprintln(w, id)
			}

			// Print next ready features (same format as feature next).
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
