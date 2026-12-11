package ctypes_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

func TestRootFolderTrim(t *testing.T) {
	tests := []struct {
		name  string
		value ctypes.RootFolder
		want  ctypes.RootFolder
	}{
		{
			name:  "absolute path",
			value: "/home/user/project",
			want:  "/home/user/project",
		},
		{
			name:  "relative path",
			value: "project",
			want:  "project",
		},
		{
			name:  "leading whitespace",
			value: "  /home/user/project",
			want:  "/home/user/project",
		},
		{
			name:  "trailing whitespace",
			value: "/home/user/project  ",
			want:  "/home/user/project",
		},
		{
			name:  "surrounding whitespace",
			value: "  /home/user/project  ",
			want:  "/home/user/project",
		},
		{
			name:  "internal whitespace",
			value: "  /home/user/my project  ",
			want:  "/home/user/my project",
		},
		{
			name:  "tabs and newlines",
			value: "\t\n/home/user/project\r\n",
			want:  "/home/user/project",
		},
		{
			name:  "empty value",
			value: "",
			want:  "",
		},
		{
			name:  "whitespace only",
			value: " \t\n\r ",
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := tt.value
			value.Trim()

			if value != tt.want {
				t.Errorf(
					"Trim() value = %q, want %q",
					value,
					tt.want,
				)
			}
		})
	}
}

func TestRootFolderResolve(t *testing.T) {
	root := t.TempDir()

	project := filepath.Join(root, "project")
	resource := filepath.Join(project, "meta")
	context := filepath.Join(project, "capitulos")
	nested := filepath.Join(context, "nested")
	deep := filepath.Join(nested, "deep")
	outside := filepath.Join(root, "outside")

	for _, folder := range []string{
		resource,
		deep,
		outside,
	} {
		if err := os.MkdirAll(folder, 0755); err != nil {
			t.Fatal(err)
		}
	}

	marker := filepath.Join(project, ctypes.ProjectFile)
	projectFile := filepath.Join(project, "readme.md")
	contextFile := filepath.Join(context, "chapter.md")
	deepFile := filepath.Join(deep, "chapter.md")
	outsideFile := filepath.Join(outside, "file.txt")

	for _, file := range []string{
		marker,
		projectFile,
		contextFile,
		deepFile,
		outsideFile,
	} {
		if err := os.WriteFile(file, []byte{}, 0644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{
			name:  "project root",
			value: project,
			want:  project,
		},
		{
			name:  "resource folder",
			value: resource,
			want:  project,
		},
		{
			name:  "context folder",
			value: context,
			want:  project,
		},
		{
			name:  "nested folder",
			value: nested,
			want:  project,
		},
		{
			name:  "deeply nested folder",
			value: deep,
			want:  project,
		},
		{
			name:  "project marker file",
			value: marker,
			want:  project,
		},
		{
			name:  "file in project root",
			value: projectFile,
			want:  project,
		},
		{
			name:  "file in context folder",
			value: contextFile,
			want:  project,
		},
		{
			name:  "deeply nested file",
			value: deepFile,
			want:  project,
		},
		{
			name:  "surrounding whitespace",
			value: "  " + project + "  ",
			want:  project,
		},
		{
			name:  "trailing separator",
			value: project + string(filepath.Separator),
			want:  project,
		},
		{
			name:  "current directory component",
			value: project + string(filepath.Separator) + ".",
			want:  project,
		},
		{
			name:  "parent directory component",
			value: context + string(filepath.Separator) + "..",
			want:  project,
		},
		{
			name:    "folder outside project",
			value:   outside,
			want:    outside,
			wantErr: errs.ErrEnsureExpand,
		},
		{
			name:    "file outside project",
			value:   outsideFile,
			want:    outsideFile,
			wantErr: errs.ErrEnsureExpand,
		},
		{
			name:    "parent of project root",
			value:   root,
			want:    root,
			wantErr: errs.ErrEnsureExpand,
		},
		{
			name:    "nonexistent path",
			value:   filepath.Join(root, "missing"),
			want:    filepath.Join(root, "missing"),
			wantErr: errs.ErrEnsureExpand,
		},
		{
			name:    "nonexistent path inside project",
			value:   filepath.Join(project, "missing"),
			want:    filepath.Join(project, "missing"),
			wantErr: errs.ErrEnsureExpand,
		},
		{
			name:    "invalid path with whitespace",
			value:   "  " + outside + "  ",
			want:    outside,
			wantErr: errs.ErrEnsureExpand,
		},
		{
			name:    "empty path",
			value:   "",
			want:    "",
			wantErr: errs.ErrEnsureNotEmpty,
		},
		{
			name:    "whitespace only",
			value:   " \t\n ",
			want:    "",
			wantErr: errs.ErrEnsureNotEmpty,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := ctypes.RootFolder(tt.value)
			err := value.Resolve()

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"Resolve() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if string(value) != tt.want {
				t.Errorf(
					"Resolve() value = %q, want %q",
					value,
					tt.want,
				)
			}
		})
	}
}

func TestRootFolderResolveRelativePath(t *testing.T) {
	root := t.TempDir()

	project := filepath.Join(root, "project")
	context := filepath.Join(project, "capitulos")

	if err := os.MkdirAll(context, 0755); err != nil {
		t.Fatal(err)
	}

	marker := filepath.Join(project, ctypes.ProjectFile)

	if err := os.WriteFile(marker, []byte{}, 0644); err != nil {
		t.Fatal(err)
	}

	t.Chdir(root)

	tests := []string{
		"project",
		"./project",
		"project/capitulos",
		"./project/capitulos",
	}

	for _, path := range tests {
		t.Run(path, func(t *testing.T) {
			value := ctypes.RootFolder(path)

			if err := value.Resolve(); err != nil {
				t.Fatal(err)
			}

			if string(value) != project {
				t.Errorf(
					"Resolve() value = %q, want %q",
					value,
					project,
				)
			}
		})
	}
}

func TestRootFolderResolveInvalidMarker(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "project")
	marker := filepath.Join(project, ctypes.ProjectFile)

	if err := os.MkdirAll(marker, 0755); err != nil {
		t.Fatal(err)
	}

	value := ctypes.RootFolder(project)
	err := value.Resolve()

	if !errors.Is(err, errs.ErrEnsureExpand) {
		t.Errorf(
			"Resolve() error = %v, want %v",
			err,
			errs.ErrEnsureExpand,
		)
	}

	if string(value) != project {
		t.Errorf(
			"Resolve() value = %q, want %q",
			value,
			project,
		)
	}
}

func TestRootFolderResolveNearestProject(t *testing.T) {
	root := t.TempDir()

	outer := filepath.Join(root, "outer")
	inner := filepath.Join(outer, "inner")
	context := filepath.Join(inner, "capitulos")

	if err := os.MkdirAll(context, 0755); err != nil {
		t.Fatal(err)
	}

	for _, folder := range []string{outer, inner} {
		marker := filepath.Join(folder, ctypes.ProjectFile)

		if err := os.WriteFile(marker, []byte{}, 0644); err != nil {
			t.Fatal(err)
		}
	}

	value := ctypes.RootFolder(context)

	if err := value.Resolve(); err != nil {
		t.Fatal(err)
	}

	if string(value) != inner {
		t.Errorf(
			"Resolve() value = %q, want %q",
			value,
			inner,
		)
	}
}
