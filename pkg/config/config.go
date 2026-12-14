package config

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/files"
)

const ConfigFile = "~/.writeitrc"

// Load loads the application configuration or creates an empty
// configuration if the configuration file does not exist.
func Load() (Configuration, error) {
	var configuration Configuration

	path, err := resolvePath()
	if err != nil {
		return configuration, err
	}

	_, err = os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return configuration, configuration.Save()
	}

	if err != nil {
		return configuration, err
	}

	content, err := files.ReadFile(path)
	if err != nil {
		return configuration, err
	}

	err = json.Unmarshal([]byte(content), &configuration)

	return configuration, err
}

// Save persists the application configuration.
func (c Configuration) Save() error {
	path, err := resolvePath()
	if err != nil {
		return err
	}

	content, err := json.MarshalIndent(
		c,
		"",
		"    ",
	)
	if err != nil {
		return err
	}

	return files.OverwriteFile(path, string(content))
}

// resolvePath resolves the configuration file path.
func resolvePath() (string, error) {
	path := ConfigFile

	if err := ensure.ParentExists(&path); err != nil {
		return "", err
	}

	return path, nil
}
