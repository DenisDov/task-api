package handler

import (
	"strings"
	"testing"
)

func TestTaskInputValidate(t *testing.T) {
	cases := []struct {
		name    string
		in      taskInput
		wantErr string // field expected in errs, "" means no errors
	}{
		{"valid", taskInput{Title: "buy milk", Priority: 1}, ""},
		{"empty title", taskInput{Title: "  ", Priority: 1}, "title"},
		{"title too long", taskInput{Title: strings.Repeat("a", 201), Priority: 1}, "title"},
		{"invalid status", taskInput{Title: "x", Status: "bogus", Priority: 1}, "status"},
		{"priority too low", taskInput{Title: "x", Priority: -1}, "priority"},
		{"priority too high", taskInput{Title: "x", Priority: 4}, "priority"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := tc.in.validate()
			if tc.wantErr == "" {
				if len(errs) != 0 {
					t.Errorf("validate() = %v, want no errors", errs)
				}
				return
			}
			if _, ok := errs[tc.wantErr]; !ok {
				t.Errorf("validate() = %v, want error on field %q", errs, tc.wantErr)
			}
		})
	}
}

func TestTaskInputNormalized(t *testing.T) {
	cases := []struct {
		name       string
		in         taskInput
		wantStatus string
	}{
		{"empty status defaults to todo", taskInput{Title: "x"}, "todo"},
		{"explicit status is preserved", taskInput{Title: "x", Status: "done"}, "done"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.in.normalized()
			if got.Status != tc.wantStatus {
				t.Errorf("normalized().Status = %q, want %q", got.Status, tc.wantStatus)
			}
		})
	}
}
