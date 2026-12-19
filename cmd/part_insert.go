package main

import (
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/operations/painsert"

	"github.com/spf13/cobra"
)

var partInsertCmd = &cobra.Command{
	Use:   "insert <path>",
	Short: "Insert a new part or split an existing part",
	Args:  exactArgs(1),
	RunE:  runPartInsert,
}

func init() {
	partCmd.AddCommand(partInsertCmd)
}

// runPartInsert registers and processes a part insertion operation.
func runPartInsert(_ *cobra.Command, args []string) error {
	path := args[0]

	if err := openDatabase(path); err != nil {
		return err
	}

	if err := painsert.Add(path); err != nil {
		return err
	}

	if painsert.Process() > 0 {
		return errs.ErrOpPAInsertFailure
	}

	return nil
}
