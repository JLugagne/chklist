package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	featuresvc "github.com/JLugagne/chklist/internal/feature/domain/services/feature"
	"github.com/spf13/cobra"
)

func newFeatureCreateCmd(svc featuresvc.Service) *cobra.Command {
	return &cobra.Command{
		Use:   "create <title>",
		Short: "Create a new feature",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			title := args[0]
			var description string
			stat, _ := os.Stdin.Stat()
			if (stat.Mode() & os.ModeCharDevice) != 0 {
				description = ""
			} else {
				raw, err := io.ReadAll(cmd.InOrStdin())
				if err != nil {
					return err
				}
				description = strings.TrimRight(string(raw), "\r\n ")
			}
			f, err := svc.CreateFeature(context.Background(), title, description, nil)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), f.ID)
			return nil
		},
	}
}
