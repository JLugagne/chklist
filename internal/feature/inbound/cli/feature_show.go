package cli

import (
	"context"
	"fmt"
	"strings"

	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newFeatureShowCmd(featureSvc featuresvc.Service, taskSvc tasksvc.Service) *cobra.Command {
	var withTasks bool

	cmd := &cobra.Command{
		Use:   "show <id>",
		Short: "Show full feature details including description",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			f, err := featureSvc.GetFeature(ctx, args[0])
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			status, err := featureSvc.CheckFeature(ctx, f.ID)
			if err != nil {
				return err
			}
			fmt.Fprintf(w, "# %s\n\n", f.Title)
			fmt.Fprintf(w, "**ID:** %s\n", f.ID)
			fmt.Fprintf(w, "**Status:** %s\n", status)
			if len(f.ParentIDs) > 0 {
				fmt.Fprintf(w, "**Parents:** %s\n", strings.Join(f.ParentIDs, ", "))
			}
			if f.Description != "" {
				fmt.Fprintf(w, "\n## Description\n\n%s\n", f.Description)
			}

			if withTasks {
				tasks, err := taskSvc.ListTasks(ctx, f.ID)
				if err != nil {
					return err
				}
				fmt.Fprintf(w, "\n## Tasks\n\n")
				fmt.Fprintln(w, "| ID | Title | Status | Retries |")
				fmt.Fprintln(w, "| --- | --- | --- | --- |")
				for _, t := range tasks {
					s := t.Status
					if t.Status == "blocked" && t.BlockReason != "" {
						s = fmt.Sprintf("blocked (reason: %s)", t.BlockReason)
					}
					fmt.Fprintf(w, "| %s | %s | %s | %d |\n", t.ID, t.Title, s, t.Retries)
				}
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&withTasks, "tasks", false, "Include task list in output")
	return cmd
}
