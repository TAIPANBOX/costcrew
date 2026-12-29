package finops_test

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/finops"
	"github.com/TAIPANBOX/costcrew/internal/money"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

func cpoKPI(t *testing.T, db *sql.DB, month string) finops.KPI {
	t.Helper()
	ks, err := finops.KPIs(db, month)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range ks {
		if k.ID == "cost-per-outcome" {
			return k
		}
	}
	t.Fatal("no cost-per-outcome KPI")
	return finops.KPI{}
}

func kpiOver(t *testing.T, rows ...row) finops.KPI {
	t.Helper()
	db := kpiDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	plant(t, db, rows...)
	return cpoKPI(t, db, dec)
}

func has(t *testing.T, what, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("%s does not say %q:\n%s", what, w, got)
		}
	}
}

func TestTheKPIIsARangeWithTheOldFigureBesideIt(t *testing.T) {
	db := kpiDB(t)
	if err := connectors.Save(db, "tokenfuse-focus", map[string]string{"path": parityDir}); err != nil {
		t.Fatal(err)
	}
	if _, err := connectors.Import(db, "tokenfuse-focus", false, connectors.ImportOptions{ReplaceGenerated: true}); err != nil {
		t.Fatal(err)
	}
	k := cpoKPI(t, db, parityMonth)
	if k.ShownUnit() != "1.29 to 1.31 USD per successful run" || k.Value != "1.31" || !k.Open || !k.HasVal || k.Blocked != "" {
		t.Errorf("the KPI reads %q (value %q, open %v, blocked %q)", k.ShownUnit(), k.Value, k.Open, k.Blocked)
	}
	has(t, "the note", k.Note, "7 ended with an outcome and 5 of them succeeded", "the failed ones included", "1 run set no outcome", "That cost 0.10", "both would be lower")
	// 6.527752 over the 9 calls that carry an outcome, were let through and are not a
	// guardrail's charge.
	has(t, "the old figure", k.Was, "Previous rule: 0.73 USD per tagged call", "not the spending", "until v0.14.0")
}

func TestAClosedRangeIsOneFigure(t *testing.T) {
	k := kpiOver(t, row{run: "a", ts: at(0), step: 1, label: "case_resolved", micros: 1_000_000},
		row{run: "b", ts: at(0), step: 1, label: "abandoned", micros: 500_000})
	if k.Shown() != "1.50" || k.Low != "" || k.Open || strings.Contains(k.Note, "range") {
		t.Errorf("every run has an outcome and the KPI reads %q, open %v, note %q", k.Shown(), k.Open, k.Note)
	}
}

// Two ends that round to one amount of cents are written in full.
func TestTwoEndsNeverReadAsOneAmount(t *testing.T) {
	k := kpiOver(t, row{run: "a", ts: at(0), step: 1, label: "case_resolved", micros: 1_290_001},
		row{run: "b", ts: at(0), step: 1, micros: 2})
	if k.Shown() != "1.290001 to 1.290003" {
		t.Errorf("the KPI reads %q", k.Shown())
	}
}

func TestTheKPIRefusesWithAReasonAndNeverANumber(t *testing.T) {
	for _, c := range []struct {
		name string
		rows []row
		want string
	}{
		{"only failures", []row{{run: "a", ts: at(0), step: 1, label: "abandoned", micros: 900}},
			"1 run ended with an outcome this month and none of them with one that counts as a success"},
		{"only refused failures", []row{{run: "a", ts: at(0), step: 1, label: "abandoned", blocked: true}},
			"none of them with one that counts as a success"},
		{"no outcome", []row{{run: "a", ts: at(0), step: 1, micros: 900}}, "1 of 1 agents that spent this month have none"},
		{"tagged calls that name no run", []row{{ts: at(0), step: 1, micros: 900, label: "case_resolved"}}, "1 call names no run"},
		{"an unclear run", []row{{run: "a", ts: at(0), micros: 900, label: "x"}, {run: "a", ts: at(0), micros: 900, label: "y"}},
			"1 run set two outcomes at one instant"},
		{"nothing at all", nil, "the business metric this would divide by is not connected"},
	} {
		k := kpiOver(t, c.rows...)
		if k.HasVal || k.Value != "" || k.Low != "" || k.Unit != "" || !strings.Contains(k.Blocked, c.want) {
			t.Errorf("%s: value %q %q, refusal %q; want no value and %q", c.name, k.Shown(), k.Unit, k.Blocked, c.want)
		}
		if strings.Contains(k.Blocked, "abandoned") {
			t.Errorf("%s: the refusal carries an outcome's own text: %q", c.name, k.Blocked)
		}
	}
	// The old rule had a figure where the new one refuses; the reader sees both.
	if k := kpiOver(t, row{run: "a", ts: at(0), step: 1, label: "abandoned", micros: 20_000}); !strings.Contains(k.Was, "0.02 USD per tagged call") {
		t.Errorf("the old figure beside a refusal: %q", k.Was)
	}
}

