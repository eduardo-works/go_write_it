package main

import (
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/operations/painsert"

	"github.com/spf13/cobra"
)

var partInsertProcessCmd = &cobra.Command{
	Use:   "insert-process <path>",
	Short: "Process pending part insertion operations",
	Args:  exactArgs(1),
	RunE:  runPartInsertProcess,
}

func init() {
	partCmd.AddCommand(partInsertProcessCmd)
}

// runPartInsertProcess processes pending part insertion operations.
func runPartInsertProcess(_ *cobra.Command, args []string) error {
	if err := openDatabase(args[0]); err != nil {
		return err
	}

	if painsert.Process() > 0 {
		return errs.ErrOpPAInsertFailure
	}

	return nil
}
