// Package feature provides the wiring function that assembles the hexagonal
// architecture layers and returns a ready-to-run cobra root command.
package feature

import (
	"context"
	"fmt"
	"time"

	"github.com/JLugagne/chklist/internal/feature/app"
	"github.com/JLugagne/chklist/internal/feature/inbound/cli"
	mcpinbound "github.com/JLugagne/chklist/internal/feature/inbound/mcp"
	bboltrepo "github.com/JLugagne/chklist/internal/feature/outbound/bbolt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
	bbolt "go.etcd.io/bbolt"
)

// NewRootCmd creates the fully wired root cobra command.
// It opens the bbolt database in PersistentPreRunE and passes a lazy
// service holder to the CLI commands so they can access the service after init.
// When --mcp is passed with no subcommand, it starts an MCP stdio server.
func NewRootCmd() *cobra.Command {
	var db *bbolt.DB
	var mcpMode bool
	holder := &cli.ServiceHolder{}

	rootCmd := cli.NewRootCmd(holder, holder)

	rootCmd.PersistentFlags().BoolVar(&mcpMode, "mcp", false, "Run as an MCP stdio server")

	// PersistentPreRunE runs before every command including the root RunE below.
	// It opens the DB once and wires the service into the holder.
	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		chklistCfg := app.LoadChklistConfig(".chklist")
		var err error
		db, err = bboltrepo.Open(".chklist/tasks.db", time.Duration(chklistCfg.DBTimeout)*time.Second)
		if err != nil {
			return fmt.Errorf("open database: %w", err)
		}
		svc := app.New(app.Config{
			Features:   bboltrepo.NewFeatureRepo(db),
			Tasks:      bboltrepo.NewTaskRepo(db),
			MaxRetries: chklistCfg.MaxRetries,
		})
		holder.SetFeatureService(svc)
		holder.SetTaskService(svc)
		return nil
	}

	rootCmd.PersistentPostRun = func(cmd *cobra.Command, args []string) {
		if db != nil {
			db.Close()
		}
	}

	// RunE handles the root command (no subcommand).
	// --mcp starts the MCP stdio server using the DB already opened by PersistentPreRunE.
	// Without --mcp it shows help.
	rootCmd.RunE = func(cmd *cobra.Command, args []string) error {
		if !mcpMode {
			return cmd.Help()
		}
		// DB is already open and holder is wired by PersistentPreRunE.
		srv := mcpinbound.NewServer(holder, holder)
		return srv.Run(context.Background(), &mcp.StdioTransport{})
	}

	return rootCmd
}
