package kasse

import "testing"

func TestKassensitzungSubject(t *testing.T) {
	cases := []struct {
		znr  int
		want string
	}{
		{1, "kassensitzung-1"},
		{42, "kassensitzung-42"},
	}
	for _, tc := range cases {
		got := KassensitzungSubject(tc.znr)
		if got != tc.want {
			t.Errorf("KassensitzungSubject(%d) = %q, want %q", tc.znr, got, tc.want)
		}
	}
}

func TestTischSessionSubject(t *testing.T) {
	cases := []struct {
		znr     int
		tischID int
		want    string
	}{
		{1, 42, "kassensitzung-1/tisch-42"},
		{3, 100, "kassensitzung-3/tisch-100"},
	}
	for _, tc := range cases {
		got := TischSessionSubject(tc.znr, tc.tischID)
		if got != tc.want {
			t.Errorf("TischSessionSubject(%d, %d) = %q, want %q", tc.znr, tc.tischID, got, tc.want)
		}
	}
}

func TestDirektverkaufSubject(t *testing.T) {
	got := DirektverkaufSubject(1, "abc-123")
	want := "kassensitzung-1/direktverkauf-abc-123"
	if got != want {
		t.Errorf("DirektverkaufSubject(1, abc-123) = %q, want %q", got, want)
	}
}

func TestParseTischIDFromSubject(t *testing.T) {
	cases := []struct {
		subject string
		want    int
		wantErr bool
	}{
		{"kassensitzung-1/tisch-42", 42, false},
		{"invalid-subject", 0, true},
		{"kassensitzung-1/tisch-abc", 0, true},
	}
	for _, tc := range cases {
		got, err := ParseTischIDFromSubject(tc.subject)
		if got != tc.want || (err != nil) != tc.wantErr {
			t.Errorf("ParseTischIDFromSubject(%q) = %d, %v; want %d, error %v", tc.subject, got, err, tc.want, tc.wantErr)
		}
	}
}

func TestParseZNrFromSubject(t *testing.T) {
	cases := []struct {
		subject string
		want    int
		wantErr bool
	}{
		{"kassensitzung-1", 1, false},
		{"kassensitzung-3/tisch-42", 3, false},
		{"kassensitzung-3/direktverkauf-abc-123", 3, false},
		{"invalid-format", 0, true},
		{"kassensitzung-abc", 0, true},
	}
	for _, tc := range cases {
		got, err := ParseZNrFromSubject(tc.subject)
		if got != tc.want || (err != nil) != tc.wantErr {
			t.Errorf("ParseZNrFromSubject(%q) = %d, %v; want %d, error %v", tc.subject, got, err, tc.want, tc.wantErr)
		}
	}
}
