package cli

import (
	"context"

	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	"github.com/spf13/cobra"
)

func newFeatureUnlinkCmd(svc featuresvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "unlink <parent-id> <child-id>",
		Short: "Remove a parent link from a child feature",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return svc.UnlinkFeature(context.Background(), args[0], args[1])
		},
	}
}
