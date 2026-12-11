package layout_test

import (
	"fmt"
	"testing"

	"github.com/eduardo-works/go_writeit/pkg/layout"
)

func TestKeyGet(t *testing.T) {
	tests := []struct {
		name string
		key  layout.Key
		args []any
		want string
	}{
		{
			name: "meta",
			key:  layout.FLDMeta,
			want: "meta",
		},
		{
			name: "prompts",
			key:  layout.FLDPrompts,
			want: "prompts",
		},
		{
			name: "standalone",
			key:  layout.FLDStandalone,
			want: "texto",
		},
		{
			name: "chaptered",
			key:  layout.FLDChaptered,
			want: "capitulos",
		},
		{
			name: "parted without arguments",
			key:  layout.FLDParted,
			want: "parte_%02d",
		},
		{
			name: "first part",
			key:  layout.FLDParted,
			args: []any{1},
			want: "parte_01",
		},
		{
			name: "single-digit part",
			key:  layout.FLDParted,
			args: []any{9},
			want: "parte_09",
		},
		{
			name: "double-digit part",
			key:  layout.FLDParted,
			args: []any{10},
			want: "parte_10",
		},
		{
			name: "last part",
			key:  layout.FLDParted,
			args: []any{99},
			want: "parte_99",
		},
		{
			name: "zero part",
			key:  layout.FLDParted,
			args: []any{0},
			want: "parte_00",
		},
		{
			name: "part above limit",
			key:  layout.FLDParted,
			args: []any{100},
			want: "parte_100",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := tt.key.Get(tt.args...)

			if value != tt.want {
				t.Errorf(
					"Get() = %q, want %q",
					value,
					tt.want,
				)
			}
		})
	}
}

func TestKeyGetUnknown(t *testing.T) {
	defer func() {
		value := recover()

		if value == nil {
			t.Fatal("Get() did not panic for an unknown key")
		}

		want := `unknown layout key: "unknown"`

		if fmt.Sprint(value) != want {
			t.Errorf(
				"Get() panic = %q, want %q",
				value,
				want,
			)
		}
	}()

	layout.Key("unknown").Get()
}

func TestMatches(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "meta", want: true},
		{name: "prompts", want: true},
		{name: "texto", want: true},
		{name: "capitulos", want: true},
		{name: "parte_01", want: true},
		{name: "parte_50", want: true},
		{name: "parte_99", want: true},
		{name: "parte_00", want: false},
		{name: "parte_100", want: false},
		{name: "parte_1", want: false},
		{name: "unknown", want: false},
		{name: "", want: false},
		{name: " meta ", want: false},
		{name: "META", want: false},
		{name: "project/meta", want: false},
		{name: "meta/", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := layout.Matches(tt.name)

			if value != tt.want {
				t.Errorf(
					"Matches(%q) = %t, want %t",
					tt.name,
					value,
					tt.want,
				)
			}
		})
	}
}

func TestMatchesFolder(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "meta", want: true},
		{name: "prompts", want: true},
		{name: "texto", want: true},
		{name: "capitulos", want: true},
		{name: "parte_01", want: true},
		{name: "parte_99", want: true},
		{name: "parte_00", want: false},
		{name: "parte_100", want: false},
		{name: "parte_001", want: false},
		{name: "parte_1", want: false},
		{name: "parte_", want: false},
		{name: "parte_ab", want: false},
		{name: "parte_%02d", want: false},
		{name: "unknown", want: false},
		{name: "", want: false},
		{name: "META", want: false},
		{name: " texto ", want: false},
		{name: "project/texto", want: false},
		{name: "texto/", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := layout.MatchesFolder(tt.name)

			if value != tt.want {
				t.Errorf(
					"MatchesFolder(%q) = %t, want %t",
					tt.name,
					value,
					tt.want,
				)
			}
		})
	}
}

func TestMatchesResource(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "meta", want: true},
		{name: "prompts", want: true},
		{name: "texto", want: false},
		{name: "capitulos", want: false},
		{name: "parte_01", want: false},
		{name: "parte_99", want: false},
		{name: "unknown", want: false},
		{name: "", want: false},
		{name: "META", want: false},
		{name: "Prompts", want: false},
		{name: " meta ", want: false},
		{name: "project/meta", want: false},
		{name: "meta/", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := layout.MatchesResource(tt.name)

			if value != tt.want {
				t.Errorf(
					"MatchesResource(%q) = %t, want %t",
					tt.name,
					value,
					tt.want,
				)
			}
		})
	}
}

func TestMatchesContext(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "texto", want: true},
		{name: "capitulos", want: true},
		{name: "parte_01", want: true},
		{name: "parte_09", want: true},
		{name: "parte_10", want: true},
		{name: "parte_99", want: true},
		{name: "meta", want: false},
		{name: "prompts", want: false},
		{name: "parte_00", want: false},
		{name: "parte_100", want: false},
		{name: "parte_001", want: false},
		{name: "parte_1", want: false},
		{name: "parte_-1", want: false},
		{name: "parte_", want: false},
		{name: "parte_ab", want: false},
		{name: "parte_%02d", want: false},
		{name: "unknown", want: false},
		{name: "", want: false},
		{name: "TEXTO", want: false},
		{name: "Parte_01", want: false},
		{name: " parte_01 ", want: false},
		{name: "project/parte_01", want: false},
		{name: "parte_01/", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := layout.MatchesContext(tt.name)

			if value != tt.want {
				t.Errorf(
					"MatchesContext(%q) = %t, want %t",
					tt.name,
					value,
					tt.want,
				)
			}
		})
	}
}

func TestMatchesAllParts(t *testing.T) {
	for i := 1; i <= 99; i++ {
		name := fmt.Sprintf("parte_%02d", i)

		t.Run(name, func(t *testing.T) {
			if !layout.Matches(name) {
				t.Errorf("Matches(%q) = false", name)
			}

			if !layout.MatchesFolder(name) {
				t.Errorf("MatchesFolder(%q) = false", name)
			}

			if !layout.MatchesContext(name) {
				t.Errorf("MatchesContext(%q) = false", name)
			}

			if layout.MatchesResource(name) {
				t.Errorf("MatchesResource(%q) = true", name)
			}
		})
	}
}
