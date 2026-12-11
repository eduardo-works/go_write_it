package ensure_test

import (
	"errors"
	"testing"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

func TestPhone(t *testing.T) {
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
			name:  "national number",
			value: "937722710",
			want:  "937 722 710",
		},
		{
			name:  "formatted national number",
			value: "937 722 710",
			want:  "937 722 710",
		},
		{
			name:  "irregular whitespace",
			value: "9377 22 710",
			want:  "937 722 710",
		},
		{
			name:  "surrounding whitespace",
			value: "  937722710  ",
			want:  "937 722 710",
		},
		{
			name:  "tabs and newlines",
			value: "\t937\n722\t710\n",
			want:  "937 722 710",
		},
		{
			name:  "international number",
			value: "+351937722710",
			want:  "+351 937 722 710",
		},
		{
			name:  "formatted international number",
			value: "+351 937 722 710",
			want:  "+351 937 722 710",
		},
		{
			name:  "two-digit prefix",
			value: "+34937722710",
			want:  "+34 937 722 710",
		},
		{
			name:  "one-digit prefix",
			value: "+1937722710",
			want:  "+1 937 722 710",
		},
		{
			name:  "whitespace after plus sign",
			value: "+ 351 937722710",
			want:  "+351 937 722 710",
		},
		{
			name:  "three digits without prefix",
			value: "123",
			want:  "123",
		},
		{
			name:  "six digits without prefix",
			value: "123456",
			want:  "123 456",
		},
		{
			name:  "leading zeros",
			value: "001002003",
			want:  "001 002 003",
		},
		{
			name:    "invalid number length",
			value:   "12345678",
			want:    "12345678",
			wantErr: errs.ErrEnsurePhone,
		},
		{
			name:    "single digit without prefix",
			value:   "1",
			want:    "1",
			wantErr: errs.ErrEnsurePhone,
		},
		{
			name:    "two digits without prefix",
			value:   "12",
			want:    "12",
			wantErr: errs.ErrEnsurePhone,
		},
		{
			name:    "letters",
			value:   "937ABC710",
			want:    "937ABC710",
			wantErr: errs.ErrEnsurePhone,
		},
		{
			name:    "hyphens",
			value:   "937-722-710",
			want:    "937-722-710",
			wantErr: errs.ErrEnsurePhone,
		},
		{
			name:    "parentheses",
			value:   "(351) 937722710",
			want:    "(351) 937722710",
			wantErr: errs.ErrEnsurePhone,
		},
		{
			name:    "multiple plus signs",
			value:   "++351937722710",
			want:    "++351937722710",
			wantErr: errs.ErrEnsurePhone,
		},
		{
			name:    "misplaced plus sign",
			value:   "351+937722710",
			want:    "351+937722710",
			wantErr: errs.ErrEnsurePhone,
		},
		{
			name:    "plus sign only",
			value:   "+",
			want:    "+",
			wantErr: errs.ErrEnsurePhone,
		},
		{
			name:    "negative number",
			value:   "-937722710",
			want:    "-937722710",
			wantErr: errs.ErrEnsurePhone,
		},
		{
			name:    "invalid value with surrounding whitespace",
			value:   "  invalid  ",
			want:    "invalid",
			wantErr: errs.ErrEnsurePhone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := tt.value
			err := ensure.Phone(&value)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"Phone() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if value != tt.want {
				t.Errorf(
					"Phone() value = %q, want %q",
					value,
					tt.want,
				)
			}
		})
	}
}
