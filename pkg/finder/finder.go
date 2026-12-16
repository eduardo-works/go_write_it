package finder

import (
	"os"
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

func FindFiles(folder string) []string {
	entries, err := os.ReadDir(folder)
	if err != nil {
		terminal.Warning("Could not read folder %q: %v", folder, err)
		return nil
	}

	var files []string

	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}

		if filepath.Ext(entry.Name()) != ".md" {
			continue
		}

		files = append(files, filepath.Join(folder, entry.Name()))
	}

	return files
}
