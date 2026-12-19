package main

import (
	"github.com/eduardo-works/go_writeit/pkg/operations/msdelete"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"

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

func runManuscriptDelete(_ *cobra.Command, args []string) error {
	path := args[0]

	sqldb.Connect(path)

	return msdelete.Delete(path)
}
