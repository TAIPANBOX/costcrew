package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/crew"
	"github.com/TAIPANBOX/costcrew/internal/deliver"
	"github.com/TAIPANBOX/costcrew/internal/store"
)

// Invariant 119: the runner may be the first of the two binaries started after
// an upgrade. It then meets a store whose ai_calls lacks the newer columns, on
// which every read of the AI desk fails, and the analyst's packet would come
// without the desk's month and without a word about it.
func TestARunOnAStoreFromAnOlderReleaseStillReadsTheAIDesk(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	db := st.DB()
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{crew.RosterSchema, crew.Schema} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(filepath.Join("..", "..", "internal", "connectors", "testdata", "tokenfuse-focus-before-step-2026-12-29.csv"))
	if err != nil {
		t.Fatal(err)
	}
	in := t.TempDir()
	if err := os.WriteFile(filepath.Join(in, "focus.csv"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := connectors.Save(db, "tokenfuse-focus", map[string]string{"path": in}); err != nil {
		t.Fatal(err)
	}
	if msg, err := connectors.Import(db, "tokenfuse-focus", false, connectors.ImportOptions{}); err != nil {
		t.Fatalf("%v (%s)", err, msg)
	}
	// What the release before price_basis left behind.
	for _, q := range []string{"DROP INDEX ai_calls_run", "ALTER TABLE ai_calls DROP COLUMN step",
		"ALTER TABLE ai_calls DROP COLUMN cost_only", "ALTER TABLE ai_calls DROP COLUMN price_basis",
		"ALTER TABLE ai_calls DROP COLUMN pii_findings"} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	if err := run(dir, "", 2000, 0, false, false, false, 0, "", "", "", "", "", localOptions{}, ""); err != nil {
		t.Fatalf("a dry run: %v", err)
	}

	st, err = store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ro, err := store.OpenReadOnly(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	args, _ := json.Marshal(map[string]string{"sql": "SELECT COUNT(*) FROM ai_calls WHERE cost_only IS NULL AND price_basis IS NULL"})
	if out, err := runAICallsQueryTool(context.Background(), st.DB(), ro, args); err != nil || !strings.Contains(out, "5") {
		t.Errorf("a query naming cost_only and price_basis after the run: %q, %v; want the 5 rows", out, err)
	}
	p := deliver.Packet(st.DB(), crew.Task{ID: 1, Desk: "ai"},
		crew.Analyst{Name: "ai-spend", State: "active", Skills: []string{"ai-spend-analysis"}}, false)
	if !strings.Contains(p, "The AI desk's month (2026-12)") {
		t.Errorf("the analyst's packet has no AI desk month and says nothing of it:\n%s", p)
	}
}
