package finops_test

// Invariants 99, 103 and 121: a refusal names the money it could not count, and
// a total that does not fit is refused.

import (
	"database/sql"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/finops"
)

func TestTheRefusalWithNoSuccessfulRunNamesTheFallbackAmount(t *testing.T) {
	const want = "3.00 was priced at the gateway's fallback rate"
	for name, rows := range map[string][]row{
		"only failures": {
			{run: "a", ts: at(0), step: 1, label: "abandoned", micros: 900},
			{run: "b", ts: at(0), step: 1, label: "abandoned", micros: 3_000_000, basis: "fallback"}},
		"no outcome": {
			{run: "a", ts: at(0), step: 1, micros: 900},
			{run: "b", ts: at(0), step: 1, micros: 3_000_000, basis: "fallback"}},
	} {
		k := kpiOver(t, rows...)
		has(t, name, k.Blocked, want, "an estimate and not a bill")
	}
	if k := kpiOver(t, row{run: "a", ts: at(0), step: 1, label: "abandoned", micros: 900}); strings.Contains(k.Blocked, "fallback") {
		t.Errorf("a refusal with no estimate names one: %q", k.Blocked)
	}
}

// A feed whose units' teams spent only at the fallback rate is refused and says
// why: the figure per run is another measure and does not take its place.
func TestAFeedWhoseTeamsSpentOnlyAtTheFallbackRateSaysSo(t *testing.T) {
	db, unit, team := feedDB(t)
	covExec(t, db, `DELETE FROM charges WHERE source='ai'`)
	plant(t, db, row{run: "a", ts: at(0), step: 1, label: "case_resolved", micros: 7_000_000, team: team, basis: "fallback"},
		row{run: "b", ts: at(0), step: 1, label: "case_resolved", micros: 2_000_000, team: "nobody"})
	covExec(t, db, `INSERT INTO business_outcomes VALUES('`+dec+`','`+unit+`','claim',4,5000000)`)
	k := cpoKPI(t, db, dec)
	if k.HasVal || k.Value != "" || k.Unit != "" {
		t.Errorf("the KPI gives a figure: %q %q", k.Shown(), k.Unit)
	}
	has(t, "the refusal", k.Blocked, "4 business outcomes", "7.00", "fallback rate", "no cost to divide")
	if feed, err := finops.HasOutcomeFeed(db, dec); err != nil || !feed {
		t.Errorf("the feed no longer goes first: %v %v", feed, err)
	}
	caps, err := finops.Maturity(db, dec)
	if err != nil {
		t.Fatal(err)
	}
	var evidence string
	for _, c := range caps {
		if c.Name == "Unit economics" {
			evidence = c.Evidence
		}
	}
	has(t, "the maturity row", evidence, "7.00", "fallback rate")
	// Units that spent nothing at all leave the figure to the runs, as before.
	covExec(t, db, `DELETE FROM ai_calls WHERE team<>'nobody'`)
	if k := cpoKPI(t, db, dec); k.Unit != finops.PerRunUnit {
		t.Errorf("a feed with no spend behind it: %q %q %q", k.Shown(), k.Unit, k.Blocked)
	}
}

// feedDB is a store with an outcome feed's table, and one unit and team that
// have AI spend.
func feedDB(t *testing.T) (db *sql.DB, unit, team string) {
	t.Helper()
	db = kpiDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	unit = unitWithAISpend(t, db)
	if err := db.QueryRow(`SELECT team FROM charges WHERE source='ai' AND team<>'' ORDER BY team LIMIT 1`).Scan(&team); err != nil {
		t.Fatal(err)
	}
	covExec(t, db, `CREATE TABLE IF NOT EXISTS business_outcomes(month TEXT, unit TEXT, outcome TEXT, outcomes INTEGER, person_cost_micros INTEGER)`)
	return db, unit, team
}

func TestPriceBasesRefusesATotalPastSixtyFourBits(t *testing.T) {
	const half = math.MaxInt64/2 + 1
	for name, rows := range map[string][]row{
		"one group": {{run: "a", ts: at(0), step: 1, micros: half, basis: "book"}, {run: "b", ts: at(0), step: 1, micros: half, basis: "book"}},
		"two groups of one basis": {{run: "a", ts: at(0), step: 1, micros: half, basis: "book"},
			{run: "b", ts: at(0), step: 1, micros: half, basis: "book", model: "m2"}},
		"two fallback groups": {{run: "a", ts: at(0), step: 1, micros: half, basis: "fallback"},
			{run: "b", ts: at(0), step: 1, micros: half, basis: "fallback", model: "m2"}},
		"charges": {{run: "a", ts: at(0), step: 1, micros: half, charge: true}, {run: "b", ts: at(0), step: 1, micros: half, charge: true}},
	} {
		p, err := finops.PriceBases(outcomeDB(t, rows...), dec)
		if !errors.Is(err, finops.ErrTooLarge) {
			t.Errorf("%s: %v, book %d fallback %d charges %d", name, err, p.BookCost, p.FallbackCost, p.ChargesCost)
		}
	}
}
