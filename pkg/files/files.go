package files

import (
	"os"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// ReadFile reads and trims the content of a file.
func ReadFile(file string) (string, error) {
	if err := ensure.IsFile(&file); err != nil {
		return "", errs.ErrFileRead
	}

	data, err := os.ReadFile(file)
	if err != nil {
		terminal.Warning("Could not read the file %q: %v", file, err)
		return "", errs.ErrFileRead
	}

	return strings.TrimSpace(string(data)), nil
}

// WriteFileUnimportant creates a file without interrupting
// execution if the operation fails.
func WriteFileUnimportant(file, content string) {
	_ = WriteFile(file, content)
}

// WriteFile creates a new file without replacing an existing file.
func WriteFile(file, content string) error {
	if err := ensure.ParentExists(&file); err != nil {
		return errs.ErrFileWrite
	}

	if err := ensure.NotExists(&file); err != nil {
		return errs.ErrFileWrite
	}

	return writeFile(
		file,
		content,
		os.O_CREATE|os.O_EXCL|os.O_WRONLY,
	)
}

// OverwriteFile writes content to a file, creating it if necessary
// or replacing its existing content.
func OverwriteFile(file, content string) error {
	if err := ensure.ParentExists(&file); err != nil {
		return errs.ErrFileWrite
	}

	return writeFile(
		file,
		content,
		os.O_CREATE|os.O_TRUNC|os.O_WRONLY,
	)
}

// RemoveFile removes an existing file.
func RemoveFile(file string) error {
	if err := ensure.IsFile(&file); err != nil {
		return errs.ErrFileRemove
	}

	if err := os.Remove(file); err != nil {
		terminal.Warning("Could not remove the file %q: %v", file, err)
		return errs.ErrFileRemove
	}

	terminal.Info("File removed %q", file)

	return nil
}

// writeFile writes content using the provided file opening flags.
func writeFile(file, content string, flags int) error {
	f, err := os.OpenFile(
		file,
		flags,
		0644,
	)
	if err != nil {
		terminal.Warning("Could not open the file %q: %v", file, err)
		return errs.ErrFileWrite
	}

	if _, err := f.WriteString(content); err != nil {
		_ = f.Close()
		terminal.Warning("File not written %q: %v", file, err)
		return errs.ErrFileWrite
	}

	if err := f.Close(); err != nil {
		terminal.Warning("File not closed %q: %v", file, err)
		return errs.ErrFileWrite
	}

	terminal.Info("File written %q", file)

	return nil
}

// ReadTitle reads the mandatory level-one Markdown heading
// from the first non-empty line of a file.
func ReadTitle(file string) (string, error) {
	content, err := ReadFile(file)
	if err != nil {
		return "", err
	}

	line, _, _ := strings.Cut(content, "\n")

	title, found := strings.CutPrefix(line, "# ")
	title = strings.TrimSpace(title)

	if !found || title == "" {
		terminal.Warning("Missing or invalid title in file %q", file)
		return "", errs.ErrFileRead
	}

	return title, nil
}
