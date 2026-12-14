package main

import (
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/operations/mscreate"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"

	"github.com/spf13/cobra"
)

var manuscriptCreateCmd = &cobra.Command{
	Use:   "create <path> [title]",
	Short: "Create a new manuscript",
	Args:  cobra.RangeArgs(1, 2),
	RunE:  runManuscriptCreate,
}

func init() {
	manuscriptCmd.AddCommand(manuscriptCreateCmd)
}

func runManuscriptCreate(_ *cobra.Command, args []string) error {
	path := args[0]
	title := ""

	if len(args) == 2 {
		title = args[1]
	}

	sqldb.Connect(path)

	if err := mscreate.Add(path, title); err != nil {
		return err
	}

	if mscreate.Process() == 0 {
		return errs.ErrOpMsCreateFailure
	}

	return nil
}
