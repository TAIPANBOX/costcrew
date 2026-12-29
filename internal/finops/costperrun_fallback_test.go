package finops_test

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/finops"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// A run whose calls the gateway priced at its fallback rate is a run like any
// other and its amount is an estimate, kept out of spend (invariant 103). The
// figure then divides by a run whose money it does not hold, so it says how
// much is missing, and never reads as closed.
func TestAFigureThatLeavesAnEstimateOutSaysSo(t *testing.T) {
	book := row{run: "r1", ts: at(0), step: 1, label: "case_resolved", micros: 1_000_000, basis: "book"}
	est := func(run string) row {
		return row{run: run, ts: at(0), step: 1, label: "case_resolved", micros: 5_000_000, basis: "fallback"}
	}
	for _, c := range []struct {
		name, shown, amount string
		rows                []row
	}{
		{"three of four runs", "0.25", "15.00", []row{book, est("r2"), est("r3"), est("r4")}},
		{"a run with calls of both kinds", "1.00", "5.00", []row{book,
			{run: "r1", ts: at(1), step: 2, micros: 5_000_000, basis: "fallback"}}},
		{"a run with no outcome", "1.00", "5.00", []row{book, {run: "r2", ts: at(1), step: 1, micros: 5_000_000, basis: "fallback"}}},
		{"a guardrail's charge", "1.00", "5.00", []row{book,
			{run: "r1", ts: at(1), step: 1, micros: 5_000_000, basis: "fallback", charge: true}}},
	} {
		k := kpiOver(t, c.rows...)
		if !k.HasVal || k.Shown() != c.shown {
			t.Errorf("%s: the KPI reads %q (refusal %q), want %q", c.name, k.Shown(), k.Blocked, c.shown)
		}
		if !k.Open {
			t.Errorf("%s: the figure reads as closed with %s left out of it", c.name, c.amount)
		}
		has(t, c.name, k.Note, c.amount+" more", "fallback rate", "without that money", "too low")
		if c.name != "a run with no outcome" && strings.Contains(k.Note, "both ends") {
			t.Errorf("%s: every run has an outcome and the note explains a range: %q", c.name, k.Note)
		}
	}
	if k := kpiOver(t, book); k.Open || strings.Contains(k.Note, "fallback") {
		t.Errorf("nothing was left out and the KPI reads open %v, note %q", k.Open, k.Note)
	}
}

// Nothing but estimates is not a cost of zero.
func TestAMonthOfEstimatesOnlyIsRefusedAndNeverAZero(t *testing.T) {
	only := row{run: "r1", ts: at(0), step: 1, label: "case_resolved", micros: 5_000_000, basis: "fallback"}
	for _, c := range []struct {
		name string
		rows []row
	}{
		{"one run", []row{only}},
		{"beside a run that cost nothing", []row{only, {run: "r2", ts: at(0), step: 1, label: "case_resolved"}}},
		{"a refused call and an estimated charge", []row{{run: "r1", ts: at(0), step: 1, label: "case_resolved", blocked: true},
			{run: "r1", ts: at(0), step: 1, micros: 5_000_000, basis: "fallback", charge: true}}},
	} {
		k := kpiOver(t, c.rows...)
		if k.HasVal || k.Value != "" || k.Unit != "" {
			t.Errorf("%s: the KPI reads %q", c.name, k.ShownUnit())
		}
		has(t, c.name, k.Blocked, "5.00", "fallback rate", "no cost to divide")
	}
	// A run that cost nothing at all did cost nothing.
	if k := kpiOver(t, row{run: "r2", ts: at(0), step: 1, label: "case_resolved"}); k.Shown() != "0.00" || k.Open {
		t.Errorf("a free run reads %q, open %v, refusal %q", k.Shown(), k.Open, k.Blocked)
	}
}

// Each agent's own figure says it of its own money, and an agent whose every
// call was an estimate is one of the agents that spent.
func TestAnAgentsEstimateIsInItsOwnFigure(t *testing.T) {
	o := outcomes(t, outcomeDB(t,
		row{run: "r1", ts: at(0), step: 1, label: "case_resolved", micros: 1_000_000, agent: "a1", basis: "book"},
		row{run: "r2", ts: at(0), step: 1, label: "case_resolved", micros: 7_000_000, agent: "a2", basis: "fallback"},
		row{ts: at(0), step: 1, micros: 3, agent: "a3", basis: "fallback"},
		row{ts: at(1), step: 1, micros: 3, agent: "a3", basis: "fallback"}), dec)
	a1, a2, a3 := o.Agents[0], o.Agents[1], o.Agents[2]
	if !a1.Closed() || !a1.HasVal() {
		t.Errorf("a1 has nothing left out and reads closed %v, figure %v", a1.Closed(), a1.HasVal())
	}
	if a2.Closed() || a2.HasVal() {
		t.Errorf("a2 has only an estimate and reads closed %v, figure %v", a2.Closed(), a2.HasVal())
	}
	if o.AgentsSpent != 3 || o.AgentsNone != 1 {
		t.Errorf("%d of %d agents with no outcome, want 1 of 3: an estimated call is a call that was paid for", o.AgentsNone, o.AgentsSpent)
	}
	if a3.NoRunCalls != 2 {
		t.Errorf("a3 made 2 calls that name no run and has %d", a3.NoRunCalls)
	}
}