func TestASettingOrAMonthThatCannotBeUsedRefusesTheFigureAlone(t *testing.T) {
	db := kpiDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	plant(t, db, row{run: "a", ts: at(0), step: 1, label: "case_resolved", micros: 9})
	if err := connectors.Save(db, "tokenfuse-focus", map[string]string{"success_outcomes": strings.Repeat("x", 500)}); err != nil {
		t.Fatal(err)
	}
	k := cpoKPI(t, db, dec)
	if k.HasVal {
		t.Errorf("a setting too long to use was replaced by the default: %s", k.Shown())
	}
	has(t, "the refusal", k.Blocked, "not usable", "success_outcomes")
	if finops.OutcomesRefusal(sql.ErrConnDone) != "" {
		t.Error("a store that failed reads as a refusal")
	}
}

// The units' own count of what they produced goes before an agent's tag.
func TestTheBusinessFeedKeepsItsPlace(t *testing.T) {
	db := kpiDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	plant(t, db, row{run: "a", ts: at(0), step: 1, label: "case_resolved", micros: 9_000_000})
	unit := unitWithAISpend(t, db)
	covExec(t, db, `UPDATE charges SET day='`+dec+`-05' WHERE source='ai'`)
	covExec(t, db, `CREATE TABLE IF NOT EXISTS business_outcomes(month TEXT, unit TEXT, outcome TEXT, outcomes INTEGER, person_cost_micros INTEGER)`)
	if feed, err := finops.HasOutcomeFeed(db, dec); err != nil || feed {
		t.Fatalf("a feed with nothing in it is a feed: %v %v", feed, err)
	}
	covExec(t, db, `INSERT INTO business_outcomes VALUES('`+dec+`','`+unit+`','claim',4,5000000)`)
	k := cpoKPI(t, db, dec)
	if k.Unit != "USD/outcome" || k.Low != "" || k.Open || k.Was != "" || !strings.Contains(k.Note, "outcome feed") {
		t.Errorf("with a feed connected the KPI is %+v", k)
	}
	if feed, err := finops.HasOutcomeFeed(db, dec); err != nil || !feed {
		t.Errorf("the feed is not seen: %v %v", feed, err)
	}
}

// Two months are compared only when they were counted alike and neither is a
// range: any other difference reads as a change in spending nobody made.
func TestADifferenceIsStatedOnlyBetweenTwoFiguresCountedAlike(t *testing.T) {
	good := func(month string, micros int64) row {
		return row{run: "good" + month, ts: month + "-05T09:00:00Z", step: 1, label: "case_resolved", micros: micros}
	}
	for _, c := range []struct {
		name  string
		more  func(cur, prev string) []row
		feed  bool
		delta bool
		why   string
	}{
		{"both closed", func(string, string) []row { return nil }, false, true, ""},
		{"this month open", func(cur, _ string) []row { return []row{{run: "x", ts: cur + "-06T09:00:00Z", step: 1, micros: 5}} }, false, false, "range is still open"},
		{"last month open", func(_, prev string) []row { return []row{{run: "x", ts: prev + "-06T09:00:00Z", step: 1, micros: 5}} }, false, false, "range is still open"},
		{"last month from the feed", func(string, string) []row { return nil }, true, false, "different rules"},
	} {
		db := kpiReadyDB(t)
		if err := connectors.EnsureFocusSchema(db); err != nil {
			t.Fatal(err)
		}
		_, cur, prev, err := finops.Executive(db)
		if err != nil || prev == "" {
			t.Fatal(cur, prev, err)
		}
		plant(t, db, append(c.more(cur, prev), good(cur, 3_000_000), good(prev, 1_000_000))...)
		if c.feed {
			covExec(t, db, `CREATE TABLE IF NOT EXISTS business_outcomes(month TEXT, unit TEXT, outcome TEXT, outcomes INTEGER, person_cost_micros INTEGER)`)
			covExec(t, db, `INSERT INTO business_outcomes VALUES('`+prev+`','`+unitWithAISpend(t, db)+`','claim',4,5000000)`)
		}
		figs, _, _, err := finops.Executive(db)
		if err != nil {
			t.Fatal(err)
		}
		f := executiveFigureByID(t, figs, "cost-per-outcome")
		if !f.HasVal || !f.PrevHasVal || f.HasDelta != c.delta || (c.delta && f.Delta != 2) || (!c.delta && f.Delta != 0) || !strings.Contains(f.NoDelta, c.why) {
			t.Errorf("%s: delta %v (%v), reason %q, now %s, before %s", c.name, f.Delta, f.HasDelta, f.NoDelta, f.ShownUnit(), f.Prev())
		}
		if c.feed && !strings.HasSuffix(f.Prev(), "USD/outcome") {
			t.Errorf("%s: last month reads %q, in this month's unit", c.name, f.Prev())
		}
	}
}

