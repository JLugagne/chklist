package cli

import (
	"context"
	"fmt"
	"strings"

	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	"github.com/spf13/cobra"
)

func newFeatureListCmd(svc featuresvc.Service) *cobra.Command {
	var contentFlag bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all features",
		RunE: func(cmd *cobra.Command, args []string) error {
			features, err := svc.ListFeatures(context.Background())
			if err != nil {
				return err
			}
			if contentFlag {
				fmt.Fprintln(cmd.OutOrStdout(), "| ID | Title | Description |")
				fmt.Fprintln(cmd.OutOrStdout(), "| --- | --- | --- |")
				for _, f := range features {
					fmt.Fprintf(cmd.OutOrStdout(), "| %s | %s | %s |\n", f.ID, f.Title, f.Description)
				}
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), "| ID | Title | Parent |")
				fmt.Fprintln(cmd.OutOrStdout(), "| --- | --- | --- |")
				for _, f := range features {
					fmt.Fprintf(cmd.OutOrStdout(), "| %s | %s | %s |\n", f.ID, f.Title, strings.Join(f.ParentIDs, ","))
				}
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&contentFlag, "content", false, "Show description instead of parent IDs")
	return cmd
}