// A gap below a cent is written in full: "That cost 0.0000" explains nothing.
func TestASmallGapIsWrittenInFull(t *testing.T) {
	k := kpiOver(t, row{run: "a", ts: at(0), step: 1, label: "case_resolved", micros: 1_000_000},
		row{run: "b", ts: at(0), step: 1, micros: 2})
	has(t, "the note", k.Note, "That cost 0.000002")
	k = kpiOver(t, row{run: "a", ts: at(0), step: 1, label: "case_resolved", micros: 1_000_000},
		row{run: "a", ts: at(1), step: 2, micros: 2, basis: "fallback"})
	has(t, "the note", k.Note, "0.000002 more")
}

// aiUnits is the AI page's table as the page reads it: over the month's runs.
func aiUnits(db *sql.DB, month string) ([]world.AIUnit, bool, error) {
	t, err := unitTable(db, month)
	return t.Units, t.Tagged, err
}

func unitTable(db *sql.DB, month string) (finops.AIUnitTable, error) {
	o, err := finops.Outcomes(db, month)
	if err != nil && finops.OutcomesRefusal(err) == "" {
		return finops.AIUnitTable{}, err
	}
	return finops.AIUnits(db, month, o)
}

func spendRow(t *testing.T, db *sql.DB, team, model string, cents int) {
	t.Helper()
	covExec(t, db, fmt.Sprintf(`INSERT INTO charges(source, day, service, team, category, billed_cents, quantity, unit, meter, model, provenance)
		VALUES ('ai','2026-12-05','API','%s','Usage',%d,48000,'tokens','%s','%s','tokenfuse-focus')`, team, cents, model, model))
}

// A run that ended in a call the ledger has no row for is named, never dropped,
// and so is an action whose run has money no row holds.
func TestARunWithNoRowOnTheAIPageIsNamed(t *testing.T) {
	db := outcomeDB(t,
		row{run: "r1", ts: at(0), step: 1, micros: 10, team: "ops", model: "small"},
		row{run: "r1", ts: at(1), step: 2, label: "case_resolved", blocked: true, team: "ops", model: "large"},
		row{run: "r2", ts: at(0), step: 1, label: "case_resolved", micros: 90, team: "ops", model: "unlisted", basis: "fallback"},
		row{run: "r3", ts: at(0), step: 1, micros: 90, team: "ops", model: "unlisted", basis: "fallback"},
		row{run: "r3", ts: at(1), step: 2, label: "abandoned", micros: 10, team: "ops", model: "small"})
	spendRow(t, db, "ops", "small", 500)
	table, err := unitTable(db, dec)
	if err != nil || len(table.Units) != 1 {
		t.Fatal(table, err)
	}
	if table.Units[0].Actions != 1 || table.NoRow != 2 || table.Estimated != 1 {
		t.Errorf("%d actions, %d with no row, %d with an estimate; want 1, 2 and 1", table.Units[0].Actions, table.NoRow, table.Estimated)
	}
	has(t, "the note", table.ActionsNote(), "2 more runs ended with an outcome and are in no row above", "1 of these actions is a run with an amount", "too low")
	if n := (finops.AIUnitTable{Tagged: true}).ActionsNote(); n != "" {
		t.Errorf("nothing is missing and the note reads %q", n)
	}
}

// What the figure cannot be made of does not take the runs' own count away.
func TestARefusedFigureKeepsTheActions(t *testing.T) {
	for name, amounts := range map[string][2]int64{"over the runs": {1 << 62, 1 << 62}, "in one run": {1 << 62, 1}} {
		db := outcomeDB(t,
			row{run: "r1", ts: at(0), step: 1, label: "case_resolved", micros: amounts[0], team: "ops", model: "small"},
			row{run: "r1", ts: at(1), step: 2, label: "case_resolved", micros: 1<<62 + 1 - amounts[1], team: "ops", model: "small"},
			row{run: "r2", ts: at(0), step: 1, label: "abandoned", micros: amounts[1], team: "ops", model: "small"})
		spendRow(t, db, "ops", "small", 500)
		if _, err := finops.Outcomes(db, dec); !errors.Is(err, finops.ErrTooLarge) {
			t.Fatalf("%s: %v, want the refusal of a month too large", name, err)
		}
		units, tagged, err := aiUnits(db, dec)
		if err != nil || !tagged || units[0].Actions != 2 {
			t.Errorf("%s: units %+v, tagged %v, %v; want 2 actions", name, units, tagged, err)
		}
	}
}

