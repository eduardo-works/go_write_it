package main

import (
	"github.com/eduardo-works/go_writeit/pkg/image"

	"github.com/spf13/cobra"
)

var imageConvertCmd = &cobra.Command{
	Use:   "convert <path> <source>",
	Short: "Convert an image to JPEG or PNG",
	Args:  exactArgs(2),
	RunE:  runImageConvert,
}

func init() {
	imageCmd.AddCommand(imageConvertCmd)
}

// runImageConvert converts an image and saves it in the
// project's metadata folder.
func runImageConvert(_ *cobra.Command, args []string) error {
	path := args[0]
	source := args[1]

	if err := openDatabase(path); err != nil {
		return err
	}

	return image.Convert(source)
}
