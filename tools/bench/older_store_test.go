package main

import (
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/estate"
	"github.com/TAIPANBOX/costcrew/internal/store"
)

// Invariant 119: the bench builds the runner's packets, so it needs the same
// columns on a store an older release left.
func TestTheBenchBringsAnOlderStoresAICallsUpToDate(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	db := st.DB()
	if _, err := estate.Seed(db); err != nil {
		t.Fatal(err)
	}
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`ALTER TABLE ai_calls DROP COLUMN cost_only`); err != nil {
		t.Fatal(err)
	}
	fresh, err := ensureSeeded(db)
	if err != nil || fresh {
		t.Fatalf("ensureSeeded on an existing store: fresh %v, %v", fresh, err)
	}
	if _, err := db.Exec(`SELECT cost_only, price_basis FROM ai_calls`); err != nil {
		t.Errorf("the AI desk's columns after the bench opened the store: %v", err)
	}
}
