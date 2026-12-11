package ctypes_test

import (
	"testing"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
)

func TestProjectTypeTrim(t *testing.T) {
	tests := []struct {
		name  string
		value ctypes.ProjectType
		want  ctypes.ProjectType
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
			name:  "leading whitespace",
			value: "  standalone",
			want:  ctypes.PTStandalone,
		},
		{
			name:  "trailing whitespace",
			value: "chaptered  ",
			want:  ctypes.PTChaptered,
		},
		{
			name:  "surrounding whitespace",
			value: "  parted  ",
			want:  ctypes.PTParted,
		},
		{
			name:  "tabs and newlines",
			value: "\t\nstandalone\r\n",
			want:  ctypes.PTStandalone,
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
		{
			name:  "invalid value",
			value: "  invalid  ",
			want:  "invalid",
		},
		{
			name:  "uppercase value",
			value: "  STANDALONE  ",
			want:  "STANDALONE",
		},
		{
			name:  "internal whitespace",
			value: "  stand alone  ",
			want:  "stand alone",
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

func TestProjectTypeChecks(t *testing.T) {
	tests := []struct {
		name           string
		value          ctypes.ProjectType
		wantStandalone bool
		wantChaptered  bool
		wantParted     bool
		wantValid      bool
	}{
		{
			name:           "standalone",
			value:          ctypes.PTStandalone,
			wantStandalone: true,
			wantValid:      true,
		},
		{
			name:          "chaptered",
			value:         ctypes.PTChaptered,
			wantChaptered: true,
			wantValid:     true,
		},
		{
			name:       "parted",
			value:      ctypes.PTParted,
			wantParted: true,
			wantValid:  true,
		},
		{
			name:  "empty value",
			value: "",
		},
		{
			name:  "invalid value",
			value: "invalid",
		},
		{
			name:  "uppercase standalone",
			value: "STANDALONE",
		},
		{
			name:  "uppercase chaptered",
			value: "CHAPTERED",
		},
		{
			name:  "uppercase parted",
			value: "PARTED",
		},
		{
			name:  "mixed case",
			value: "Standalone",
		},
		{
			name:  "leading whitespace",
			value: " standalone",
		},
		{
			name:  "trailing whitespace",
			value: "chaptered ",
		},
		{
			name:  "surrounding whitespace",
			value: " parted ",
		},
		{
			name:  "whitespace only",
			value: " \t\n ",
		},
		{
			name:  "partial value",
			value: "stand",
		},
		{
			name:  "internal whitespace",
			value: "stand alone",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.value.IsStandalone(); got != tt.wantStandalone {
				t.Errorf(
					"IsStandalone() = %t, want %t",
					got,
					tt.wantStandalone,
				)
			}

			if got := tt.value.IsChaptered(); got != tt.wantChaptered {
				t.Errorf(
					"IsChaptered() = %t, want %t",
					got,
					tt.wantChaptered,
				)
			}

			if got := tt.value.IsParted(); got != tt.wantParted {
				t.Errorf(
					"IsParted() = %t, want %t",
					got,
					tt.wantParted,
				)
			}

			if got := tt.value.IsValid(); got != tt.wantValid {
				t.Errorf(
					"IsValid() = %t, want %t",
					got,
					tt.wantValid,
				)
			}
		})
	}
}
