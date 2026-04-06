package cli

import (
	"context"
	"fmt"

	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	"github.com/spf13/cobra"
)

func newFeatureCheckCmd(svc featuresvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "check <id>",
		Short: "Show computed status of a feature",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			status, err := svc.CheckFeature(context.Background(), args[0])
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), status)
			return nil
		},
	}
}
