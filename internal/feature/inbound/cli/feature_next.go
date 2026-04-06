package cli

import (
	"context"
	"fmt"

	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	"github.com/spf13/cobra"
)

func newFeatureNextCmd(svc featuresvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "next",
		Short: "List IDs of all ready features",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ids, err := svc.NextFeatures(context.Background())
			if err != nil {
				return err
			}
			for _, id := range ids {
				fmt.Fprintln(cmd.OutOrStdout(), id)
			}
			return nil
		},
	}
}
