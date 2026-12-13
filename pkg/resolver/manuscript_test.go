package resolver

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/layout"
)

func TestResolveManuscriptPaths(t *testing.T) {
	tests := []struct {
		name        string
		projectType ctypes.ProjectType
		context     string
		part        int
		index       int
		version     int
		title       string
		expected    string
	}{
		{
			name:        "standalone",
			projectType: ctypes.PTStandalone,
			context:     layout.Get(layout.FLDStandalone),
			part:        0,
			index:       0,
			version:     1,
			title:       "A chegada",
			expected:    "v01_chegada.md",
		},
		{
			name:        "chaptered",
			projectType: ctypes.PTChaptered,
			context:     layout.Get(layout.FLDChaptered),
			part:        0,
			index:       220,
			version:     3,
			title:       "A chegada",
			expected:    "i0220_v03_chegada.md",
		},
		{
			name:        "parted",
			projectType: ctypes.PTParted,
			context:     layout.Get(layout.FLDParted, 2),
			part:        2,
			index:       220,
			version:     3,
			title:       "A chegada",
			expected:    "p02_i0220_v03_chegada.md",
		},
		{
			name:        "chaptered_first_index",
			projectType: ctypes.PTChaptered,
			context:     layout.Get(layout.FLDChaptered),
			part:        0,
			index:       10,
			version:     1,
			title:       "O regresso",
			expected:    "i0010_v01_regresso.md",
		},
		{
			name:        "parted_double_digit_part",
			projectType: ctypes.PTParted,
			context:     layout.Get(layout.FLDParted, 12),
			part:        12,
			index:       260,
			version:     15,
			title:       "O regresso",
			expected:    "p12_i0260_v15_regresso.md",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			folder := filepath.Join(root, tt.context)

			if err := os.Mkdir(folder, 0755); err != nil {
				t.Fatal(err)
			}

			m := ctypes.Manuscript{
				RootFolder:    root,
				ContextFolder: folder,
				ProjectType:   tt.projectType,
				Part:          tt.part,
				Index:         tt.index,
				Version:       tt.version,
				Title:         tt.title,
			}

			if err := ResolveManuscriptPaths(&m); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			expectedFullPath := filepath.Join(folder, tt.expected)
			expectedRelativePath := filepath.Join(tt.context, tt.expected)

			if m.BaseName != tt.expected {
				t.Errorf(
					"expected BaseName %q, got %q",
					tt.expected,
					m.BaseName,
				)
			}

			if m.FullPath != expectedFullPath {
				t.Errorf(
					"expected FullPath %q, got %q",
					expectedFullPath,
					m.FullPath,
				)
			}

			if m.RelativePath != expectedRelativePath {
				t.Errorf(
					"expected RelativePath %q, got %q",
					expectedRelativePath,
					m.RelativePath,
				)
			}
		})
	}
}

func TestResolveManuscriptPathsOverwrite(t *testing.T) {
	root := t.TempDir()
	context := layout.Get(layout.FLDChaptered)
	folder := filepath.Join(root, context)

	if err := os.Mkdir(folder, 0755); err != nil {
		t.Fatal(err)
	}

	m := ctypes.Manuscript{
		RootFolder:    root,
		ContextFolder: folder,
		ProjectType:   ctypes.PTChaptered,
		Index:         220,
		Version:       4,
		Title:         "O regresso",
		Slug:          "old-slug",
		BaseName:      "old-name.md",
		FullPath:      "/invalid/old-name.md",
		RelativePath:  "invalid/old-name.md",
	}

	if err := ResolveManuscriptPaths(&m); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := "i0220_v04_regresso.md"

	if m.Slug != "regresso" {
		t.Errorf("unexpected Slug: %q", m.Slug)
	}

	if m.BaseName != expected {
		t.Errorf("unexpected BaseName: %q", m.BaseName)
	}

	if m.FullPath != filepath.Join(folder, expected) {
		t.Errorf("unexpected FullPath: %q", m.FullPath)
	}

	if m.RelativePath != filepath.Join(context, expected) {
		t.Errorf("unexpected RelativePath: %q", m.RelativePath)
	}
}

func TestResolveManuscriptPathsInvalid(t *testing.T) {
	tests := []struct {
		name   string
		change func(m *ctypes.Manuscript)
	}{
		{
			name: "empty_root_folder",
			change: func(m *ctypes.Manuscript) {
				m.RootFolder = ""
			},
		},
		{
			name: "empty_context_folder",
			change: func(m *ctypes.Manuscript) {
				m.ContextFolder = ""
			},
		},
		{
			name: "invalid_context_folder",
			change: func(m *ctypes.Manuscript) {
				m.ContextFolder = filepath.Join(
					m.RootFolder,
					"invalid",
				)
			},
		},
		{
			name: "invalid_project_type",
			change: func(m *ctypes.Manuscript) {
				m.ProjectType = ctypes.ProjectType("invalid")
			},
		},
		{
			name: "empty_title",
			change: func(m *ctypes.Manuscript) {
				m.Title = ""
			},
		},
		{
			name: "blank_title",
			change: func(m *ctypes.Manuscript) {
				m.Title = "   "
			},
		},
		{
			name: "negative_index",
			change: func(m *ctypes.Manuscript) {
				m.Index = -10
			},
		},
		{
			name: "zero_index",
			change: func(m *ctypes.Manuscript) {
				m.Index = 0
			},
		},
		{
			name: "negative_version",
			change: func(m *ctypes.Manuscript) {
				m.Version = -1
			},
		},
		{
			name: "zero_version",
			change: func(m *ctypes.Manuscript) {
				m.Version = 0
			},
		},
		{
			name: "version_above_limit",
			change: func(m *ctypes.Manuscript) {
				m.Version = 100
			},
		},
		{
			name: "context_outside_project",
			change: func(m *ctypes.Manuscript) {
				m.ContextFolder = filepath.Join(
					t.TempDir(),
					layout.Get(layout.FLDChaptered),
				)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()

			folder := filepath.Join(
				root,
				layout.Get(layout.FLDChaptered),
			)

			if err := os.Mkdir(folder, 0755); err != nil {
				t.Fatal(err)
			}

			m := ctypes.Manuscript{
				RootFolder:    root,
				ContextFolder: folder,
				ProjectType:   ctypes.PTChaptered,
				Part:          0,
				Index:         220,
				Version:       1,
				Title:         "A chegada",
			}

			tt.change(&m)

			if err := ResolveManuscriptPaths(&m); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
