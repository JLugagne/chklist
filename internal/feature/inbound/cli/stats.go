package cli

import (
	"context"
	"fmt"

	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newStatsCmd(featureSvc featuresvc.Service, taskSvc tasksvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "stats",
		Short: "Show global status summary",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			w := cmd.OutOrStdout()

			features, err := featureSvc.ListFeatures(ctx)
			if err != nil {
				return err
			}

			fCounts := map[string]int{"pending": 0, "ready": 0, "blocked": 0, "done": 0}
			tCounts := map[string]int{"pending": 0, "blocked": 0, "done": 0}
			var readyIDs []string

			for _, f := range features {
				status, err := featureSvc.CheckFeature(ctx, f.ID)
				if err != nil {
					return err
				}
				fCounts[status]++
				if status == "ready" {
					readyIDs = append(readyIDs, f.ID)
				}

				tasks, err := taskSvc.ListTasks(ctx, f.ID)
				if err != nil {
					return err
				}
				for _, t := range tasks {
					tCounts[t.Status]++
				}
			}

			fmt.Fprintf(w, "features: %d pending, %d ready, %d blocked, %d done\n",
				fCounts["pending"], fCounts["ready"], fCounts["blocked"], fCounts["done"])
			fmt.Fprintf(w, "tasks: %d pending, %d blocked, %d done\n",
				tCounts["pending"], tCounts["blocked"], tCounts["done"])
			if len(readyIDs) > 0 {
				fmt.Fprintf(w, "next:")
				for _, id := range readyIDs {
					fmt.Fprintf(w, " %s", id)
				}
				fmt.Fprintln(w)
			}
			return nil
		},
	}
}
