// Package cmd contains the CLI entry point for chklist.
// The actual command definitions live in internal/feature/inbound/cli.
// This package provides Execute() for the main entry point.
package cmd

import (
	"github.com/JLugagne/chklist/internal/feature"
)

// Execute runs the root cobra command.
func Execute() error {
	return feature.NewRootCmd().Execute()
}
