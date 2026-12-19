package main

import (
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/operations/msversion"

	"github.com/spf13/cobra"
)

var manuscriptVersionCmd = &cobra.Command{
	Use:   "version <path> [title]",
	Short: "Create a new version of an existing manuscript",
	Args:  cobra.RangeArgs(1, 2),
	RunE:  runManuscriptVersion,
}

func init() {
	manuscriptCmd.AddCommand(manuscriptVersionCmd)
}

// runManuscriptVersion registers and processes a manuscript version operation.
func runManuscriptVersion(_ *cobra.Command, args []string) error {
	path := args[0]
	title := ""

	if len(args) == 2 {
		title = args[1]
	}

	if err := openDatabase(path); err != nil {
		return err
	}

	if err := msversion.Add(path, title); err != nil {
		return err
	}

	if msversion.Process() == 0 {
		return errs.ErrOpMsVersionFailure
	}

	return nil
}
