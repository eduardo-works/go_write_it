package pandoc

import (
	"embed"
	"os"

	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

const (
	Standalone Template = "odt/_standalone.odt"
	Chaptered  Template = "odt/_chaptered.odt"
	Parted     Template = "odt/_parted.odt"
)

//go:embed odt/*.odt
var templates embed.FS

// prepareTemplate prepares the ODT template for the project type.
func (p *Pandoc) prepareTemplate() {
	p.Template = ""

	var template Template

	switch {
	case p.Project.ProjectType.IsStandalone():
		template = Standalone
	case p.Project.ProjectType.IsChaptered():
		template = Chaptered
	case p.Project.ProjectType.IsParted():
		template = Parted
	default:
		terminal.Warning("Invalid project type. Using default formatting.")
		return
	}

	path, err := prepareTemplate(template)
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Warning("Could not prepare the template. Using default formatting.")
		return
	}

	p.Template = path
}

// prepareTemplate creates a temporary ODT reference document.
func prepareTemplate(template Template) (string, error) {
	content, err := templates.ReadFile(string(template))
	if err != nil {
		return "", err
	}

	file, err := os.CreateTemp("", "writeit-template-*.odt")
	if err != nil {
		return "", err
	}

	if _, err := file.Write(content); err != nil {
		file.Close()
		os.Remove(file.Name())
		return "", err
	}

	if err := file.Close(); err != nil {
		os.Remove(file.Name())
		return "", err
	}

	return file.Name(), nil
}
