package ensure

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/naming"
)

func newTestManuscript(
	t *testing.T,
	projectType ctypes.ProjectType,
	context string,
	part int,
	index int,
) ctypes.Manuscript {
	t.Helper()

	root := t.TempDir()
	folder := filepath.Join(root, context)
	fullPath := filepath.Join(folder, "manuscript.md")

	if err := os.Mkdir(folder, 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(
		fullPath,
		[]byte("# Manuscript"),
		0644,
	); err != nil {
		t.Fatal(err)
	}

	return ctypes.Manuscript{
		RootFolder:    root,
		ContextFolder: folder,
		FullPath:      fullPath,
		Title:         "The Last Chapter",
		ProjectType:   projectType,
		Part:          part,
		Index:         index,
		Version:       1,
		CreatedAt:     "2026-01-01",
		UpdatedAt:     "2026-01-02",
	}
}

func TestManuscript(t *testing.T) {
	tests := []struct {
		name        string
		projectType ctypes.ProjectType
		context     string
		part        int
		index       int
	}{
		{
			name:        "standalone manuscript",
			projectType: "standalone",
			context:     "texto",
			part:        0,
			index:       0,
		},
		{
			name:        "chaptered manuscript",
			projectType: "chaptered",
			context:     "capitulos",
			part:        0,
			index:       1,
		},
		{
			name:        "parted manuscript",
			projectType: "parted",
			context:     "parte_01",
			part:        1,
			index:       1,
		},
		{
			name:        "manuscript in second part",
			projectType: "parted",
			context:     "parte_02",
			part:        2,
			index:       10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := newTestManuscript(
				t,
				tt.projectType,
				tt.context,
				tt.part,
				tt.index,
			)

			value.Context = "invalid-context"
			value.Slug = "invalid-slug"
			value.BaseName = "invalid-name"
			value.RelativePath = "invalid-path"

			if err := Manuscript(&value); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if value.Context != tt.context {
				t.Errorf(
					"expected context %q, got %q",
					tt.context,
					value.Context,
				)
			}

			wantSlug := naming.Slugify(value.Title)

			if value.Slug != wantSlug {
				t.Errorf(
					"expected slug %q, got %q",
					wantSlug,
					value.Slug,
				)
			}

			if value.BaseName != "manuscript.md" {
				t.Errorf(
					"unexpected base name: %q",
					value.BaseName,
				)
			}

			wantRelativePath := filepath.Join(
				tt.context,
				"manuscript.md",
			)

			if value.RelativePath != wantRelativePath {
				t.Errorf(
					"expected relative path %q, got %q",
					wantRelativePath,
					value.RelativePath,
				)
			}
		})
	}
}

