// Package cli contains the cobra CLI command definitions for chklist.
// CLI handlers depend on service interfaces, not concrete implementations.
package cli

import (
	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

// NewRootCmd creates and returns the fully wired root cobra command.
// The provided service factories are called lazily by each subcommand.
func NewRootCmd(featureSvc featuresvc.Service, taskSvc tasksvc.Service) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:          "chklist",
		Short:        "A checklist tool for managing features and tasks",
		SilenceUsage: true,
	}

	featureCmd := newFeatureCmd(featureSvc, taskSvc)
	taskCmd := newTaskCmd(featureSvc, taskSvc)
	statsCmd := newStatsCmd(featureSvc, taskSvc)

	rootCmd.AddCommand(featureCmd)
	rootCmd.AddCommand(taskCmd)
	rootCmd.AddCommand(statsCmd)

	return rootCmd
}
