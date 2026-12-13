package finops_test

import (
	"math"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/finops"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// The bank's business outcomes per unit make the cost per outcome a real
// unit economic: each unit's AI cost for the month over the outcomes it
// reports, beside what the same outcome costs done by people alone. The
// figures are the scenario's: Credit Risk reviews an application for 0.79
// against 10.58 by people.
func TestBusinessOutcomesMakeCostPerOutcomeComputable(t *testing.T) {
	if err := world.Use(world.MeridianEstate); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = world.Use(world.DefaultEstate) })
	db := kpiDB(t) // estate.Seed, rules, anomaly and crew schema: what KPIs() reads
	p := world.Current()
	if _, err := finops.SeedOutcomes(db, p); err != nil {
		t.Fatal(err)
	}
	units, err := finops.OutcomesByUnit(db, "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != len(p.UnitEconomics) {
		t.Fatalf("%d units report outcomes, the scenario has %d", len(units), len(p.UnitEconomics))
	}
	for _, u := range units {
		for _, s := range p.UnitEconomics {
			if s.Unit != u.Unit {
				continue
			}
			if math.Abs(u.AIPerOutcome()-s.AIPer) > 0.006 || math.Abs(u.PersonPer-s.HumanPer) > 1e-9 {
				t.Errorf("%s: AI %.3f (scenario %.3f), people %.2f (scenario %.2f)",
					u.Unit, u.AIPerOutcome(), s.AIPer, u.PersonPer, s.HumanPer)
			}
		}
	}
	ks, err := finops.KPIs(db, "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, k := range ks {
		if k.ID == "cost-per-outcome" {
			found = true
			if !k.HasVal || k.Blocked != "" || k.Value == "" {
				t.Errorf("cost per outcome still refuses: %q", k.Blocked)
			}
		}
	}
	if !found {
		t.Fatal("no cost-per-outcome KPI")
	}
	caps, err := finops.Maturity(db, "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range caps {
		if c.Name == "Unit economics" && c.Level < 2 {
			t.Errorf("unit economics at level %d with outcomes connected: %s", c.Level, c.Evidence)
		}
	}
}

// A store with no outcomes connected keeps the KPI honest: no table, no
// rows and a unit with no outcomes all read as nothing to divide by.
func TestNoOutcomesConnectedComputesNothing(t *testing.T) {
	db := kpiDB(t)
	us, err := finops.OutcomesByUnit(db, "2026-12")
	if err != nil || us != nil {
		t.Fatalf("no table: %v, %v", us, err)
	}
	if got := (finops.UnitOutcome{AICost: 500}).AIPerOutcome(); got != 0 {
		t.Errorf("a unit with no outcomes costs %v per outcome", got)
	}
	if n, err := finops.SeedOutcomes(db, nil); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	if us, _ := finops.OutcomesByUnit(db, "2026-12"); len(us) != 0 {
		t.Errorf("an estate with no scenario seeded %d units", len(us))
	}
}