func TestManuscriptInvalid(t *testing.T) {
	tests := []struct {
		name    string
		change  func(t *testing.T, value *ctypes.Manuscript)
		wantErr error
	}{
		{
			name: "empty root folder",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.RootFolder = ""
			},
		},
		{
			name: "empty context folder",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.ContextFolder = ""
			},
		},
		{
			name: "nonexistent context folder",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.ContextFolder = filepath.Join(
					value.RootFolder,
					"parte_02",
				)
			},
		},
		{
			name: "invalid context folder",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				folder := filepath.Join(value.RootFolder, "unknown")

				if err := os.Mkdir(folder, 0755); err != nil {
					t.Fatal(err)
				}

				value.ContextFolder = folder
			},
		},
		{
			name: "context folder outside project",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				folder := filepath.Join(t.TempDir(), "parte_01")

				if err := os.Mkdir(folder, 0755); err != nil {
					t.Fatal(err)
				}

				value.ContextFolder = folder
			},
			wantErr: errs.ErrEnsureProjectFolder,
		},
		{
			name: "empty project type",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.ProjectType = ""
			},
		},
		{
			name: "invalid project type",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.ProjectType = "invalid"
			},
		},
		{
			name: "negative part",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.Part = -1
			},
		},
		{
			name: "zero part in parted project",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.Part = 0
			},
		},
		{
			name: "negative index",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.Index = -1
			},
		},
		{
			name: "zero index in parted project",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.Index = 0
			},
			wantErr: errs.ErrEnsureIndexNotZero,
		},
		{
			name: "negative version",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.Version = -1
			},
		},
		{
			name: "version above maximum",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.Version = 100
			},
		},
		{
			name: "empty title",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.Title = ""
			},
		},
		{
			name: "whitespace title",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.Title = "   "
			},
		},
		{
			name: "empty full path",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.FullPath = ""
			},
		},
		{
			name: "nonexistent manuscript",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.FullPath = filepath.Join(
					value.ContextFolder,
					"missing.md",
				)
			},
		},
		{
			name: "full path is a directory",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.FullPath = value.ContextFolder
			},
		},
		{
			name: "file is not markdown",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				path := filepath.Join(
					value.ContextFolder,
					"manuscript.txt",
				)

				if err := os.WriteFile(
					path,
					[]byte("Manuscript"),
					0644,
				); err != nil {
					t.Fatal(err)
				}

				value.FullPath = path
			},
		},
		{
			name: "file outside project",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				path := filepath.Join(t.TempDir(), "manuscript.md")

				if err := os.WriteFile(
					path,
					[]byte("Manuscript"),
					0644,
				); err != nil {
					t.Fatal(err)
				}

				value.FullPath = path
			},
			wantErr: errs.ErrEnsureProjectFolder,
		},
		{
			name: "file outside context but inside project",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				folder := filepath.Join(value.RootFolder, "parte_02")

				if err := os.Mkdir(folder, 0755); err != nil {
					t.Fatal(err)
				}

				path := filepath.Join(folder, "manuscript.md")

				if err := os.WriteFile(
					path,
					[]byte("Manuscript"),
					0644,
				); err != nil {
					t.Fatal(err)
				}

				value.FullPath = path
			},
			wantErr: errs.ErrEnsureProjectFolder,
		},
		{
			name: "file inside context subfolder",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				folder := filepath.Join(value.ContextFolder, "nested")

				if err := os.Mkdir(folder, 0755); err != nil {
					t.Fatal(err)
				}

				path := filepath.Join(folder, "manuscript.md")

				if err := os.WriteFile(
					path,
					[]byte("Manuscript"),
					0644,
				); err != nil {
					t.Fatal(err)
				}

				value.FullPath = path
			},
			wantErr: errs.ErrEnsureProjectFolder,
		},
		{
			name: "invalid creation date",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.CreatedAt = "invalid"
			},
		},
		{
			name: "invalid update date",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.UpdatedAt = "invalid"
			},
		},
		{
			name: "update date precedes creation date",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.UpdatedAt = "2025-12-31"
			},
			wantErr: errs.ErrEnsureDate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := newTestManuscript(
				t,
				"parted",
				"parte_01",
				1,
				1,
			)

			tt.change(t, &value)

			err := Manuscript(&value)

			if err == nil {
				t.Fatal("expected validation error")
			}

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"expected error %v, got %v",
					tt.wantErr,
					err,
				)
			}
		})
	}
}

