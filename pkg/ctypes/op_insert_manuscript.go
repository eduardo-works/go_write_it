package ctypes

// ToManuscript converts an insertion operation into a new manuscript.
func (m OpInsertManuscript) ToManuscript() Manuscript {
	return Manuscript{
		ID:            0,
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
}
