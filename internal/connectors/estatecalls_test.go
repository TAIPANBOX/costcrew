package connectors

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/TAIPANBOX/costcrew/internal/estate"
	"github.com/TAIPANBOX/costcrew/internal/money"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// The bank's gateway export is written into ai_calls once and the open
// month's AI ledger is derived from it: per team the derived charges are
// the agents' month to date, the generated rows they replace are gone, the
// shared platform line is marked as the platform invoice's, and a second
// run writes nothing. The default estate has no export and seeds nothing.
func TestTheEstatesGatewayExportBecomesTheLedgerOnce(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if n, err := SeedEstateCalls(db, world.GatewayCalls()); err != nil || n != 0 {
		t.Fatalf("the default estate seeded %d calls (%v)", n, err)
	}
	if err := world.Use(world.MeridianEstate); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = world.Use(world.DefaultEstate) })
	if _, err := estate.Seed(db); err != nil {
		t.Fatal(err)
	}
	calls := world.GatewayCalls()
	n, err := SeedEstateCalls(db, calls)
	if err != nil || n != len(calls) {
		t.Fatalf("seeded %d of %d calls: %v", n, len(calls), err)
	}
	p := world.Current()
	for _, tm := range world.Teams {
		var got int64
		if err := db.QueryRow(`SELECT COALESCE(SUM(billed_cents),0) FROM charges
			WHERE source='ai' AND team=? AND day LIKE '2026-12%'`, tm.Name).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if money.Cents(got) != p.TeamMTD(tm.Name) {
			t.Errorf("%s: %s derived, month to date %s", tm.Name, money.Cents(got), p.TeamMTD(tm.Name))
		}
	}
	var generated, unmarked int
	_ = db.QueryRow(`SELECT COUNT(*) FROM charges WHERE source='ai' AND unit='tokens'
		AND provenance IS NULL AND day LIKE '2026-12%'`).Scan(&generated)
	_ = db.QueryRow(`SELECT COUNT(*) FROM charges WHERE source='ai' AND team IS NULL
		AND provenance IS NULL AND day LIKE '2026-12%'`).Scan(&unmarked)
	if generated != 0 || unmarked != 0 {
		t.Errorf("%d generated AI rows left beside the export, %d shared rows unmarked", generated, unmarked)
	}
	if again, err := SeedEstateCalls(db, calls); err != nil || again != 0 {
		t.Errorf("a second run seeded %d calls (%v)", again, err)
	}
}
