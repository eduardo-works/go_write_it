package ensure_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

func TestExists(t *testing.T) {
	root := t.TempDir()

	file := filepath.Join(root, "test.txt")
	if err := os.WriteFile(file, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{
			name: "existing folder",
			path: root,
		},
		{
			name: "existing file",
			path: file,
		},
		{
			name:    "nonexistent path",
			path:    filepath.Join(root, "missing"),
			wantErr: true,
		},
		{
			name:    "empty path",
			path:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.path
			err := ensure.Exists(&path)

			if (err != nil) != tt.wantErr {
				t.Fatalf("Exists() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsFolder(t *testing.T) {
	root := t.TempDir()

	file := filepath.Join(root, "test.txt")
	if err := os.WriteFile(file, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{
			name: "existing folder",
			path: root,
		},
		{
			name:    "existing file",
			path:    file,
			wantErr: true,
		},
		{
			name:    "nonexistent folder",
			path:    filepath.Join(root, "missing"),
			wantErr: true,
		},
		{
			name:    "empty path",
			path:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.path
			err := ensure.IsFolder(&path)

			if (err != nil) != tt.wantErr {
				t.Fatalf("IsFolder() error = %v, wantErr = %v", err, tt.wantErr)
			}

			if tt.path == file && err != errs.ErrEnsureFolder {
				t.Errorf(
					"IsFolder() error = %v, want %v",
					err,
					errs.ErrEnsureFolder,
				)
			}
		})
	}
}

func TestParentExists(t *testing.T) {
	root := t.TempDir()

	file := filepath.Join(root, "test.txt")
	if err := os.WriteFile(file, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	folder := filepath.Join(root, "folder")
	if err := os.Mkdir(folder, 0755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{
			name: "existing file with existing parent",
			path: file,
		},
		{
			name: "existing folder with existing parent",
			path: folder,
		},
		{
			name: "nonexistent path with existing parent",
			path: filepath.Join(root, "missing"),
		},
		{
			name:    "nonexistent parent",
			path:    filepath.Join(root, "missing", "child"),
			wantErr: true,
		},
		{
			name:    "parent is a file",
			path:    filepath.Join(file, "child"),
			wantErr: true,
		},
		{
			name:    "empty path",
			path:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.path
			err := ensure.ParentExists(&path)

			if (err != nil) != tt.wantErr {
				t.Fatalf(
					"ParentExists() error = %v, wantErr = %v",
					err,
					tt.wantErr,
				)
			}
		})
	}
}

func TestPathNormalization(t *testing.T) {
	root := t.TempDir()

	tests := []struct {
		name string
		fn   func(*string) error
	}{
		{
			name: "Exists",
			fn:   ensure.Exists,
		},
		{
			name: "IsFolder",
			fn:   ensure.IsFolder,
		},
		{
			name: "ParentExists",
			fn:   ensure.ParentExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := root + string(filepath.Separator) + "."

			if err := tt.fn(&path); err != nil {
				t.Fatal(err)
			}

			if path != root {
				t.Errorf(
					"normalized path = %q, want %q",
					path,
					root,
				)
			}
		})
	}
}