// Nor does a setting the figure cannot be read with.
func TestASettingThatCannotBeUsedKeepsTheActions(t *testing.T) {
	db := outcomeDB(t, row{run: "r1", ts: at(0), step: 1, label: "case_resolved", micros: 10, team: "ops", model: "small"})
	spendRow(t, db, "ops", "small", 500)
	if err := connectors.Save(db, "tokenfuse-focus", map[string]string{"success_outcomes": strings.Repeat("x", 900)}); err != nil {
		t.Fatal(err)
	}
	if units, tagged, err := aiUnits(db, dec); err != nil || !tagged || units[0].Actions != 1 {
		t.Errorf("units %+v, tagged %v, %v; want 1 action", units, tagged, err)
	}
}

// A row's mean over runs whose money is an estimate is no figure either.
func TestTheMeanOfARowOfEstimatesIsNoFigure(t *testing.T) {
	for _, c := range []struct {
		r    finops.OutcomeRow
		want bool
	}{
		{finops.OutcomeRow{Runs: 1, Estimate: 5}, false},
		{finops.OutcomeRow{Runs: 2, Cost: 5, Estimate: 5}, true},
		{finops.OutcomeRow{Runs: 1}, true},
		{finops.OutcomeRow{Cost: 5}, false},
	} {
		if c.r.HasMean() != c.want {
			t.Errorf("%+v has a mean: %v", c.r, c.r.HasMean())
		}
	}
}

// A feed's outcomes are all counted, so its cost says what it leaves out.
func TestAFeedsCostNamesTheEstimateItLeavesOut(t *testing.T) {
	db := kpiDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	team := world.Teams[0]
	covExec(t, db, `CREATE TABLE business_outcomes(month TEXT, unit TEXT, outcome TEXT, outcomes INTEGER, person_cost_micros INTEGER)`)
	covExec(t, db, `INSERT INTO business_outcomes VALUES('`+dec+`','`+team.Unit+`','cases',10,1000000)`)
	spendRow(t, db, team.Name, "small", 500)
	if k := cpoKPI(t, db, dec); k.Shown() != "0.50" || k.Open || k.LeftOut != "" {
		t.Fatalf("the feed's figure reads %q, open %v, %q", k.Shown(), k.Open, k.LeftOut)
	}
	plant(t, db, row{run: "r1", ts: at(0), step: 1, micros: 15_000_000, basis: "fallback", team: team.Name},
		row{run: "r1", ts: at(0), step: 1, micros: 3_000_000, basis: "fallback", team: "nobody's"})
	k := cpoKPI(t, db, dec)
	if !k.Open || k.Shown() != "0.50" {
		t.Errorf("the feed's figure reads %q, open %v", k.Shown(), k.Open)
	}
	has(t, "the note", k.Note, "15.00 more", "too low")
	caps, err := finops.Maturity(db, dec)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range caps {
		if c.Name == "Unit economics" {
			has(t, "the maturity line", c.Evidence, "cost per outcome 0.50", "15.00 more")
		}
	}
}

func TestADoorsSpendNamesItsEstimate(t *testing.T) {
	doors, err := finops.AIDoors(outcomeDB(t,
		row{run: "r1", ts: at(0), step: 1, micros: 1_000_000},
		row{run: "r1", ts: at(1), step: 2, micros: 5_000_000, basis: "fallback"},
		row{run: "r1", ts: at(1), step: 1, micros: 2_000_000, door: "openai-wire"}), dec)
	if err != nil || len(doors) != 2 {
		t.Fatal(doors, err)
	}
	if got := doors[0].Spend() + "; " + doors[1].Spend(); got != "1.00 + 5.00 fallback-priced, not in spend; 2.00" {
		t.Errorf("the doors read %q", got)
	}
}

// Two months of which one leaves an estimate out have no difference.
func TestNoChangeIsStatedAcrossALeftOutEstimate(t *testing.T) {
	db := kpiDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	_, period, previous, err := finops.Executive(db)
	if err != nil || previous == "" {
		t.Fatal(period, previous, err)
	}
	plant(t, db,
		row{run: "p", ts: previous + "-05T09:00:00Z", step: 1, label: "case_resolved", micros: 3_000_000, basis: "book"},
		row{run: "c", ts: period + "-05T09:00:00Z", step: 1, label: "case_resolved", micros: 1_000_000, basis: "book"},
		row{run: "d", ts: period + "-05T09:00:00Z", step: 1, label: "case_resolved", micros: 5_000_000, basis: "fallback"})
	figures, _, _, err := finops.Executive(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range figures {
		if f.ID == "cost-per-outcome" && (f.HasDelta || !strings.Contains(f.NoDelta, "fallback rate")) {
			t.Errorf("a change of %v is stated, reason %q", f.Delta, f.NoDelta)
		}
	}
}
