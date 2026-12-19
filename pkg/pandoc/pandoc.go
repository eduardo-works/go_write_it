package pandoc

import (
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/layout"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// New creates a Pandoc instance for the current project.
func New() (*Pandoc, error) {
	path, err := exec.LookPath("pandoc")
	if err != nil {
		terminal.Error("Pandoc is not installed or is not available in PATH.")
		return nil, errs.ErrPandoc
	}

	p, err := sqldb.GetProject()
	if err != nil {
		terminal.Error("Could not locate project.")
		return nil, errs.ErrPandoc
	}

	pdc := Pandoc{
		Path:    path,
		Project: p,
		Options: []string{
			"markdown",
			"-auto_identifiers",
			"-hard_line_breaks",
		},
	}

	pdc.prepareTemplate()

	return &pdc, nil
}

// ProcessMaster converts the master manuscript into an ODT document.
func (p *Pandoc) ProcessMaster() {
	root := string(p.Project.RootFolder)
	source := filepath.Join(root, "master.md")

	filename := p.Project.Slug + "_" + time.Now().Format("20060102") + ".odt"

	target := filepath.Join(
		root,
		layout.Get(layout.FLDMeta),
		filename,
	)

	p.Process(source, target, true)
}

// Process converts a Markdown document using Pandoc.
func (p *Pandoc) Process(source, target string, useTemplate bool) {
	err := p.execute(
		source,
		target,
		useTemplate,
	)

	if err != nil && useTemplate && p.Template != "" {
		terminal.Warning("Conversion with the template failed. Retrying without a template.")

		err = p.execute(
			source,
			target,
			false,
		)
	}

	if err != nil {
		terminal.Error("Failed to generate the document.")
		return
	}

	terminal.Success("Document generated successfully.")
}

// execute runs Pandoc with an optional reference document.
func (p *Pandoc) execute(source, target string, useTemplate bool) error {
	args := []string{
		source,
		"--from=" + strings.Join(p.Options, ""),
		"--metadata=lang=pt-PT",
	}

	if useTemplate {
		args = append(args, "--reference-doc="+p.Template)
	}

	args = append(args, "--output="+target)

	cmd := exec.Command(p.Path, args...)

	terminal.Info("Executing Pandoc:")
	terminal.Line("{Gray}%s", cmd.String())

	output, err := cmd.CombinedOutput()

	if len(output) > 0 {
		terminal.Line("{Gray}%s", strings.TrimSpace(string(output)))
	}

	if err != nil {
		terminal.Debug("%v", err)
	}

	return err
}
