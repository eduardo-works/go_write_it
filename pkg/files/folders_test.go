package files

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/eduardo-works/go_writeit/pkg/errs"
)

func TestCreateFolder(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "project")

	if err := CreateFolder(folder); err != nil {
		t.Fatal(err)
	}

	assertFolderExists(t, folder)
}

func TestCreateFolderAlreadyExists(t *testing.T) {
	folder := t.TempDir()

	if err := CreateFolder(folder); err != nil {
		t.Fatal(err)
	}

	assertFolderExists(t, folder)
}

func TestCreateFolderParentNotExists(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "missing")
	folder := filepath.Join(parent, "project")

	err := CreateFolder(folder)

	if !errors.Is(err, errs.ErrFolderCreate) {
		t.Errorf("expected ErrFolderCreate, got %v", err)
	}

	assertFileNotExists(t, parent)
	assertFileNotExists(t, folder)
}

func TestCreateFolderIsFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "project")

	if err := WriteFile(file, "Original content"); err != nil {
		t.Fatal(err)
	}

	err := CreateFolder(file)

	if !errors.Is(err, errs.ErrFolderCreate) {
		t.Errorf("expected ErrFolderCreate, got %v", err)
	}

	assertFileContent(t, file, "Original content")
}

func TestCreateFolderParentIsFile(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "parent")

	if err := WriteFile(parent, "Original content"); err != nil {
		t.Fatal(err)
	}

	folder := filepath.Join(parent, "project")

	err := CreateFolder(folder)

	if !errors.Is(err, errs.ErrFolderCreate) {
		t.Errorf("expected ErrFolderCreate, got %v", err)
	}

	assertFileContent(t, parent, "Original content")
}

func TestCreateFolderEmptyPath(t *testing.T) {
	err := CreateFolder("")

	if !errors.Is(err, errs.ErrFolderCreate) {
		t.Errorf("expected ErrFolderCreate, got %v", err)
	}
}

func TestCreateFolderPreservesContent(t *testing.T) {
	folder := t.TempDir()
	file := filepath.Join(folder, "chapter.md")

	if err := WriteFile(file, "Original content"); err != nil {
		t.Fatal(err)
	}

	if err := CreateFolder(folder); err != nil {
		t.Fatal(err)
	}

	assertFileContent(t, file, "Original content")
}

func assertFolderExists(t *testing.T, folder string) {
	t.Helper()

	info, err := os.Stat(folder)
	if err != nil {
		t.Fatal(err)
	}

	if !info.IsDir() {
		t.Errorf("expected a directory: %q", folder)
	}
}
