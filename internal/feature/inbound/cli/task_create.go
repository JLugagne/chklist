package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskCreateCmd(svc tasksvc.Service) *cobra.Command {
	var dependsOn string

	cmd := &cobra.Command{
		Use:   "create <featID> <title>",
		Short: "Create a new task under a feature",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			featID := args[0]
			title := args[1]
			var content string
			stat, _ := os.Stdin.Stat()
			if (stat.Mode() & os.ModeCharDevice) == 0 {
				raw, err := io.ReadAll(cmd.InOrStdin())
				if err != nil {
					return err
				}
				content = strings.TrimRight(string(raw), "\r\n ")
			}
			var deps []string
			if dependsOn != "" {
				for part := range strings.SplitSeq(dependsOn, ",") {
					if s := strings.TrimSpace(part); s != "" {
						deps = append(deps, s)
					}
				}
			}
			task, err := svc.CreateTask(context.Background(), featID, title, content, deps)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), task.ID)
			return nil
		},
	}

	cmd.Flags().StringVar(&dependsOn, "depends-on", "", "Comma-separated task IDs this task depends on")
	return cmd
}
