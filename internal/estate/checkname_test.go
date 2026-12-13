package estate

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/TAIPANBOX/costcrew/internal/world"
)

// A store keeps the estate it was built from: a fresh store takes the name
// it is started with, a store built before estates had names counts as the
// default estate, and starting either under another estate is refused with
// both names in the sentence.
func TestAStoreKeepsTheEstateItWasBuiltFrom(t *testing.T) {
	open := func() *sql.DB {
		db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "s.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		return db
	}
	fresh := open()
	if err := CheckName(fresh, world.MeridianEstate); err != nil {
		t.Fatalf("a fresh store refused its first estate: %v", err)
	}
	if err := CheckName(fresh, world.MeridianEstate); err != nil {
		t.Fatalf("the same estate refused on a second start: %v", err)
	}
	err := CheckName(fresh, "")
	if err == nil || !strings.Contains(err.Error(), `"meridian"`) || !strings.Contains(err.Error(), `"default"`) {
		t.Errorf("a meridian store started under the default estate: %v", err)
	}

	old := open()
	if _, err := Seed(old); err != nil {
		t.Fatal(err)
	}
	if err := CheckName(old, world.MeridianEstate); err == nil {
		t.Error("a store built before estates had names was taken as the bank's")
	}
	if err := CheckName(old, world.DefaultEstate); err != nil {
		t.Errorf("a store built before estates had names refused the default estate: %v", err)
	}
}

// The bank's AI budgets from its first chargeback month are its units'
// budgets, split across their teams; cloud budgets keep the usual rule.
func TestTheBanksAIBudgetsAreItsUnits(t *testing.T) {
	if err := world.Use(world.MeridianEstate); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = world.Use(world.DefaultEstate) })
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "b.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := Seed(db); err != nil {
		t.Fatal(err)
	}
	if err := SeedBudgets(db); err != nil {
		t.Fatal(err)
	}
	var sum int64
	if err := db.QueryRow(`SELECT COALESCE(SUM(budget_cents),0) FROM budgets WHERE source='ai' AND month='2026-12'`).Scan(&sum); err != nil {
		t.Fatal(err)
	}
	if sum != 144_300_000 {
		t.Errorf("December AI budgets add to %d cents, the units' budgets to 144300000", sum)
	}
}
