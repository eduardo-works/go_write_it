package ensure_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

func TestResourceFolder(t *testing.T) {
	testProjectFolders(
		t,
		ensure.ResourceFolder,
		errs.ErrEnsureResourceFolder,
		true,
		false,
	)
}

func TestContextFolder(t *testing.T) {
	testProjectFolders(
		t,
		ensure.ContextFolder,
		errs.ErrEnsureContextFolder,
		false,
		true,
	)
}

func TestProjectFolder(t *testing.T) {
	testProjectFolders(
		t,
		ensure.ProjectFolder,
		errs.ErrEnsureProjectFolder,
		true,
		true,
	)
}

func testProjectFolders(
	t *testing.T,
	fn func(*string) error,
	matchErr error,
	acceptResource bool,
	acceptContext bool,
) {
	t.Helper()

	root := t.TempDir()

	tests := []struct {
		name  string
		valid bool
	}{
		{name: "meta", valid: acceptResource},
		{name: "prompts", valid: acceptResource},
		{name: "texto", valid: acceptContext},
		{name: "capitulos", valid: acceptContext},
		{name: "parte_01", valid: acceptContext},
		{name: "parte_09", valid: acceptContext},
		{name: "parte_10", valid: acceptContext},
		{name: "parte_50", valid: acceptContext},
		{name: "parte_99", valid: acceptContext},
		{name: "parte_00"},
		{name: "parte_100"},
		{name: "parte_001"},
		{name: "parte_1"},
		{name: "parte_-1"},
		{name: "parte_ab"},
		{name: "parte_"},
		{name: "unknown"},
		{name: "META"},
		{name: "Prompts"},
		{name: "TEXTO"},
		{name: "Capitulos"},
		{name: "Parte_01"},
		{name: "my project"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			folder := filepath.Join(root, tt.name)

			if err := os.Mkdir(folder, 0755); err != nil {
				t.Fatal(err)
			}

			value := folder
			err := fn(&value)

			var wantErr error

			if !tt.valid {
				wantErr = matchErr
			}

			if !errors.Is(err, wantErr) {
				t.Errorf(
					"error = %v, want %v",
					err,
					wantErr,
				)
			}

			if value != folder {
				t.Errorf(
					"value = %q, want %q",
					value,
					folder,
				)
			}
		})
	}
}

func TestProjectFolderNormalization(t *testing.T) {
	root := t.TempDir()

	resource := filepath.Join(root, "meta")
	context := filepath.Join(root, "capitulos")

	for _, folder := range []string{resource, context} {
		if err := os.Mkdir(folder, 0755); err != nil {
			t.Fatal(err)
		}
	}

	t.Chdir(root)

	tests := []struct {
		name  string
		fn    func(*string) error
		value string
		want  string
	}{
		{
			name:  "resource with whitespace",
			fn:    ensure.ResourceFolder,
			value: "  " + resource + "  ",
			want:  resource,
		},
		{
			name:  "context with whitespace",
			fn:    ensure.ContextFolder,
			value: "\t" + context + "\n",
			want:  context,
		},
		{
			name:  "project with whitespace",
			fn:    ensure.ProjectFolder,
			value: "  " + resource + "  ",
			want:  resource,
		},
		{
			name:  "resource with trailing separator",
			fn:    ensure.ResourceFolder,
			value: resource + string(filepath.Separator),
			want:  resource,
		},
		{
			name:  "context with current directory component",
			fn:    ensure.ContextFolder,
			value: context + string(filepath.Separator) + ".",
			want:  context,
		},
		{
			name:  "relative resource folder",
			fn:    ensure.ResourceFolder,
			value: "meta",
			want:  resource,
		},
		{
			name:  "relative context folder",
			fn:    ensure.ContextFolder,
			value: "capitulos",
			want:  context,
		},
		{
			name:  "relative project folder",
			fn:    ensure.ProjectFolder,
			value: "./meta",
			want:  resource,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := tt.value

			if err := tt.fn(&value); err != nil {
				t.Fatal(err)
			}

			if value != tt.want {
				t.Errorf(
					"value = %q, want %q",
					value,
					tt.want,
				)
			}
		})
	}
}

func TestProjectFolderInvalidPaths(t *testing.T) {
	root := t.TempDir()

	file := filepath.Join(root, "meta")

	if err := os.WriteFile(file, []byte{}, 0644); err != nil {
		t.Fatal(err)
	}

	functions := []struct {
		name string
		fn   func(*string) error
	}{
		{
			name: "ResourceFolder",
			fn:   ensure.ResourceFolder,
		},
		{
			name: "ContextFolder",
			fn:   ensure.ContextFolder,
		},
		{
			name: "ProjectFolder",
			fn:   ensure.ProjectFolder,
		},
	}

	tests := []struct {
		name  string
		value string
	}{
		{
			name:  "empty path",
			value: "",
		},
		{
			name:  "whitespace only",
			value: " \t\n ",
		},
		{
			name:  "nonexistent parent",
			value: filepath.Join(root, "missing", "meta"),
		},
		{
			name:  "parent is a file",
			value: filepath.Join(file, "capitulos"),
		},
	}

	for _, function := range functions {
		t.Run(function.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					value := tt.value

					if err := function.fn(&value); err == nil {
						t.Errorf(
							"expected error for path %q",
							tt.value,
						)
					}
				})
			}
		})
	}
}
