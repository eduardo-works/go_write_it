package main

import (
	"github.com/eduardo-works/go_writeit/pkg/pandoc"

	"github.com/spf13/cobra"
)

var masterCompileCmd = &cobra.Command{
	Use:   "compile <path>",
	Short: "Compile the master manuscript into an ODT document",
	Args:  cobra.ExactArgs(1),
	RunE:  runMasterCompile,
}

func init() {
	masterCmd.AddCommand(masterCompileCmd)
}

// runMasterCompile compiles the master manuscript into an ODT document.
func runMasterCompile(_ *cobra.Command, args []string) error {
	if err := openDatabase(args[0]); err != nil {
		return err
	}

	pdc, err := pandoc.New()
	if err != nil {
		return err
	}

	pdc.ProcessMaster()

	return nil
}
