package main

import (
	"fmt"
	"os"

	"github.com/eduardo-works/go_writeit/pkg/config"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"

	"github.com/spf13/cobra"
)

var conf = loadConfig()

var writeItCmd = &cobra.Command{
	Use:           "WritΞIt",
	Short:         "A creative writing project manager",
	SilenceErrors: true,
	SilenceUsage:  true,
}

func init() {
	writeItCmd.PersistentFlags().BoolVarP(
		&terminal.Verbose,
		"verbose",
		"v",
		false,
		"Display detailed information",
	)
}

func main() {
	os.Exit(run())
}

func run() int {
	defer sqldb.Close()

	if err := writeItCmd.Execute(); err != nil {
		terminal.Error("%s", err.Error())
		return 1
	}

	return 0
}

// loadConfig loads the application configuration.
func loadConfig() config.Configuration {
	configuration, err := config.Load()
	if err != nil {
		terminal.Error("Failed to load configuration: %v", err)
		os.Exit(1)
	}

	return configuration
}

// exactArgs validates the number of positional arguments and includes
// the command usage in the error message when validation fails.
func exactArgs(count int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(count)(cmd, args); err != nil {
			return fmt.Errorf(
				"%w\n\nUsage: %s",
				err,
				cmd.UseLine(),
			)
		}

		return nil
	}
}
