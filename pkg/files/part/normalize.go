package part

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Normalize normalizes an existing part file.
func Normalize(path string) error {
	folder := filepath.Dir(path)

	part, err := resolver.ParsePart(folder)
	if err != nil {
		return errs.ErrNormalizer
	}

	if part == 0 {
		terminal.Warning("Invalid part folder: %q", folder)
		return errs.ErrNormalizer
	}

	newPath := generateFilePath(folder, part)
	if newPath == filepath.Clean(path) {
		return nil
	}

	content, err := files.ReadFile(path)
	if err != nil {
		return errs.ErrNormalizer
	}

	p := ParseContent(content)
	p.Folder = folder
	p.Part = part

	if err := Write(p); err != nil {
		return errs.ErrNormalizer
	}

	if err := files.RemoveFile(path); err != nil {
		return errs.ErrNormalizer
	}

	return nil
}

// ParseContent extracts the title and metadata from part file content.
func ParseContent(content string) ctypes.Part {
	var p ctypes.Part

	var currentTag string
	var lines []string

	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)

		if currentTag != "" {
			if trimmed == Tag {
				setTagValue(
					&p,
					currentTag,
					strings.TrimSpace(strings.Join(lines, "\n")),
				)

				currentTag = ""
				lines = nil

				continue
			}

			lines = append(lines, line)

			continue
		}

		if p.Title == "" && strings.HasPrefix(trimmed, "# ") {
			p.Title = strings.TrimSpace(strings.TrimPrefix(trimmed, "# "))
			continue
		}

		currentTag = resolveTag(trimmed)
	}

	return p
}

func resolveTag(line string) string {
	tags := []string{
		TagName,
		TagEpigraph,
		TagEpigraphAuthor,
	}

	for _, tag := range tags {
		if line == fmt.Sprintf(TagFormat, Tag, tag) {
			return tag
		}
	}

	return ""
}

func setTagValue(p *ctypes.Part, tag, value string) {
	switch tag {
	case TagName:
		p.Name = value
	case TagEpigraph:
		p.Epigraph = value
	case TagEpigraphAuthor:
		p.EpigraphAuthor = value
	}
}
