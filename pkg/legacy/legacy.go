package legacy

import (
	"encoding/json"
	"os"
	"time"

	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/snapshot"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Process imports historical metadata from a legacy project file.
func Process(path string) error {
	createdAt, toProcess, err := readJSON(path)
	if err != nil {
		return errs.ErrLegacy
	}

	updateProject(createdAt)

	if len(toProcess) > 0 {
		manuscripts, err := parseFiles(toProcess)
		if err != nil {
			terminal.Debug("%v", err)
			terminal.Warning("Could not resolve legacy manuscripts.")
		} else {
			updateFiles(manuscripts)
		}
	}

	snapshot.Freeze()

	return nil
}

// readJSON loads and validates historical project and manuscript dates.
func readJSON(path string) (string, map[string]string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Could not read legacy project file.")
		return "", nil, errs.ErrLegacy
	}

	var data struct {
		CreatedAt string            `json:"created_at"`
		Files     map[string]string `json:"files"`
	}

	if err := json.Unmarshal(content, &data); err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Could not parse legacy project file.")
		return "", nil, errs.ErrLegacy
	}

	if _, err := time.Parse(time.DateOnly, data.CreatedAt); err != nil {
		terminal.Warning("Invalid project creation date.")
		data.CreatedAt = ""
	}

	for path, date := range data.Files {
		if _, err := time.Parse(time.DateOnly, date); err != nil {
			terminal.Warning("Invalid date for manuscript: %q", path)
			delete(data.Files, path)
		}
	}

	if data.CreatedAt == "" && len(data.Files) == 0 {
		terminal.Warning("No valid historical dates found.")
		return "", nil, errs.ErrLegacy
	}

	return data.CreatedAt, data.Files, nil
}
