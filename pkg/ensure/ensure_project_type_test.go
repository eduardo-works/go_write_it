package ensure_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

func TestProjectType(t *testing.T) {
	tests := []struct {
		name    string
		value   ctypes.ProjectType
		want    ctypes.ProjectType
		wantErr error
	}{
		{
			name:  "standalone",
			value: ctypes.PTStandalone,
			want:  ctypes.PTStandalone,
		},
		{
			name:  "chaptered",
			value: ctypes.PTChaptered,
			want:  ctypes.PTChaptered,
		},
		{
			name:  "parted",
			value: ctypes.PTParted,
			want:  ctypes.PTParted,
		},
		{
			name:  "surrounding whitespace",
			value: "  standalone  ",
			want:  ctypes.PTStandalone,
		},
		{
			name:  "tabs and newlines",
			value: "\tparted\n",
			want:  ctypes.PTParted,
		},
		{
			name:    "invalid project type",
			value:   "invalid",
			want:    ctypes.PTStandalone,
			wantErr: errs.ErrEnsureProjectType,
		},
		{
			name:    "empty project type",
			value:   "",
			want:    ctypes.PTStandalone,
			wantErr: errs.ErrEnsureProjectType,
		},
		{
			name:    "whitespace only",
			value:   "   ",
			want:    ctypes.PTStandalone,
			wantErr: errs.ErrEnsureProjectType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := tt.value
			err := ensure.ProjectType(&value)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"ProjectType() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if value != tt.want {
				t.Errorf(
					"ProjectType() value = %q, want %q",
					value,
					tt.want,
				)
			}
		})
	}
}

func TestPartsAndProjectType(t *testing.T) {
	tests := []struct {
		name        string
		projectType ctypes.ProjectType
		parts       int
		wantType    ctypes.ProjectType
		wantParts   int
		wantErr     error
	}{
		{
			name:        "standalone without parts",
			projectType: ctypes.PTStandalone,
			parts:       0,
			wantType:    ctypes.PTStandalone,
			wantParts:   0,
		},
		{
			name:        "chaptered without parts",
			projectType: ctypes.PTChaptered,
			parts:       0,
			wantType:    ctypes.PTChaptered,
			wantParts:   0,
		},
		{
			name:        "parted with parts",
			projectType: ctypes.PTParted,
			parts:       3,
			wantType:    ctypes.PTParted,
			wantParts:   3,
		},
		{
			name:        "standalone with parts becomes parted",
			projectType: ctypes.PTStandalone,
			parts:       3,
			wantType:    ctypes.PTParted,
			wantParts:   3,
		},
		{
			name:        "chaptered with parts becomes parted",
			projectType: ctypes.PTChaptered,
			parts:       3,
			wantType:    ctypes.PTParted,
			wantParts:   3,
		},
		{
			name:        "invalid type with parts becomes parted",
			projectType: "invalid",
			parts:       3,
			wantType:    ctypes.PTParted,
			wantParts:   3,
		},
		{
			name:        "empty type with parts becomes parted",
			projectType: "",
			parts:       3,
			wantType:    ctypes.PTParted,
			wantParts:   3,
		},
		{
			name:        "minimum positive number of parts",
			projectType: ctypes.PTStandalone,
			parts:       1,
			wantType:    ctypes.PTParted,
			wantParts:   1,
		},
		{
			name:        "maximum number of parts",
			projectType: ctypes.PTParted,
			parts:       99,
			wantType:    ctypes.PTParted,
			wantParts:   99,
		},
		{
			name:        "parted without parts",
			projectType: ctypes.PTParted,
			parts:       0,
			wantType:    ctypes.PTParted,
			wantParts:   0,
			wantErr:     errs.ErrEnsurePartsNotZero,
		},
		{
			name:        "invalid type without parts",
			projectType: "invalid",
			parts:       0,
			wantType:    ctypes.PTStandalone,
			wantParts:   0,
			wantErr:     errs.ErrEnsureProjectType,
		},
		{
			name:        "empty type without parts",
			projectType: "",
			parts:       0,
			wantType:    ctypes.PTStandalone,
			wantParts:   0,
			wantErr:     errs.ErrEnsureProjectType,
		},
		{
			name:        "normalize type without parts",
			projectType: "  chaptered  ",
			parts:       0,
			wantType:    ctypes.PTChaptered,
			wantParts:   0,
		},
		{
			name:        "normalize parted without parts",
			projectType: "  parted  ",
			parts:       0,
			wantType:    ctypes.PTParted,
			wantParts:   0,
			wantErr:     errs.ErrEnsurePartsNotZero,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projectType := tt.projectType
			parts := tt.parts

			err := ensure.PartsAndProjectType(&projectType, &parts)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"PartsAndProjectType() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if projectType != tt.wantType {
				t.Errorf(
					"project type = %q, want %q",
					projectType,
					tt.wantType,
				)
			}

			if parts != tt.wantParts {
				t.Errorf(
					"parts = %d, want %d",
					parts,
					tt.wantParts,
				)
			}
		})
	}
}

func TestPartsAndProjectTypeLimit(t *testing.T) {
	for _, parts := range []int{100, 101, 1000} {
		projectType := ctypes.PTStandalone
		value := parts

		err := ensure.PartsAndProjectType(&projectType, &value)

		if err == nil {
			t.Errorf(
				"PartsAndProjectType() accepted %d parts",
				parts,
			)
		}

		if projectType != ctypes.PTStandalone {
			t.Errorf(
				"project type = %q, want %q",
				projectType,
				ctypes.PTStandalone,
			)
		}
	}
}

func TestIndexAndProjectType(t *testing.T) {
	tests := []struct {
		name        string
		projectType ctypes.ProjectType
		index       int
		wantErr     error
	}{
		{
			name:        "standalone with zero index",
			projectType: "standalone",
			index:       0,
		},
		{
			name:        "standalone with positive index",
			projectType: "standalone",
			index:       1,
			wantErr:     errs.ErrEnsureIndexZero,
		},
		{
			name:        "chaptered with positive index",
			projectType: "chaptered",
			index:       1,
		},
		{
			name:        "chaptered with zero index",
			projectType: "chaptered",
			index:       0,
			wantErr:     errs.ErrEnsureIndexNotZero,
		},
		{
			name:        "parted with positive index",
			projectType: "parted",
			index:       1,
		},
		{
			name:        "parted with zero index",
			projectType: "parted",
			index:       0,
			wantErr:     errs.ErrEnsureIndexNotZero,
		},
		{
			name:        "chaptered with large index",
			projectType: "chaptered",
			index:       9999,
		},
		{
			name:        "parted with large index",
			projectType: "parted",
			index:       9999,
		},
		{
			name:        "project type with surrounding spaces",
			projectType: "  chaptered  ",
			index:       1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projectType := tt.projectType
			index := tt.index

			err := ensure.IndexAndProjectType(&projectType, &index)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if index != tt.index {
				t.Errorf("expected index %d, got %d", tt.index, index)
			}

			if err == nil {
				expected := ctypes.ProjectType(
					strings.TrimSpace(string(tt.projectType)),
				)

				if projectType != expected {
					t.Errorf("expected project type %q, got %q", expected, projectType)
				}
			}
		})
	}
}
