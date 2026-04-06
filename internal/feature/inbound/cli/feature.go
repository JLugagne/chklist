package cli

import (
	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	tasksvc "github.com/JLugagne/chklist/internal/feature/domain/services/task"
	"github.com/spf13/cobra"
)

func newFeatureCmd(featureSvc featuresvc.Service, taskSvc tasksvc.Service) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "feature",
		Short: "Manage features",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(newFeatureCreateCmd(featureSvc))
	cmd.AddCommand(newFeatureListCmd(featureSvc))
	cmd.AddCommand(newFeatureDeleteCmd(featureSvc))
	cmd.AddCommand(newFeatureLinkCmd(featureSvc))
	cmd.AddCommand(newFeatureUnlinkCmd(featureSvc))
	cmd.AddCommand(newFeatureCheckCmd(featureSvc))
	cmd.AddCommand(newFeatureNextCmd(featureSvc))
	cmd.AddCommand(newFeatureShowCmd(featureSvc, taskSvc))

	return cmd
}
