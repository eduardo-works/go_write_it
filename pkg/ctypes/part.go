package ctypes

import (
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/errs"
)

func (p *Part) Prepare() error {
	if p.Part < 0 {
		return errs.ErrEnsurePartsNotZero
	}

	if p.Folder == "" {
		return errs.ErrEnsureContextFolder
	}

	p.Title = strings.TrimSpace(p.Title)
	p.Name = strings.TrimSpace(p.Name)
	p.Epigraph = strings.TrimSpace(p.Epigraph)
	p.EpigraphAuthor = strings.TrimSpace(p.EpigraphAuthor)

	return nil
}