func TestManuscriptCandidate(t *testing.T) {
	tests := []struct {
		name        string
		projectType ctypes.ProjectType
		context     string
		part        int
		index       int
	}{
		{
			name:        "standalone candidate",
			projectType: "standalone",
			context:     "texto",
			part:        0,
			index:       0,
		},
		{
			name:        "chaptered candidate",
			projectType: "chaptered",
			context:     "capitulos",
			part:        0,
			index:       1,
		},
		{
			name:        "parted candidate",
			projectType: "parted",
			context:     "parte_01",
			part:        1,
			index:       1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := newTestManuscript(
				t,
				tt.projectType,
				tt.context,
				tt.part,
				tt.index,
			)

			if err := os.Remove(value.FullPath); err != nil {
				t.Fatal(err)
			}

			value.Context = "invalid-context"
			value.Slug = "invalid-slug"
			value.BaseName = "invalid-name"
			value.RelativePath = "invalid-path"

			if err := ManuscriptCandidate(&value); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if value.Context != tt.context {
				t.Errorf(
					"expected context %q, got %q",
					tt.context,
					value.Context,
				)
			}

			wantSlug := naming.Slugify(value.Title)

			if value.Slug != wantSlug {
				t.Errorf(
					"expected slug %q, got %q",
					wantSlug,
					value.Slug,
				)
			}

			if value.BaseName != "manuscript.md" {
				t.Errorf(
					"unexpected base name: %q",
					value.BaseName,
				)
			}

			wantRelativePath := filepath.Join(
				tt.context,
				"manuscript.md",
			)

			if value.RelativePath != wantRelativePath {
				t.Errorf(
					"expected relative path %q, got %q",
					wantRelativePath,
					value.RelativePath,
				)
			}

			if _, err := os.Lstat(value.FullPath); !os.IsNotExist(err) {
				t.Fatalf(
					"expected path to remain nonexistent, got %v",
					err,
				)
			}
		})
	}
}

func TestManuscriptCandidateInvalid(t *testing.T) {
	tests := []struct {
		name    string
		change  func(t *testing.T, value *ctypes.Manuscript)
		wantErr error
	}{
		{
			name: "existing file",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				if err := os.WriteFile(
					value.FullPath,
					[]byte("# Existing manuscript"),
					0644,
				); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: errs.ErrEnsureNotExist,
		},
		{
			name: "existing directory with markdown extension",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				if err := os.Mkdir(value.FullPath, 0755); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: errs.ErrEnsureNotExist,
		},
		{
			name: "existing symbolic link",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				target := filepath.Join(
					value.ContextFolder,
					"target.md",
				)

				if err := os.WriteFile(
					target,
					[]byte("# Target"),
					0644,
				); err != nil {
					t.Fatal(err)
				}

				if err := os.Symlink(target, value.FullPath); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: errs.ErrEnsureNotExist,
		},
		{
			name: "broken symbolic link",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				target := filepath.Join(
					value.ContextFolder,
					"missing.md",
				)

				if err := os.Symlink(target, value.FullPath); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: errs.ErrEnsureNotExist,
		},
		{
			name: "nonexistent context folder",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				if err := os.Remove(value.ContextFolder); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "nonexistent parent folder",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.FullPath = filepath.Join(
					value.ContextFolder,
					"missing",
					"manuscript.md",
				)
			},
		},
		{
			name: "invalid markdown extension",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.FullPath = filepath.Join(
					value.ContextFolder,
					"manuscript.txt",
				)
			},
		},
		{
			name: "candidate outside project",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.FullPath = filepath.Join(
					t.TempDir(),
					"manuscript.md",
				)
			},
			wantErr: errs.ErrEnsureProjectFolder,
		},
		{
			name: "candidate outside context",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				folder := filepath.Join(
					value.RootFolder,
					"parte_02",
				)

				if err := os.Mkdir(folder, 0755); err != nil {
					t.Fatal(err)
				}

				value.FullPath = filepath.Join(
					folder,
					"manuscript.md",
				)
			},
			wantErr: errs.ErrEnsureProjectFolder,
		},
		{
			name: "empty title",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.Title = ""
			},
		},
		{
			name: "invalid index",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.Index = 0
			},
			wantErr: errs.ErrEnsureIndexNotZero,
		},
		{
			name: "update date precedes creation date",
			change: func(t *testing.T, value *ctypes.Manuscript) {
				value.UpdatedAt = "2025-12-31"
			},
			wantErr: errs.ErrEnsureDate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := newTestManuscript(
				t,
				"parted",
				"parte_01",
				1,
				1,
			)

			if err := os.Remove(value.FullPath); err != nil {
				t.Fatal(err)
			}

			tt.change(t, &value)

			err := ManuscriptCandidate(&value)

			if err == nil {
				t.Fatal("expected validation error")
			}

			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"expected error %v, got %v",
					tt.wantErr,
					err,
				)
			}
		})
	}
}
