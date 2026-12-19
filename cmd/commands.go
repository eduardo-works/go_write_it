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

var partCmd = &cobra.Command{
	Use:   "part",
	Short: "Manage parts",
}

var masterCmd = &cobra.Command{
	Use:   "master",
	Short: "Manage the master manuscript",
}

func init() {
	writeItCmd.AddCommand(projectCmd)
	writeItCmd.AddCommand(manuscriptCmd)
	writeItCmd.AddCommand(partCmd)
	writeItCmd.AddCommand(masterCmd)
}
