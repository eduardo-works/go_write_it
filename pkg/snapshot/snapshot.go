package snapshot

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Freeze captures and persists the current project state.
func Freeze() {
	snp, err := newSnapshot()
	if err != nil {
		return
	}

	snp.takeSnapshot()
}

// newSnapshot initializes a snapshot of the current project.
func newSnapshot() (*Snapshot, error) {
	p, err := sqldb.GetProject()
	if err != nil {
		terminal.Error("SNAPSHOT: Could not locate project.")
		return nil, errs.ErrSnapshot
	}

	snp := Snapshot{
		File:        filepath.Join(string(p.RootFolder), ctypes.ProjectFile),
		Backup:      filepath.Join(string(p.RootFolder), ctypes.ProjectFile+".bkp"),
		Title:       p.Title,
		Slug:        p.Slug,
		ProjectType: p.ProjectType,
		Parts:       p.Parts,
		Author:      p.Author,
		Email:       p.Email,
		Phone:       p.Phone,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
		Manuscripts: make([]SManuscript, 0),
	}

	return &snp, errs.ErrSnapshot
}

func (s *Snapshot) takeSnapshot() {
	if err := s.addManuscripts(); err != nil {
		return
	}

	if err := s.backup(); err != nil {
		return
	}

	if err := s.write(); err != nil {
		terminal.Error("Failed to create the snapshot")
		return
	}

	terminal.Success("Snapshot created")
}

// addManuscripts captures the current state of all project manuscripts.
func (s *Snapshot) addManuscripts() error {
	manuscripts, err := sqldb.GetManuscripts()
	if err != nil {
		if errors.Is(err, errs.ErrNotApplicable) {
			return nil
		}

		terminal.Warning("SNAPSHOT: Could not retrieve manuscripts.")
		return errs.ErrSnapshot
	}

	s.Manuscripts = make([]SManuscript, 0, len(manuscripts))

	for _, m := range manuscripts {
		s.Manuscripts = append(s.Manuscripts, SManuscript{
			RelativePath: m.RelativePath,
			BaseName:     m.BaseName,
			Title:        m.Title,
			Slug:         m.Slug,
			ProjectType:  m.ProjectType,
			Context:      m.Context,
			Part:         m.Part,
			Index:        m.Index,
			Version:      m.Version,
			CreatedAt:    m.CreatedAt,
			UpdatedAt:    m.UpdatedAt,
		})
	}

	return nil
}

// backup preserves the previous snapshot.
func (s *Snapshot) backup() error {
	content, err := os.ReadFile(s.File)
	if os.IsNotExist(err) {
		return nil
	}

	if err != nil {
		terminal.Debug("%v", err)
		terminal.Warning("SNAPSHOT: Could not read existing snapshot.")
		return errs.ErrSnapshot
	}

	_, err = os.Stat(s.Backup)
	if err != nil && !os.IsNotExist(err) {
		terminal.Debug("%v", err)
		terminal.Warning("SNAPSHOT: Could not check existing backup.")
		return errs.ErrSnapshot
	}

	backupExists := err == nil

	if backupExists && isEmptyJSON(content) {
		return nil
	}

	if err := os.Rename(s.File, s.Backup); err != nil {
		terminal.Debug("%v", err)
		terminal.Warning("SNAPSHOT: Could not create backup.")
		return errs.ErrSnapshot
	}

	return nil
}

// isEmptyJSON reports whether the JSON content is empty.
func isEmptyJSON(content []byte) bool {
	value := strings.TrimSpace(string(content))

	switch value {
	case "", "{}", "[]", "null":
		return true
	}

	return false
}

// write serializes and saves the project snapshot.
func (s *Snapshot) write() error {
	content, err := json.MarshalIndent(s, "", "    ")
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Warning("SNAPSHOT: Could not serialize project.")
		return errs.ErrSnapshot
	}

	if err := os.WriteFile(s.File, content, 0644); err != nil {
		terminal.Debug("%v", err)
		terminal.Warning("SNAPSHOT: Could not write snapshot.")
		return errs.ErrSnapshot
	}

	return nil
}
