package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Invariant 120 in the drop: it is built from what the console's reader keeps,
// so a folder of the gateway's FOCUS 1.5 files gives the same drop as one of its
// default files, and both together give it once.
func TestADropOfThe15FileIsTheDropOfTheDefaultOne(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("..", "..", "internal", "finops", "testdata", "parity", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	when := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	drop := func(files ...string) (string, []string) {
		in, out := t.TempDir(), t.TempDir()
		for _, f := range files {
			writeRaw(t, in, f, read(f))
		}
		r := dropAt(t, in, out, when, "-month", "2026-11")
		d := readDropAt(t, out, "", "TokenFuse", "20261101-20261201", "costcrew", when)
		var rows []string
		for _, row := range d.records {
			rows = append(rows, strings.Join(row, "|"))
		}
		return r.stdout, rows
	}
	out, want := drop("export-default.csv")
	if len(want) == 0 || !strings.Contains(out, ", 6.527752 USD.") {
		t.Fatalf("the default export makes a drop of %d rows:\n%s", len(want), out)
	}
	for _, files := range [][]string{{"export-1.5.csv"}, {"export-1.5.csv", "export-default.csv"}} {
		out, got := drop(files...)
		if strings.Join(got, "\n") != strings.Join(want, "\n") || !strings.Contains(out, ", 6.527752 USD.") {
			t.Errorf("the drop of %v:\n%s\nwant\n%s\n%s", files, strings.Join(got, "\n"), strings.Join(want, "\n"), out)
		}
	}
}
