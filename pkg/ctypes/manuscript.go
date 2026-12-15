package ctypes

import "strings"

// PrepareToOpInsert prepares a manuscript for an insertion operation.
func (m Manuscript) PrepareToOpInsert(title string) Manuscript {
	oim := m
	oim.FullPath = ""
	oim.RelativePath = ""
	oim.BaseName = ""
	oim.Slug = ""
	oim.Title = strings.TrimSpace(title)
	oim.Index = m.Index + 10
	oim.Version = 1

	return oim
}

// ToOpInsert converts a prepared manuscript into an insertion operation.
func (m Manuscript) ToOpInsert() OpInsertManuscript {
	oim := OpInsertManuscript{
		ID:            0,
		ReferenceID:   m.ID,
		Reference:     Manuscript{},
		RootFolder:    m.RootFolder,
		ContextFolder: m.ContextFolder,
		FullPath:      m.FullPath,
		RelativePath:  m.RelativePath,
		BaseName:      m.BaseName,
		Title:         m.Title,
		Slug:          m.Slug,
		ProjectType:   m.ProjectType,
		Context:       m.Context,
		Part:          m.Part,
		Index:         m.Index,
		Version:       m.Version,
	}

	return oim
}
