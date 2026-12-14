package ensure_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

func newTestProject(path string) ctypes.Project {
	return ctypes.Project{
		RootFolder:  ctypes.RootFolder(path),
		Title:       "My Project",
		Slug:        "my-project",
		ProjectType: ctypes.PTStandalone,
		Parts:       0,
		Author:      "John Doe",
		Email:       "john@example.com",
		Phone:       "+351 912 345 678",
		CreatedAt:   "2026-01-01",
		UpdatedAt:   "2026-01-02",
	}
}

func createTestProject(t *testing.T, path string) {
	t.Helper()

	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}

	marker := filepath.Join(path, ctypes.ProjectFile)

	if err := os.WriteFile(marker, []byte{}, 0644); err != nil {
		t.Fatal(err)
	}
}

func TestProjectCandidate(t *testing.T) {
	root := t.TempDir()

	tests := []struct {
		name    string
		path    string
		title   string
		setup   func(*testing.T, string)
		wantErr error
	}{
		{
			name:  "valid candidate",
			path:  filepath.Join(root, "my-project"),
			title: "My Project",
		},
		{
			name:  "existing folder",
			path:  filepath.Join(root, "existing-folder"),
			title: "Existing Folder",
			setup: func(t *testing.T, path string) {
				if err := os.Mkdir(path, 0755); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: errs.ErrEnsureProjectCandidate,
		},
		{
			name:  "existing file",
			path:  filepath.Join(root, "existing-file"),
			title: "Existing File",
			setup: func(t *testing.T, path string) {
				if err := os.WriteFile(path, []byte{}, 0644); err != nil {
					t.Fatal(err)
				}
			},
			wantErr: errs.ErrEnsureProjectCandidate,
		},
		{
			name:    "existing project",
			path:    filepath.Join(root, "existing-project"),
			title:   "Existing Project",
			setup:   createTestProject,
			wantErr: errs.ErrEnsureProjectCandidate,
		},
		{
			name:    "reserved meta folder",
			path:    filepath.Join(root, "meta"),
			title:   "Meta",
			wantErr: errs.ErrEnsureProjectCandidate,
		},
		{
			name:    "reserved prompts folder",
			path:    filepath.Join(root, "prompts"),
			title:   "Prompts",
			wantErr: errs.ErrEnsureProjectCandidate,
		},
		{
			name:    "reserved standalone folder",
			path:    filepath.Join(root, "texto"),
			title:   "Texto",
			wantErr: errs.ErrEnsureProjectCandidate,
		},
		{
			name:    "reserved chaptered folder",
			path:    filepath.Join(root, "capitulos"),
			title:   "Capitulos",
			wantErr: errs.ErrEnsureProjectCandidate,
		},
		{
			name:    "reserved first part folder",
			path:    filepath.Join(root, "parte_01"),
			title:   "Part One",
			wantErr: errs.ErrEnsureProjectCandidate,
		},
		{
			name:    "reserved last part folder",
			path:    filepath.Join(root, "parte_99"),
			title:   "Part Ninety Nine",
			wantErr: errs.ErrEnsureProjectCandidate,
		},
		{
			name:    "nonexistent destination folder",
			path:    filepath.Join(root, "another-project"),
			title:   "My Project",
			wantErr: errs.ErrEnsureExists,
		},
		{
			name:    "nonexistent destination folder with different case",
			path:    filepath.Join(root, "My-Project"),
			title:   "My Project",
			wantErr: errs.ErrEnsureExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup(t, tt.path)
			}

			value := newTestProject(tt.path)
			value.Title = tt.title

			err := ensure.ProjectCandidate(&value)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"ProjectCandidate() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if tt.wantErr == nil {
				if string(value.RootFolder) != tt.path {
					t.Errorf(
						"RootFolder = %q, want %q",
						value.RootFolder,
						tt.path,
					)
				}

				if _, err := os.Lstat(tt.path); !errors.Is(err, os.ErrNotExist) {
					t.Errorf(
						"candidate path should not exist: %q, error = %v",
						tt.path,
						err,
					)
				}
			}
		})
	}
}

func TestProjectCandidateInvalidPaths(t *testing.T) {
	root := t.TempDir()

	file := filepath.Join(root, "file.txt")

	if err := os.WriteFile(file, []byte{}, 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		path string
	}{
		{
			name: "empty path",
			path: "",
		},
		{
			name: "whitespace only",
			path: " \t\n ",
		},
		{
			name: "nonexistent parent",
			path: filepath.Join(root, "missing", "my-project"),
		},
		{
			name: "parent is a file",
			path: filepath.Join(file, "my-project"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := newTestProject(tt.path)

			if err := ensure.ProjectCandidate(&value); err == nil {
				t.Errorf(
					"ProjectCandidate() accepted invalid path %q",
					tt.path,
				)
			}
		})
	}
}

