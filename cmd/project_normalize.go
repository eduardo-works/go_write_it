package main

import (
	"github.com/eduardo-works/go_writeit/pkg/normalizer"
	"github.com/eduardo-works/go_writeit/pkg/resolver"

	"github.com/spf13/cobra"
)

var projectNormalizeCmd = &cobra.Command{
	Use:   "normalize <path>",
	Short: "Normalize project part and manuscript filenames",
	Args:  exactArgs(1),
	RunE:  runProjectNormalize,
}

func init() {
	projectCmd.AddCommand(projectNormalizeCmd)
}

// runProjectNormalize normalizes project part and manuscript filenames.
func runProjectNormalize(_ *cobra.Command, args []string) error {
	if err := openDatabase(args[0]); err != nil {
		return err
	}

	p, err := resolver.Project()
	if err != nil {
		return err
	}

	return normalizer.Normalize(*p)
}
