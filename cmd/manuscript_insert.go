package main

import (
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/operations/msinsert"

	"github.com/spf13/cobra"
)

var manuscriptInsertFirst bool

var manuscriptInsertCmd = &cobra.Command{
	Use:   "insert <path> <title>",
	Short: "Insert a new manuscript after an existing manuscript or at the beginning of its context",
	Args:  cobra.ExactArgs(2),
	RunE:  runManuscriptInsert,
}

func init() {
	manuscriptInsertCmd.Flags().BoolVar(
		&manuscriptInsertFirst,
		"first",
		false,
		"Insert the manuscript at the beginning of the context",
	)

	manuscriptCmd.AddCommand(manuscriptInsertCmd)
}

// runManuscriptInsert registers and processes a manuscript insertion operation.
func runManuscriptInsert(_ *cobra.Command, args []string) error {
	path := args[0]
	title := args[1]

	if err := openDatabase(path); err != nil {
		return err
	}

	if err := msinsert.Add(
		path,
		title,
		manuscriptInsertFirst,
	); err != nil {
		return err
	}

	if msinsert.Process() > 0 {
		return errs.ErrOpMsInsertFailure
	}

	return nil
}
