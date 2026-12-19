package snapshot

import "github.com/eduardo-works/go_writeit/pkg/ctypes"

type Snapshot struct {
	File        string             `json:"-"`
	Backup      string             `json:"-"`
	Title       string             `json:"title"`
	Slug        string             `json:"slug"`
	ProjectType ctypes.ProjectType `json:"project_type"`
	Parts       int                `json:"parts"`
	Author      string             `json:"author"`
	Email       string             `json:"email"`
	Phone       string             `json:"phone"`
	CreatedAt   string             `json:"created_at"`
	UpdatedAt   string             `json:"updated_at"`
	Manuscripts []SManuscript      `json:"manuscripts"`
}

type SManuscript struct {
	RelativePath string             `json:"relative_path"`
	BaseName     string             `json:"base_name"`
	Title        string             `json:"title"`
	Slug         string             `json:"slug"`
	ProjectType  ctypes.ProjectType `json:"project_type"`
	Context      string             `json:"context"`
	Part         int                `json:"part"`
	Index        int                `json:"file_index"`
	Version      int                `json:"version"`
	CreatedAt    string             `json:"created_at"`
	UpdatedAt    string             `json:"updated_at"`
}
