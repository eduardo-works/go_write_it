package main

import (
	"github.com/eduardo-works/go_writeit/pkg/operations/reference"
	"github.com/spf13/cobra"
)

var referenceCmd = &cobra.Command{
	Use:   "reference",
	Short: "Display the WriteIt formatting reference",
	Args:  cobra.NoArgs,
	Run:   runReference,
}

func init() {
	writeItCmd.AddCommand(referenceCmd)
}

// runReference displays the WriteIt formatting reference.
func runReference(_ *cobra.Command, _ []string) {
	reference.Process()
}