func TestProjectCandidateNormalization(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "my-project")

	t.Chdir(root)

	tests := []string{
		path,
		"  " + path + "  ",
		"my-project",
		"./my-project",
		"my-project/",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			value := newTestProject(input)

			if err := ensure.ProjectCandidate(&value); err != nil {
				t.Fatal(err)
			}

			if string(value.RootFolder) != path {
				t.Errorf(
					"RootFolder = %q, want %q",
					value.RootFolder,
					path,
				)
			}
		})
	}
}

func TestProject(t *testing.T) {
	root := t.TempDir()

	project := filepath.Join(root, "my-project")
	context := filepath.Join(project, "capitulos")
	resource := filepath.Join(project, "meta")
	nested := filepath.Join(context, "nested")
	outside := filepath.Join(root, "outside")

	createTestProject(t, project)

	for _, folder := range []string{
		resource,
		nested,
		outside,
	} {
		if err := os.MkdirAll(folder, 0755); err != nil {
			t.Fatal(err)
		}
	}

	file := filepath.Join(nested, "chapter.md")

	if err := os.WriteFile(file, []byte{}, 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		path    string
		want    string
		wantErr error
	}{
		{
			name: "project root",
			path: project,
			want: project,
		},
		{
			name: "resource folder",
			path: resource,
			want: project,
		},
		{
			name: "context folder",
			path: context,
			want: project,
		},
		{
			name: "nested folder",
			path: nested,
			want: project,
		},
		{
			name: "project file",
			path: file,
			want: project,
		},
		{
			name: "project marker",
			path: filepath.Join(project, ctypes.ProjectFile),
			want: project,
		},
		{
			name: "path with whitespace",
			path: "  " + project + "  ",
			want: project,
		},
		{
			name:    "outside project",
			path:    outside,
			want:    outside,
			wantErr: errs.ErrEnsureExpand,
		},
		{
			name:    "nonexistent path",
			path:    filepath.Join(root, "missing"),
			want:    filepath.Join(root, "missing"),
			wantErr: errs.ErrEnsureExpand,
		},
		{
			name:    "nonexistent path inside project",
			path:    filepath.Join(project, "missing"),
			want:    filepath.Join(project, "missing"),
			wantErr: errs.ErrEnsureExpand,
		},
		{
			name:    "empty path",
			path:    "",
			want:    "",
			wantErr: errs.ErrEnsureNotEmpty,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := newTestProject(tt.path)
			err := ensure.Project(&value)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"Project() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if string(value.RootFolder) != tt.want {
				t.Errorf(
					"RootFolder = %q, want %q",
					value.RootFolder,
					tt.want,
				)
			}
		})
	}
}

func TestProjectCommonFields(t *testing.T) {
	root := t.TempDir()

	existing := filepath.Join(root, "existing", "my-project")
	candidate := filepath.Join(root, "my-project")

	createTestProject(t, existing)

	functions := []struct {
		name string
		fn   func(*ctypes.Project) error
		path string
	}{
		{
			name: "ProjectCandidate",
			fn:   ensure.ProjectCandidate,
			path: candidate,
		},
		{
			name: "Project",
			fn:   ensure.Project,
			path: existing,
		},
	}

	tests := []struct {
		name    string
		change  func(*ctypes.Project)
		wantErr error
	}{
		{
			name: "valid project",
		},
		{
			name: "empty title",
			change: func(p *ctypes.Project) {
				p.Title = ""
			},
			wantErr: errs.ErrEnsureNotEmpty,
		},
		{
			name: "whitespace title",
			change: func(p *ctypes.Project) {
				p.Title = " \t\n "
			},
			wantErr: errs.ErrEnsureNotEmpty,
		},
		{
			name: "invalid project type",
			change: func(p *ctypes.Project) {
				p.ProjectType = "invalid"
			},
			wantErr: errs.ErrEnsureProjectType,
		},
		{
			name: "parted without parts",
			change: func(p *ctypes.Project) {
				p.ProjectType = ctypes.PTParted
				p.Parts = 0
			},
			wantErr: errs.ErrEnsurePartsNotZero,
		},
		{
			name: "parted with parts",
			change: func(p *ctypes.Project) {
				p.ProjectType = ctypes.PTParted
				p.Parts = 3
			},
		},
		{
			name: "empty author",
			change: func(p *ctypes.Project) {
				p.Author = ""
			},
			wantErr: errs.ErrEnsureNotEmpty,
		},
		{
			name: "whitespace author",
			change: func(p *ctypes.Project) {
				p.Author = " \t\n "
			},
			wantErr: errs.ErrEnsureNotEmpty,
		},
		{
			name: "invalid email",
			change: func(p *ctypes.Project) {
				p.Email = "invalid"
			},
			wantErr: errs.ErrEnsureEmail,
		},
		{
			name: "empty email",
			change: func(p *ctypes.Project) {
				p.Email = ""
			},
		},
		{
			name: "invalid phone",
			change: func(p *ctypes.Project) {
				p.Phone = "invalid"
			},
			wantErr: errs.ErrEnsurePhone,
		},
		{
			name: "empty phone",
			change: func(p *ctypes.Project) {
				p.Phone = ""
			},
		},
		{
			name: "invalid creation date",
			change: func(p *ctypes.Project) {
				p.CreatedAt = "2026-02-30"
			},
			wantErr: errs.ErrEnsureDate,
		},
		{
			name: "invalid update date",
			change: func(p *ctypes.Project) {
				p.UpdatedAt = "invalid"
			},
			wantErr: errs.ErrEnsureDate,
		},
		{
			name: "update precedes creation",
			change: func(p *ctypes.Project) {
				p.CreatedAt = "2026-02-01"
				p.UpdatedAt = "2026-01-01"
			},
			wantErr: errs.ErrEnsureDate,
		},
		{
			name: "creation equals update",
			change: func(p *ctypes.Project) {
				p.UpdatedAt = p.CreatedAt
			},
		},
	}

	for _, function := range functions {
		t.Run(function.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					value := newTestProject(function.path)

					if tt.change != nil {
						tt.change(&value)
					}

					err := function.fn(&value)

					if !errors.Is(err, tt.wantErr) {
						t.Errorf(
							"error = %v, want %v",
							err,
							tt.wantErr,
						)
					}
				})
			}
		})
	}
}

