package main

import "github.com/spf13/cobra"

var projectCmd = &cobra.Command{
	Use:   "project",
	Short: "Manage Creative writing projects",
}

func init() {
	writeItCmd.AddCommand(projectCmd)
}
