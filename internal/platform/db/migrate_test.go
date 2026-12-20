package db

import (
	"strings"
	"testing"
)

func TestEmbeddedMigrationsAreValid(t *testing.T) {
	migs, err := Migrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(migs) == 0 || migs[0].Version != 1 {
		t.Fatalf("want migrations starting at 0001, got %d", len(migs))
	}
	for i := 1; i < len(migs); i++ {
		if migs[i].Version != migs[i-1].Version+1 {
			t.Errorf("gap between %s and %s", migs[i-1].Name, migs[i].Name)
		}
	}
}

func TestCheckHistory(t *testing.T) {
	migs := []Migration{
		{Version: 1, Name: "0001_a.sql", Checksum: "a"},
		{Version: 2, Name: "0002_b.sql", Checksum: "b"},
		{Version: 3, Name: "0003_c.sql", Checksum: "c"},
	}
	cases := []struct {
		name    string
		applied map[int]string
		wantErr string
	}{
		{"fresh", map[int]string{}, ""},
		{"partial", map[int]string{1: "a", 2: "b"}, ""},
		{"changed", map[int]string{1: "x"}, "changed after being applied"},
		{"unknown applied", map[int]string{1: "a", 9: "z"}, "not in this build"},
		{"pending older than applied", map[int]string{1: "a", 3: "c"}, "older than applied"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := checkHistory(migs, c.applied)
			switch {
			case c.wantErr == "" && err != nil:
				t.Fatalf("unexpected error: %v", err)
			case c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)):
				t.Fatalf("err = %v, want %q", err, c.wantErr)
			}
		})
	}
}
