package main

import (
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/operations/painsert"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"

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

func runPartInsertProcess(_ *cobra.Command, args []string) error {
	sqldb.Connect(args[0])

	if painsert.Process() > 0 {
		return errs.ErrOpPAInsertFailure
	}

	return nil
}
