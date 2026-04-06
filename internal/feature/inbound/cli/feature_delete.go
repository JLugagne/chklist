package cli

import (
	"context"

	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	"github.com/spf13/cobra"
)

func newFeatureDeleteCmd(svc featuresvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a feature and its tasks",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return svc.DeleteFeature(context.Background(), args[0])
		},
	}
}
