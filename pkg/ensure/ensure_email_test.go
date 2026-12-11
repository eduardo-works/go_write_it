package ensure_test

import (
	"errors"
	"testing"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

func TestEmail(t *testing.T) {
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
			name:  "valid email",
			value: "user@example.com",
			want:  "user@example.com",
		},
		{
			name:  "surrounding whitespace",
			value: "  user@example.com  ",
			want:  "user@example.com",
		},
		{
			name:  "tabs and newlines",
			value: "\tuser@example.com\n",
			want:  "user@example.com",
		},
		{
			name:  "uppercase email",
			value: "User@Example.COM",
			want:  "User@Example.COM",
		},
		{
			name:  "email with subdomain",
			value: "user@mail.example.com",
			want:  "user@mail.example.com",
		},
		{
			name:  "email with plus addressing",
			value: "user+tag@example.com",
			want:  "user+tag@example.com",
		},
		{
			name:  "email with dots",
			value: "first.last@example.com",
			want:  "first.last@example.com",
		},
		{
			name:  "email with display name",
			value: "John Doe <user@example.com>",
			want:  "user@example.com",
		},
		{
			name:  "email with quoted display name",
			value: `"John Doe" <user@example.com>`,
			want:  "user@example.com",
		},
		{
			name:  "email with angle brackets",
			value: "<user@example.com>",
			want:  "user@example.com",
		},
		{
			name:    "missing at sign",
			value:   "user.example.com",
			want:    "user.example.com",
			wantErr: errs.ErrEnsureEmail,
		},
		{
			name:    "missing local part",
			value:   "@example.com",
			want:    "@example.com",
			wantErr: errs.ErrEnsureEmail,
		},
		{
			name:    "missing domain",
			value:   "user@",
			want:    "user@",
			wantErr: errs.ErrEnsureEmail,
		},
		{
			name:    "multiple at signs",
			value:   "user@@example.com",
			want:    "user@@example.com",
			wantErr: errs.ErrEnsureEmail,
		},
		{
			name:    "internal whitespace",
			value:   "user name@example.com",
			want:    "user name@example.com",
			wantErr: errs.ErrEnsureEmail,
		},
		{
			name:    "whitespace in domain",
			value:   "user@exam ple.com",
			want:    "user@exam ple.com",
			wantErr: errs.ErrEnsureEmail,
		},
		{
			name:    "consecutive dots",
			value:   "user..name@example.com",
			want:    "user..name@example.com",
			wantErr: errs.ErrEnsureEmail,
		},
		{
			name:    "multiple email addresses",
			value:   "user@example.com, other@example.com",
			want:    "user@example.com, other@example.com",
			wantErr: errs.ErrEnsureEmail,
		},
		{
			name:    "invalid email with surrounding whitespace",
			value:   "  invalid  ",
			want:    "invalid",
			wantErr: errs.ErrEnsureEmail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := tt.value
			err := ensure.Email(&value)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"Email() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if value != tt.want {
				t.Errorf(
					"Email() value = %q, want %q",
					value,
					tt.want,
				)
			}
		})
	}
}