// unitWithAISpend is a business unit whose teams the generated estate bills on
// the AI desk.
func unitWithAISpend(t *testing.T, db *sql.DB) string {
	t.Helper()
	var team string
	if err := db.QueryRow(`SELECT team FROM charges WHERE source='ai' AND team<>'' ORDER BY team LIMIT 1`).Scan(&team); err != nil {
		t.Fatal(err)
	}
	for _, w := range world.Teams {
		if w.Name == team {
			return w.Unit
		}
	}
	t.Fatalf("no unit holds %s", team)
	return ""
}

// An action on the AI page is a run, once, in the row of the call that ended it.
func TestAnActionIsARunInTheRowThatEndedIt(t *testing.T) {
	db := outcomeDB(t,
		row{run: "r1", ts: at(0), step: 1, label: "working", micros: 10, team: "ops", model: "large"},
		row{run: "r1", ts: at(1), step: 2, label: "working", micros: 10, team: "ops", model: "large"},
		row{run: "r1", ts: at(2), step: 3, label: "case_resolved", micros: 10, team: "ops", model: "small"},
		row{run: "r2", ts: at(3), step: 1, label: "abandoned", micros: 10, team: "ops", model: "small"},
		row{run: "r3", ts: at(3), label: "x", micros: 10, team: "ops", model: "small"},
		row{run: "r3", ts: at(3), label: "y", micros: 10, team: "ops", model: "small"},
		row{run: "r4", ts: at(3), step: 9, label: "case_resolved", micros: 10, team: "ops", model: "small", charge: true},
		row{ts: at(3), step: 1, label: "case_resolved", micros: 10, team: "ops", model: "small"})
	for _, m := range []string{"large", "small"} {
		covExec(t, db, `INSERT INTO charges(source, day, service, team, category, billed_cents, quantity, unit, meter, model, provenance)
			VALUES ('ai','2026-12-05','API','ops','Usage',500,48000,'tokens','`+m+`','`+m+`','tokenfuse-focus')`)
	}
	units, real, err := finops.AIUnits(db, dec)
	if err != nil || !real || len(units) != 2 {
		t.Fatal(units, real, err)
	}
	if units[0].Actions != 0 || units[1].Actions != 2 {
		t.Errorf("large %d and small %d actions, want 0 and 2: r1 ended on the small model, r2 there too", units[0].Actions, units[1].Actions)
	}
}

func TestTheOutcomeTableIsBoundedAndPrintable(t *testing.T) {
	var rows []row
	for i := 0; i < 70; i++ {
		rows = append(rows, row{run: "f" + strings.Repeat("i", i), ts: at(0), step: 1, label: "l" + strings.Repeat("i", i), micros: 10})
	}
	rows = append(rows, row{run: "ok", ts: at(0), step: 1, label: "case_resolved", micros: 5}, row{run: "none", ts: at(0), step: 1, micros: 3})
	o := outcomes(t, outcomeDB(t, rows...), dec)
	table := o.Table()
	if len(table) != 52 || table[0].Label != "case_resolved" || table[51].Kind != finops.Untagged {
		t.Fatalf("%d rows, first %q, last %v; want 50 outcomes, one row for the rest and the untagged", len(table), table[0].Label, table[len(table)-1].Kind)
	}
	rest := table[50]
	if rest.Kind != finops.Folded || rest.Runs != 21 || rest.Cost != 210 || rest.Name() != "21 more outcomes, none a success" {
		t.Errorf("the rest reads %+v", rest)
	}
	var sum money.Micros
	for _, r := range table {
		sum += r.Cost
	}
	if sum != o.All {
		t.Errorf("the table adds up to %d, the month to %d", sum, o.All)
	}
	odd := finops.OutcomeRow{Label: "a\x1b[31m\u202e" + strings.Repeat("я", 100)}
	if got := odd.Name(); strings.ContainsAny(got, "\x1b\u202e") || len([]rune(got)) != 81 || !strings.HasSuffix(got, "…") {
		t.Errorf("a long outcome with control characters prints as %q", got)
	}
}
