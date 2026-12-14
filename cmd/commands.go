package main

import "github.com/spf13/cobra"

var projectCmd = &cobra.Command{
	Use:   "project",
	Short: "Manage Creative writing projects",
}

var manuscriptCmd = &cobra.Command{
	Use:   "manuscript",
	Short: "Manage project manuscripts",
}

func init() {
	writeItCmd.AddCommand(projectCmd)
	writeItCmd.AddCommand(manuscriptCmd)
}
