package cli

import (
	"context"

	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	"github.com/spf13/cobra"
)

func newFeatureLinkCmd(svc featuresvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "link <parent-id> <child-id>",
		Short: "Link a parent feature to a child feature",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return svc.LinkFeature(context.Background(), args[0], args[1])
		},
	}
}
