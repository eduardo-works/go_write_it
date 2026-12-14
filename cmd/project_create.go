package main

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/scaffold"

	"github.com/spf13/cobra"
)

var createProject ctypes.Project

var projectCreateCmd = &cobra.Command{
	Use:   "create <path> <title>",
	Short: "Create a new writing project",
	Args:  exactArgs(2),
	RunE:  runProjectCreate,
}

func init() {
	projectCmd.AddCommand(projectCreateCmd)

	flags := projectCreateCmd.Flags()

	flags.StringVarP(
		&createProject.Author,
		"author",
		"a",
		conf.AuthorName,
		"Author name",
	)

	flags.StringVarP(
		&createProject.Email,
		"email",
		"e",
		conf.AuthorEmail,
		"Author email",
	)

	flags.StringVarP(
		&createProject.Phone,
		"phone",
		"p",
		conf.AuthorPhone,
		"Author phone",
	)

	flags.StringVarP(
		(*string)(&createProject.ProjectType),
		"type",
		"t",
		string(ctypes.PTStandalone),
		"Project type: standalone, chaptered or parted",
	)

	flags.IntVarP(
		&createProject.Parts,
		"parts",
		"n",
		0,
		"Number of project parts",
	)
}

func runProjectCreate(_ *cobra.Command, args []string) error {
	createProject.RootFolder = ctypes.RootFolder(args[0])
	createProject.Title = args[1]

	return scaffold.Scaffold(&createProject)
}
