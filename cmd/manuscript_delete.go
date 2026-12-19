package main

import (
	"github.com/eduardo-works/go_writeit/pkg/operations/msdelete"

	"github.com/spf13/cobra"
)

var manuscriptDeleteCmd = &cobra.Command{
	Use:   "delete <path>",
	Short: "Delete the last manuscript in a context",
	Args:  exactArgs(1),
	RunE:  runManuscriptDelete,
}

func init() {
	manuscriptCmd.AddCommand(manuscriptDeleteCmd)
}

// runManuscriptDelete deletes the last manuscript in a context.
func runManuscriptDelete(_ *cobra.Command, args []string) error {
	path := args[0]

	if err := openDatabase(path); err != nil {
		return err
	}

	return msdelete.Delete(path)
}
