package ensure_test

import (
	"errors"
	"testing"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

func TestNotEmpty(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{
			name:  "nonempty value",
			value: "hello",
			want:  "hello",
		},
		{
			name:  "leading whitespace",
			value: "  hello",
			want:  "hello",
		},
		{
			name:  "trailing whitespace",
			value: "hello  ",
			want:  "hello",
		},
		{
			name:  "surrounding whitespace",
			value: "  hello  ",
			want:  "hello",
		},
		{
			name:  "internal whitespace",
			value: "  hello world  ",
			want:  "hello world",
		},
		{
			name:  "tabs and newlines",
			value: "\t\nhello\n\t",
			want:  "hello",
		},
		{
			name:    "empty value",
			value:   "",
			want:    "",
			wantErr: errs.ErrEnsureNotEmpty,
		},
		{
			name:    "whitespace only",
			value:   "   ",
			want:    "",
			wantErr: errs.ErrEnsureNotEmpty,
		},
		{
			name:    "tabs and newlines only",
			value:   "\t\n\r",
			want:    "",
			wantErr: errs.ErrEnsureNotEmpty,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := tt.value
			err := ensure.NotEmpty(&value)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"NotEmpty() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if value != tt.want {
				t.Errorf(
					"NotEmpty() value = %q, want %q",
					value,
					tt.want,
				)
			}
		})
	}
}

func TestEmpty(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{
			name:  "empty value",
			value: "",
			want:  "",
		},
		{
			name:  "whitespace only",
			value: "   ",
			want:  "",
		},
		{
			name:  "tabs and newlines only",
			value: "\t\n\r",
			want:  "",
		},
		{
			name:    "nonempty value",
			value:   "hello",
			want:    "",
			wantErr: errs.ErrEnsureEmpty,
		},
		{
			name:    "surrounding whitespace",
			value:   "  hello  ",
			want:    "",
			wantErr: errs.ErrEnsureEmpty,
		},
		{
			name:    "internal whitespace",
			value:   "hello world",
			want:    "",
			wantErr: errs.ErrEnsureEmpty,
		},
		{
			name:    "tabs and newlines",
			value:   "\t\nhello\n\t",
			want:    "",
			wantErr: errs.ErrEnsureEmpty,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := tt.value
			err := ensure.Empty(&value)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"Empty() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if value != tt.want {
				t.Errorf(
					"Empty() value = %q, want %q",
					value,
					tt.want,
				)
			}
		})
	}
}
