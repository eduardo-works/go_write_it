package files

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/eduardo-works/go_writeit/pkg/errs"
)

func TestReadFile(t *testing.T) {
	folder := t.TempDir()
	file := filepath.Join(folder, "test.md")

	if err := WriteFile(file, "\n\nHello world\n\n"); err != nil {
		t.Fatal(err)
	}

	content, err := ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	if content != "Hello world" {
		t.Errorf("expected %q, got %q", "Hello world", content)
	}
}

func TestReadFileNotExists(t *testing.T) {
	file := filepath.Join(t.TempDir(), "missing.md")

	_, err := ReadFile(file)

	if !errors.Is(err, errs.ErrFileRead) {
		t.Errorf("expected ErrFileRead, got %v", err)
	}
}

func TestReadFileIsFolder(t *testing.T) {
	folder := t.TempDir()

	_, err := ReadFile(folder)

	if !errors.Is(err, errs.ErrFileRead) {
		t.Errorf("expected ErrFileRead, got %v", err)
	}
}

func TestWriteFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "test.md")
	expected := "Hello world"

	if err := WriteFile(file, expected); err != nil {
		t.Fatal(err)
	}

	assertFileContent(t, file, expected)
}

func TestWriteFileEmpty(t *testing.T) {
	file := filepath.Join(t.TempDir(), "empty.md")

	if err := WriteFile(file, ""); err != nil {
		t.Fatal(err)
	}

	assertFileContent(t, file, "")
}

func TestWriteFileAlreadyExists(t *testing.T) {
	file := filepath.Join(t.TempDir(), "test.md")

	if err := WriteFile(file, "Original content"); err != nil {
		t.Fatal(err)
	}

	err := WriteFile(file, "New content")

	if !errors.Is(err, errs.ErrFileWrite) {
		t.Errorf("expected ErrFileWrite, got %v", err)
	}

	assertFileContent(t, file, "Original content")
}

func TestWriteFileParentNotExists(t *testing.T) {
	file := filepath.Join(
		t.TempDir(),
		"missing",
		"test.md",
	)

	err := WriteFile(file, "Hello world")

	if !errors.Is(err, errs.ErrFileWrite) {
		t.Errorf("expected ErrFileWrite, got %v", err)
	}

	assertFileNotExists(t, file)
}

func TestWriteFileIsFolder(t *testing.T) {
	folder := t.TempDir()

	err := WriteFile(folder, "Hello world")

	if !errors.Is(err, errs.ErrFileWrite) {
		t.Errorf("expected ErrFileWrite, got %v", err)
	}
}

func TestOverwriteFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "test.md")

	if err := WriteFile(file, "Original content"); err != nil {
		t.Fatal(err)
	}

	if err := OverwriteFile(file, "New"); err != nil {
		t.Fatal(err)
	}

	assertFileContent(t, file, "New")
}

func TestOverwriteFileNotExists(t *testing.T) {
	file := filepath.Join(t.TempDir(), "test.md")

	if err := OverwriteFile(file, "New content"); err != nil {
		t.Fatal(err)
	}

	assertFileContent(t, file, "New content")
}

func TestOverwriteFileEmpty(t *testing.T) {
	file := filepath.Join(t.TempDir(), "test.md")

	if err := WriteFile(file, "Original content"); err != nil {
		t.Fatal(err)
	}

	if err := OverwriteFile(file, ""); err != nil {
		t.Fatal(err)
	}

	assertFileContent(t, file, "")
}

func TestOverwriteFileParentNotExists(t *testing.T) {
	file := filepath.Join(
		t.TempDir(),
		"missing",
		"test.md",
	)

	err := OverwriteFile(file, "New content")

	if !errors.Is(err, errs.ErrFileWrite) {
		t.Errorf("expected ErrFileWrite, got %v", err)
	}

	assertFileNotExists(t, file)
}

func TestOverwriteFileIsFolder(t *testing.T) {
	folder := t.TempDir()

	err := OverwriteFile(folder, "New content")

	if !errors.Is(err, errs.ErrFileWrite) {
		t.Errorf("expected ErrFileWrite, got %v", err)
	}
}

func TestWriteFileUnimportant(t *testing.T) {
	file := filepath.Join(t.TempDir(), "test.md")

	WriteFileUnimportant(file, "Hello world")

	assertFileContent(t, file, "Hello world")
}

func TestWriteFileUnimportantAlreadyExists(t *testing.T) {
	file := filepath.Join(t.TempDir(), "test.md")

	if err := WriteFile(file, "Original content"); err != nil {
		t.Fatal(err)
	}

	WriteFileUnimportant(file, "New content")

	assertFileContent(t, file, "Original content")
}

func TestWriteFileUnimportantParentNotExists(t *testing.T) {
	file := filepath.Join(
		t.TempDir(),
		"missing",
		"test.md",
	)

	WriteFileUnimportant(file, "Hello world")

	assertFileNotExists(t, file)
}

func assertFileContent(t *testing.T, file, expected string) {
	t.Helper()

	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != expected {
		t.Errorf("expected %q, got %q", expected, string(data))
	}
}

func assertFileNotExists(t *testing.T, file string) {
	t.Helper()

	_, err := os.Lstat(file)

	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected file not to exist: %q, got %v", file, err)
	}
}
