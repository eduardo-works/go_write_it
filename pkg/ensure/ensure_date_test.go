package ensure_test

import (
	"errors"
	"testing"
	"time"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

func TestDate(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{
			name:  "valid date",
			value: "2026-12-11",
			want:  "2026-12-11",
		},
		{
			name:  "surrounding whitespace",
			value: "  2026-12-11  ",
			want:  "2026-12-11",
		},
		{
			name:  "tabs and newlines",
			value: "\t2026-12-11\n",
			want:  "2026-12-11",
		},
		{
			name:  "first day of year",
			value: "2026-01-01",
			want:  "2026-01-01",
		},
		{
			name:  "last day of year",
			value: "2026-12-31",
			want:  "2026-12-31",
		},
		{
			name:  "valid leap year",
			value: "2024-02-29",
			want:  "2024-02-29",
		},
		{
			name:  "valid century leap year",
			value: "2000-02-29",
			want:  "2000-02-29",
		},
		{
			name:    "invalid leap year",
			value:   "2025-02-29",
			want:    "2025-02-29",
			wantErr: errs.ErrEnsureDate,
		},
		{
			name:    "invalid century leap year",
			value:   "1900-02-29",
			want:    "1900-02-29",
			wantErr: errs.ErrEnsureDate,
		},
		{
			name:    "invalid month",
			value:   "2026-13-01",
			want:    "2026-13-01",
			wantErr: errs.ErrEnsureDate,
		},
		{
			name:    "zero month",
			value:   "2026-00-01",
			want:    "2026-00-01",
			wantErr: errs.ErrEnsureDate,
		},
		{
			name:    "invalid day",
			value:   "2026-04-31",
			want:    "2026-04-31",
			wantErr: errs.ErrEnsureDate,
		},
		{
			name:    "zero day",
			value:   "2026-01-00",
			want:    "2026-01-00",
			wantErr: errs.ErrEnsureDate,
		},
		{
			name:    "day out of range",
			value:   "2026-01-32",
			want:    "2026-01-32",
			wantErr: errs.ErrEnsureDate,
		},
		{
			name:    "european date format",
			value:   "11-12-2026",
			want:    "11-12-2026",
			wantErr: errs.ErrEnsureDate,
		},
		{
			name:    "slash separated date",
			value:   "2026/12/11",
			want:    "2026/12/11",
			wantErr: errs.ErrEnsureDate,
		},
		{
			name:    "missing leading zeros",
			value:   "2026-1-1",
			want:    "2026-1-1",
			wantErr: errs.ErrEnsureDate,
		},
		{
			name:    "date with time",
			value:   "2026-12-11T14:30:00",
			want:    "2026-12-11T14:30:00",
			wantErr: errs.ErrEnsureDate,
		},
		{
			name:    "incomplete date",
			value:   "2026-12",
			want:    "2026-12",
			wantErr: errs.ErrEnsureDate,
		},
		{
			name:    "invalid date",
			value:   "invalid",
			want:    "invalid",
			wantErr: errs.ErrEnsureDate,
		},
		{
			name:    "invalid date with whitespace",
			value:   "  invalid  ",
			want:    "invalid",
			wantErr: errs.ErrEnsureDate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := tt.value
			err := ensure.Date(&value)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"Date() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if value != tt.want {
				t.Errorf(
					"Date() value = %q, want %q",
					value,
					tt.want,
				)
			}
		})
	}
}

func TestDateDefault(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{
			name:  "empty value",
			value: "",
		},
		{
			name:  "whitespace only",
			value: "   ",
		},
		{
			name:  "tabs and newlines only",
			value: "\t\n\r",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := tt.value
			before := time.Now().Format("2006-01-02")

			err := ensure.Date(&value)

			after := time.Now().Format("2006-01-02")

			if err != nil {
				t.Fatalf("Date() unexpected error: %v", err)
			}

			if value != before && value != after {
				t.Errorf(
					"Date() value = %q, want %q or %q",
					value,
					before,
					after,
				)
			}
		})
	}
}

func TestToday(t *testing.T) {
	before := time.Now().Format("2006-01-02")
	value := ensure.Today()
	after := time.Now().Format("2006-01-02")

	if value != before && value != after {
		t.Errorf(
			"Today() = %q, want %q or %q",
			value,
			before,
			after,
		)
	}

	if _, err := time.Parse("2006-01-02", value); err != nil {
		t.Errorf("Today() returned an invalid date: %q", value)
	}
}
