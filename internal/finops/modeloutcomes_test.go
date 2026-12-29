package finops_test

// Invariant 122: an agent's outcome by model is shown only over thirty runs or
// more that ended with an outcome and used that model alone.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/finops"
)

// runsOf is n one-call runs with one outcome each.
func runsOf(prefix string, n int, r row) []row {
	var out []row
	for i := range n {
		x := r
		x.run = fmt.Sprintf("%s-%d", prefix, i)
		x.ts = at(i % 60)
		x.step = 1
		out = append(out, x)
	}
	return out
}

func modelRows(t *testing.T, rows ...[]row) []finops.ModelOutcomeRow {
	t.Helper()
	var all []row
	for _, r := range rows {
		all = append(all, r...)
	}
	out, err := finops.OutcomesByModel(outcomeDB(t, all...), dec)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func oneLine(rows []finops.ModelOutcomeRow) string {
	var out []string
	for _, r := range rows {
		s := fmt.Sprintf("%s %s runs=%d enough=%v", r.Agent, r.Model, r.Runs(), r.Enough())
		if r.Enough() {
			s += fmt.Sprintf(" success=%s", r.SuccessShare())
			if r.HasVal() {
				s += " cost=" + r.Shown()
			}
		}
		out = append(out, s)
	}
	return strings.Join(out, "; ")
}

func TestOutcomeByModelRefusesUnderThirtyRuns(t *testing.T) {
	ok := row{label: "case_resolved", micros: 1_000_000}
	bad := row{label: "abandoned", micros: 500_000}
	none := row{micros: 100}
	// Twenty nine with an outcome, and runs with none do not make up the thirtieth.
	got := oneLine(modelRows(t, runsOf("ok", 20, ok), runsOf("bad", 9, bad), runsOf("none", 40, none)))
	if got != "a1 m1 runs=29 enough=false" {
		t.Errorf("29 labelled runs: %s", got)
	}
	// The thirtieth gives the figures: twenty of thirty, and what all thirty
	// cost over the twenty.
	got = oneLine(modelRows(t, runsOf("ok", 20, ok), runsOf("bad", 10, bad), runsOf("none", 40, none)))
	if got != "a1 m1 runs=30 enough=true success=66% cost=1.25" {
		t.Errorf("30 labelled runs: %s", got)
	}
}

func TestARunThatSwitchedModelsIsInNoModelsRow(t *testing.T) {
	ok := row{label: "case_resolved", micros: 1_000_000}
	switched := []row{{run: "sw", ts: at(1), step: 1, micros: 5_000_000},
		{run: "sw", ts: at(2), step: 2, model: "m2", label: "case_resolved", micros: 7_000_000}}
	// A switch in another month is a switch too.
	over := []row{{run: "over", ts: "2026-11-30T23:00:00Z", step: 1, model: "m2", micros: 1},
		{run: "over", ts: at(3), step: 2, label: "case_resolved", micros: 9_000_000}}
	got := oneLine(modelRows(t, runsOf("ok", 30, ok), switched, over))
	if got != "a1 m1 runs=30 enough=true success=100% cost=1.00" {
		t.Errorf("with two runs that switched: %s", got)
	}
}

// A run two agents worked in is one run of each, with each one's own money, and
// a run and its model are counted the way the month's outcomes count them.
func TestOutcomeByModelCountsRunsAsTheMonthsOutcomesDo(t *testing.T) {
	var shared []row
	for i := range 30 {
		run := fmt.Sprintf("s%d", i)
		shared = append(shared, row{run: run, ts: at(1), step: 1, agent: "a2", micros: 2_000_000},
			row{run: run, ts: at(2), step: 2, agent: "a1", label: "abandoned", micros: 1_000_000},
			// The later outcome wins, so the run succeeded.
			row{run: run, ts: at(3), step: 3, agent: "a1", label: "case_resolved", micros: 0})
	}
	got := oneLine(modelRows(t, shared))
	want := "a1 m1 runs=30 enough=true success=100% cost=1.00; a2 m1 runs=30 enough=true success=100% cost=2.00"
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	db := outcomeDB(t, shared...)
	if err := connectors.Save(db, "tokenfuse-focus", map[string]string{"success_outcomes": "shipped"}); err != nil {
		t.Fatal(err)
	}
	rows, err := finops.OutcomesByModel(db, dec)
	if err != nil || len(rows) != 2 || rows[0].SuccessShare() != "0.0%" || rows[0].HasVal() {
		t.Errorf("with another success setting: %s %v", oneLine(rows), err)
	}
}

// An amount priced at the fallback rate is in no row's cost and is named there.
func TestOutcomeByModelKeepsTheFallbackEstimateApart(t *testing.T) {
	ok := row{label: "case_resolved", micros: 1_000_000}
	est := row{label: "case_resolved", micros: 3_000_000, basis: "fallback"}
	rows := modelRows(t, runsOf("ok", 29, ok), runsOf("est", 1, est))
	if len(rows) != 1 || rows[0].Estimate != 3_000_000 || rows[0].Low() != 966_666 {
		t.Errorf("the estimate is not kept apart: %+v", rows)
	}
}