func TestProjectFieldsNormalization(t *testing.T) {
	root := t.TempDir()

	existing := filepath.Join(root, "existing", "my-project")
	candidate := filepath.Join(root, "my-project")

	createTestProject(t, existing)

	tests := []struct {
		name string
		fn   func(*ctypes.Project) error
		path string
	}{
		{
			name: "ProjectCandidate",
			fn:   ensure.ProjectCandidate,
			path: candidate,
		},
		{
			name: "Project",
			fn:   ensure.Project,
			path: existing,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := newTestProject(tt.path)

			value.Title = "  My Project  "
			value.Slug = "incorrect-slug"
			value.ProjectType = "  standalone  "
			value.Parts = 3
			value.Author = "  John Doe  "
			value.Email = "John Doe <john@example.com>"
			value.Phone = "+351912345678"
			value.CreatedAt = "  2026-01-01  "
			value.UpdatedAt = "  2026-01-02  "

			if err := tt.fn(&value); err != nil {
				t.Fatal(err)
			}

			fields := []struct {
				name string
				got  string
				want string
			}{
				{
					name: "Title",
					got:  value.Title,
					want: "My Project",
				},
				{
					name: "Slug",
					got:  value.Slug,
					want: "my-project",
				},
				{
					name: "ProjectType",
					got:  string(value.ProjectType),
					want: string(ctypes.PTParted),
				},
				{
					name: "Author",
					got:  value.Author,
					want: "John Doe",
				},
				{
					name: "Email",
					got:  value.Email,
					want: "john@example.com",
				},
				{
					name: "Phone",
					got:  value.Phone,
					want: "+351 912 345 678",
				},
				{
					name: "CreatedAt",
					got:  value.CreatedAt,
					want: "2026-01-01",
				},
				{
					name: "UpdatedAt",
					got:  value.UpdatedAt,
					want: "2026-01-02",
				},
			}

			for _, field := range fields {
				if field.got != field.want {
					t.Errorf(
						"%s = %q, want %q",
						field.name,
						field.got,
						field.want,
					)
				}
			}

			if value.Parts != 3 {
				t.Errorf("Parts = %d, want 3", value.Parts)
			}
		})
	}
}

func TestProjectDefaultDates(t *testing.T) {
	root := t.TempDir()

	existing := filepath.Join(root, "existing", "my-project")
	candidate := filepath.Join(root, "my-project")

	createTestProject(t, existing)

	tests := []struct {
		name string
		fn   func(*ctypes.Project) error
		path string
	}{
		{
			name: "ProjectCandidate",
			fn:   ensure.ProjectCandidate,
			path: candidate,
		},
		{
			name: "Project",
			fn:   ensure.Project,
			path: existing,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := newTestProject(tt.path)

			value.CreatedAt = ""
			value.UpdatedAt = ""

			before := time.Now().Format("2006-01-02")

			if err := tt.fn(&value); err != nil {
				t.Fatal(err)
			}

			after := time.Now().Format("2006-01-02")

			if value.CreatedAt != before && value.CreatedAt != after {
				t.Errorf(
					"CreatedAt = %q, want %q or %q",
					value.CreatedAt,
					before,
					after,
				)
			}

			if value.UpdatedAt != before && value.UpdatedAt != after {
				t.Errorf(
					"UpdatedAt = %q, want %q or %q",
					value.UpdatedAt,
					before,
					after,
				)
			}
		})
	}
}
