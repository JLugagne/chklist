package cli

import (
	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newTaskCmd(featureSvc featuresvc.Service, taskSvc tasksvc.Service) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "task",
		Short: "Manage tasks",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(newTaskCreateCmd(taskSvc))
	cmd.AddCommand(newTaskListCmd(taskSvc))
	cmd.AddCommand(newTaskDeleteCmd(taskSvc))
	cmd.AddCommand(newTaskBlockCmd(taskSvc, featureSvc))
	cmd.AddCommand(newTaskDoneCmd(taskSvc, featureSvc))
	cmd.AddCommand(newTaskUnblockCmd(taskSvc))
	cmd.AddCommand(newTaskInspectCmd(taskSvc))
	cmd.AddCommand(newTaskSummarizeCmd(taskSvc))
	cmd.AddCommand(newTaskLinkCmd(taskSvc))
	cmd.AddCommand(newTaskUnlinkCmd(taskSvc))
	cmd.AddCommand(newTaskNextCmd(taskSvc))
	cmd.AddCommand(newTaskStartCmd(taskSvc))
	cmd.AddCommand(newTaskBlockedCmd(taskSvc))
	cmd.AddCommand(newTaskUpdateCmd(taskSvc))

	return cmd
}
