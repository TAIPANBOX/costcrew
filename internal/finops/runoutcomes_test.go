package finops_test

// Invariant 121: the cost per outcome is counted by runs, with every failed run
// in the numerator, as a range that closes only when every run has an outcome.

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/finops"
	"github.com/TAIPANBOX/costcrew/internal/money"
)

const parityDir, parityMonth = "testdata/parity", "2026-11"

// row is one row of ai_calls as a test states it. step is nil for an export
// from before the step column.
type row struct {
	run, door, ts, label, agent, team, model, basis string
	step                                            any
	micros                                          int64
	blocked, charge                                 bool
}

func plant(t *testing.T, db *sql.DB, rows ...row) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRow(`SELECT COALESCE(MAX(row_no),0) FROM ai_calls`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	null := func(s string) any {
		if s == "" {
			return nil
		}
		return s
	}
	or := func(s, d string) string {
		if s == "" {
			return d
		}
		return s
	}
	for _, r := range rows {
		n++
		var costOnly any
		if r.step != nil {
			costOnly = r.charge
		}
		if _, err := tx.Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,team,agent,run_id,model,tokens_in,tokens_out,
			billed_microusd,blocked,basis,outcome,door,step,cost_only,price_basis) VALUES('t',?,?,?,?,?,?,?,1,1,?,?,'settled',?,?,?,?,?)`,
			n, r.ts, r.ts[:10], null(r.team), or(r.agent, "a1"), null(r.run), or(r.model, "m1"), r.micros, r.blocked,
			null(r.label), null(r.door), r.step, costOnly, null(r.basis)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func outcomeDB(t *testing.T, rows ...row) *sql.DB {
	t.Helper()
	db := bareDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	plant(t, db, rows...)
	return db
}

func outcomes(t *testing.T, db *sql.DB, month string) finops.RunOutcomes {
	t.Helper()
	o, err := finops.Outcomes(db, month)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// at is an instant of 5 December 2026, m minutes after nine.
func at(m int) string { return fmt.Sprintf("2026-12-05T09:%02d:00Z", m) }

const dec = "2026-12"

// counts is the runs of each kind and the two numerators, as one line.
func counts(c finops.CostPerRun) string {
	return fmt.Sprintf("ok=%d failed=%d none=%d unclear=%d norun=%d known=%d all=%d",
		c.Successful, c.Failed, c.Untagged, c.Ambiguous, c.NoRunCalls, c.Known, c.All)
}

func wantCounts(t *testing.T, what string, c finops.CostPerRun, want string) {
	t.Helper()
	if got := counts(c); got != want {
		t.Errorf("%s:\n got %s\nwant %s", what, got, want)
	}
}

func importFolder(t *testing.T, db *sql.DB, files map[string][]byte) {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := connectors.Save(db, "tokenfuse-focus", map[string]string{"path": dir}); err != nil {
		t.Fatal(err)
	}
	if _, err := connectors.Import(db, "tokenfuse-focus", false, connectors.ImportOptions{}); err != nil {
		t.Fatal(err)
	}
}

func parityFile(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(parityDir, name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// published is expected.json: what TokenFuse says of the same trace.
type published struct {
	Outcome *string `json:"outcome"`
	Runs    int     `json:"runs"`
	Cost    int64   `json:"total_cost_microusd"`
	Calls   int     `json:"calls"`
	Blocked int     `json:"blocked_calls"`
}

func (p published) String() string {
	name := "null"
	if p.Outcome != nil {
		name = *p.Outcome
	}
	return fmt.Sprintf("%s runs=%d cost=%d calls=%d blocked=%d", name, p.Runs, p.Cost, p.Calls, p.Blocked)
}

func assertPublished(t *testing.T, o finops.RunOutcomes) {
	t.Helper()
	var want []published
	if err := json.Unmarshal(parityFile(t, "expected.json"), &want); err != nil {
		t.Fatal(err)
	}
	if len(want) != 4 {
		t.Fatalf("expected.json holds %d outcomes, want 4", len(want))
	}
	var w, g []string
	for _, p := range want {
		w = append(w, p.String())
	}
	for _, r := range o.Rows {
		p := published{Runs: r.Runs, Cost: int64(r.Cost), Calls: r.Calls, Blocked: r.Blocked}
		if r.Kind == finops.Labelled {
			p.Outcome = &r.Label
		}
		g = append(g, p.String())
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("the outcome table is not TokenFuse's:\n got %s\nwant %s", strings.Join(g, "\n     "), strings.Join(w, "\n     "))
	}
}

func TestCostPerOutcomeIsPerRunAndMatchesThePublishedFixture(t *testing.T) {
	db := bareDB(t)
	importFolder(t, db, map[string][]byte{"export.csv": parityFile(t, "export-default.csv")})
	o := outcomes(t, db, parityMonth)
	assertPublished(t, o)
	wantCounts(t, "the month", o.CostPerRun, "ok=5 failed=2 none=1 unclear=0 norun=0 known=6432249 all=6527752")
	if o.Low() != 1_286_449 || o.High() != 1_305_550 || o.Closed() {
		t.Errorf("range %d to %d, closed %v; want 1286449 to 1305550, open: one run has no outcome", o.Low(), o.High(), o.Closed())
	}
}

// The FOCUS 1.5 file of the published trace says the same of it, alone or
// beside the default one, whichever is read last (invariant 120).
func TestThePublished15FileGivesThePublishedOutcomes(t *testing.T) {
	def, f15 := parityFile(t, "export-default.csv"), parityFile(t, "export-1.5.csv")
	for name, files := range map[string]map[string][]byte{
		"alone":                     {"export.csv": f15},
		"before the default export": {"a.csv": f15, "b.csv": def},
		"after the default export":  {"a.csv": def, "b.csv": f15},
	} {
		t.Run(name, func(t *testing.T) {
			db := bareDB(t)
			importFolder(t, db, files)
			o := outcomes(t, db, parityMonth)
			assertPublished(t, o)
			wantCounts(t, "the month", o.CostPerRun, "ok=5 failed=2 none=1 unclear=0 norun=0 known=6432249 all=6527752")
		})
	}
}

// The copy is TokenFuse's files byte for byte, at the commit SOURCE names.
func TestThePublishedSetIsTheOneItsSourceNames(t *testing.T) {
	src := string(parityFile(t, "SOURCE"))
	for _, want := range []string{"https://github.com/TAIPANBOX/tokenfuse", "f2faf75b0e7e6887f1438d20c09df9f8571bfde8", "contracts/fixtures/outcomes"} {
		if !strings.Contains(src, want) {
			t.Errorf("SOURCE does not name %s", want)
		}
	}
	named := map[string]string{}
	for sc := bufio.NewScanner(strings.NewReader(src)); sc.Scan(); {
		if f := strings.Fields(sc.Text()); len(f) == 2 && len(f[0]) == 64 {
			named[f[1]] = f[0]
		}
	}
	// Held here as well as in SOURCE, so an edited file and an edited SOURCE
	// do not agree with each other and pass.
	want := map[string]string{
		"export-default.csv": "c4b9e974cce460f569721d80a5dfc133bf93a1eeec04935b1dc3d686d7e77057",
		"export-1.5.csv":     "3812889c62e050c7f05e660bcf46bc731fa9eafbf56c5548af204561199c9618",
		"expected.json":      "1d548ba09ec4929d0d089f4d17793460ef636ef8cb90de913d0712c15191c351",
	}
	if !reflect.DeepEqual(named, want) {
		t.Errorf("SOURCE names %v, want %v", named, want)
	}
	for name, h := range want {
		sum := sha256.Sum256(parityFile(t, name))
		if got := hex.EncodeToString(sum[:]); got != h {
			t.Errorf("%s has sha256 %s, want %s", name, got, h)
		}
	}
}

// One trace split over two files, read twice, and exported again whole, is
// the same trace.
func TestATraceSplitOrReadTwiceGivesTheSameOutcomes(t *testing.T) {
	whole := parityFile(t, "export-default.csv")
	lines := bytes.SplitAfter(whole, []byte("\n"))
	// Cut inside run-three-models, so one run's label and money are in two files.
	cut := 0
	for i, l := range lines {
		if bytes.Contains(l, []byte("run-three-models")) {
			cut = i + 1
			break
		}
	}
	first := bytes.Join(lines[:cut], nil)
	second := append(append([]byte{}, lines[0]...), bytes.Join(lines[cut:], nil)...)
	for name, files := range map[string]map[string][]byte{
		"split":                {"a.csv": first, "b.csv": second},
		"split, later first":   {"a.csv": second, "b.csv": first},
		"split, and whole too": {"a.csv": first, "b.csv": second, "c.csv": whole},
	} {
		t.Run(name, func(t *testing.T) {
			db := bareDB(t)
			importFolder(t, db, files)
			assertPublished(t, outcomes(t, db, parityMonth))
			if _, err := connectors.Import(db, "tokenfuse-focus", false, connectors.ImportOptions{}); err != nil {
				t.Fatal(err)
			}
			assertPublished(t, outcomes(t, db, parityMonth))
		})
	}
}

func TestEveryFailedRunIsInTheNumerator(t *testing.T) {
	db := outcomeDB(t,
		row{run: "good", ts: at(0), step: 1, label: "case_resolved", micros: 1_000_000},
		row{run: "bad", ts: at(1), step: 1, label: "abandoned", micros: 2_000_000},
		row{run: "bad too", ts: at(2), step: 1, label: "escalated", micros: 4_000_000},
	)
	o := outcomes(t, db, dec)
	wantCounts(t, "one success, two failures", o.CostPerRun, "ok=1 failed=2 none=0 unclear=0 norun=0 known=7000000 all=7000000")
	if o.Low() != 7_000_000 || o.High() != 7_000_000 {
		t.Errorf("a success costs %s to %s, want 7.00 both ways: what the failed runs cost is part of it", o.Low(), o.High())
	}
}

func TestTheRangeClosesOnlyWhenEveryRunHasAnOutcome(t *testing.T) {
	good := row{run: "good", ts: at(0), step: 1, label: "case_resolved", micros: 1_000_000}
	bad := row{run: "bad", ts: at(1), step: 1, label: "abandoned", micros: 500_000}
	for _, c := range []struct {
		name      string
		more      []row
		low, high int64
		closed    bool
	}{
		{"every run has one", nil, 1_500_000, 1_500_000, true},
		{"a run with none", []row{{run: "x", ts: at(2), step: 1, micros: 250_000}}, 1_500_000, 1_750_000, false},
		{"a run whose outcome cannot be told", []row{{run: "x", ts: at(2), label: "a", micros: 1}, {run: "x", ts: at(2), label: "b", micros: 2}}, 1_500_000, 1_500_003, false},
		{"a call that names no run", []row{{ts: at(2), step: 1, label: "case_resolved", micros: 7}}, 1_500_000, 1_500_007, false},
		// It cost nothing, so the two ends meet, and it still has no outcome.
		{"a refused run with none", []row{{run: "x", ts: at(2), step: 1, blocked: true}}, 1_500_000, 1_500_000, false},
		{"a refused run whose outcome cannot be told", []row{{run: "x", ts: at(2), label: "a", blocked: true}, {run: "x", ts: at(2), label: "b", blocked: true}}, 1_500_000, 1_500_000, false},
		{"a refused call that names no run", []row{{ts: at(2), step: 1, blocked: true}}, 1_500_000, 1_500_000, false},
	} {
		o := outcomes(t, outcomeDB(t, append(c.more, good, bad)...), dec)
		if int64(o.Low()) != c.low || int64(o.High()) != c.high || o.Closed() != c.closed {
			t.Errorf("%s: %d to %d, closed %v; want %d to %d, closed %v", c.name, o.Low(), o.High(), o.Closed(), c.low, c.high, c.closed)
		}
	}
}

func TestNoSuccessfulRunIsNoFigure(t *testing.T) {
	o := outcomes(t, outcomeDB(t, row{run: "bad", ts: at(0), step: 1, label: "abandoned", micros: 9}), dec)
	if o.HasVal() || o.Failed != 1 || o.All != 9 {
		t.Errorf("no successful run: has a figure %v, %s", o.HasVal(), counts(o.CostPerRun))
	}
	if o := outcomes(t, outcomeDB(t), dec); o.HasVal() || len(o.Rows) != 0 || o.AgentsSpent != 0 {
		t.Errorf("an empty month: %+v", o)
	}
}

// Which outcome a run ended with, for every way its rows can be ordered.
func TestTheLastOutcomeOfARun(t *testing.T) {
	const unclear, none = "?", "-"
	for _, c := range []struct {
		name string
		rows []row
		want string
	}{
		{"the highest step, whatever the clock and the file say", []row{
			{step: 3, ts: at(1), label: "won"}, {step: 1, ts: at(9), label: "lost"}, {step: 4, ts: at(2)}}, "won"},
		{"a refused call's outcome counts", []row{
			{step: 1, ts: at(1), label: "lost"}, {step: 2, ts: at(2), label: "won", blocked: true}}, "won"},
		{"one step twice is decided by the clock", []row{
			{step: 2, ts: at(5), label: "won"}, {step: 2, ts: at(4), label: "lost"}}, "won"},
		{"one step at one instant with two outcomes", []row{
			{step: 2, ts: at(4), label: "a"}, {step: 2, ts: at(4), label: "b"}}, unclear},
		{"a guardrail's charge repeats its call's outcome", []row{
			{step: 2, ts: at(4), label: "won"}, {step: 2, ts: at(5), label: "won", charge: true}}, "won"},
		{"without a step, the later instant", []row{
			{ts: at(5), label: "won"}, {ts: at(4), label: "lost"}}, "won"},
		{"without a step, two outcomes at one instant", []row{
			{ts: at(4), label: "a"}, {ts: at(4), label: "b"}}, unclear},
		{"the same outcome twice at one instant is one outcome", []row{
			{ts: at(4), label: "won"}, {ts: at(4), label: "won"}}, "won"},
		{"an unclear instant followed by a clear one", []row{
			{ts: at(4), label: "a"}, {ts: at(4), label: "b"}, {ts: at(5), label: "won"}}, "won"},
		{"an instant written with and without a fraction", []row{
			{ts: "2026-12-05T09:00:00.500Z", label: "won"}, {ts: "2026-12-05T09:00:00Z", label: "lost"}}, "won"},
		{"one instant written in two zones", []row{
			{ts: "2026-12-05T09:00:00Z", label: "a"}, {ts: "2026-12-05T11:00:00+02:00", label: "b"}}, unclear},
		{"rows from before the step column, then rows with it", []row{
			{ts: at(1), label: "lost"}, {step: 7, ts: at(3), label: "won"}, {step: 6, ts: at(4), label: "lost"}}, "won"},
		{"a row without a step after the last one with it", []row{
			{step: 9, ts: at(1), label: "lost"}, {ts: at(2), label: "won"}}, "won"},
		{"a row without a step at the instant of the last one with it", []row{
			{step: 9, ts: at(1), label: "a"}, {ts: at(1), label: "b"}}, unclear},
		{"two gateway doors count steps apart, so the clock decides", []row{
			{step: 9, ts: at(1), label: "lost"}, {step: 2, ts: at(2), label: "won", door: "openai-wire"}}, "won"},
		{"two doors at one instant", []row{
			{step: 9, ts: at(1), label: "a"}, {step: 2, ts: at(1), label: "b", door: "openai-wire"}}, unclear},
		{"two agents in one run: the run's last outcome, whoever set it", []row{
			{step: 1, ts: at(1), label: "lost", agent: "a1"}, {step: 2, ts: at(2), label: "won", agent: "a2"}}, "won"},
		{"no outcome at all", []row{{step: 1, ts: at(1)}, {ts: at(2)}}, none},
		{"an outcome spelled like the console's own word", []row{{step: 1, ts: at(1), label: "(untagged)"}}, "(untagged)"},
	} {
		for i := range c.rows {
			c.rows[i].run, c.rows[i].micros = "r", 10
		}
		// Row order never decides: forwards and backwards read the same.
		for _, order := range []string{"forwards", "backwards"} {
			rows := append([]row(nil), c.rows...)
			if order == "backwards" {
				for i, j := 0, len(c.rows)-1; j >= 0; i, j = i+1, j-1 {
					rows[i] = c.rows[j]
				}
			}
			o := outcomes(t, outcomeDB(t, rows...), dec)
			if len(o.Rows) != 1 || o.Rows[0].Runs != 1 {
				t.Errorf("%s, %s: %+v, want one run", c.name, order, o.Rows)
				continue
			}
			got := o.Rows[0].Label
			switch o.Rows[0].Kind {
			case finops.Ambiguous:
				got = unclear
			case finops.Untagged:
				got = none
			}
			if got != c.want {
				t.Errorf("%s, %s: the run ended %q, want %q", c.name, order, got, c.want)
			}
		}
	}
}

// A call that names no run cannot be a run, whatever it is tagged: it is in the
// upper figure, in a row of its own, and it keeps the range open.
func TestACallThatNamesNoRunIsMoneyAndNeverARun(t *testing.T) {
	db := outcomeDB(t,
		row{run: "good", ts: at(0), step: 1, label: "case_resolved", micros: 100},
		row{ts: at(1), step: 1, label: "case_resolved", micros: 10},
		row{ts: at(2), step: 1, label: "abandoned", micros: 20},
		row{ts: at(2), step: 1, micros: 3, charge: true})
	o := outcomes(t, db, dec)
	wantCounts(t, "three rows with no run", o.CostPerRun, "ok=1 failed=0 none=0 unclear=0 norun=2 known=100 all=133")
	last := o.Rows[len(o.Rows)-1]
	if last.Kind != finops.NoRun || last.Runs != 0 || last.Calls != 2 || last.Cost != 33 {
		t.Errorf("the calls with no run read %+v, want a row of their own with no run, 2 calls and 33", last)
	}
	if only := outcomes(t, outcomeDB(t, row{ts: at(1), step: 1, label: "case_resolved", micros: 10}), dec); only.HasVal() {
		t.Error("a tagged call with no run made a figure")
	}
}

// A run belongs to each month its rows are in, with that month's part.
func TestARunAcrossTwoMonthsIsEachMonthsOwnPart(t *testing.T) {
	db := outcomeDB(t,
		row{run: "long", ts: "2026-11-30T23:59:00Z", step: 1, micros: 100},
		row{run: "long", ts: "2026-12-01T00:01:00Z", step: 2, label: "case_resolved", micros: 7},
		row{run: "inside", ts: at(1), step: 1, label: "case_resolved", micros: 5})
	nov, december := outcomes(t, db, "2026-11"), outcomes(t, db, dec)
	wantCounts(t, "November", nov.CostPerRun, "ok=0 failed=0 none=1 unclear=0 norun=0 known=0 all=100")
	wantCounts(t, "December", december.CostPerRun, "ok=2 failed=0 none=0 unclear=0 norun=0 known=12 all=12")
	if nov.Crossed != 1 || december.Crossed != 1 {
		t.Errorf("runs that crossed a month: %d in November and %d in December, want 1 and 1", nov.Crossed, december.Crossed)
	}
}

// The guardrail's charge settled after midnight: money of a run whose call,
// and whose outcome, belong to the month before.
func TestAChargeAloneIsMoneyAndNotARun(t *testing.T) {
	db := outcomeDB(t,
		row{run: "good", ts: at(0), step: 1, label: "case_resolved", micros: 100},
		row{run: "last month's", ts: at(1), step: 4, label: "case_resolved", micros: 30, charge: true},
		row{run: "last month's untagged", ts: at(1), step: 4, micros: 5, charge: true})
	o := outcomes(t, db, dec)
	wantCounts(t, "two charges alone", o.CostPerRun, "ok=1 failed=0 none=0 unclear=0 norun=0 known=130 all=135")
	if o.ChargeOnly != 2 || o.Closed() {
		t.Errorf("%d charge-only runs, closed %v; want 2, open: 5 of the money has no outcome", o.ChargeOnly, o.Closed())
	}
}

func TestTheUpperFigureIsTheMonthsWholeSpend(t *testing.T) {
	db := outcomeDB(t,
		row{run: "good", ts: at(0), step: 1, label: "case_resolved", micros: 100},
		row{run: "none", ts: at(1), step: 1, micros: 11, agent: "a2"},
		row{ts: at(2), step: 1, micros: 13, agent: "a3"},
		row{run: "good", ts: at(3), step: 1, micros: 17, charge: true},
		row{run: "good", ts: at(4), step: 2, micros: 900, basis: "fallback", label: "case_resolved"},
		// The reader refuses a refused call with a cost; a store that holds one
		// still does not spend it.
		row{run: "good", ts: at(5), step: 3, micros: 5000, blocked: true, label: "case_resolved", agent: "a4"})
	o := outcomes(t, db, dec)
	wantCounts(t, "the month", o.CostPerRun, "ok=1 failed=0 none=1 unclear=0 norun=1 known=117 all=141")
	if o.Estimate != 900 || o.Rows[0].Estimate != 900 {
		t.Errorf("fallback estimate %d (row %d), want 900 beside the spend and not in it", o.Estimate, o.Rows[0].Estimate)
	}
	if o.AgentsSpent != 3 || o.AgentsNone != 2 {
		t.Errorf("%d of %d agents with no outcome, want 2 of 3: the refused one spent nothing", o.AgentsNone, o.AgentsSpent)
	}
	// And it is what the AI page's own table adds up to (invariant 13).
	byAgent, err := finops.AIByAgent(outcomeDB(t,
		row{run: "good", ts: at(0), step: 1, micros: 100}, row{run: "x", ts: at(1), step: 1, micros: 41},
		row{run: "x", ts: at(1), step: 1, micros: 900, basis: "fallback"}), dec)
	if err != nil {
		t.Fatal(err)
	}
	if byAgent[0].Cost != o.All {
		t.Errorf("the agents' table adds up to %d and the upper figure to %d", byAgent[0].Cost, o.All)
	}
}

// A run two agents worked in is one run of the month, and one for each of them
// with their own money.
func TestARunOfTwoAgentsIsOneRunAndEachPaysTheirPart(t *testing.T) {
	db := outcomeDB(t,
		row{run: "shared", ts: at(0), step: 1, micros: 100, agent: "a1"},
		row{run: "shared", ts: at(1), step: 2, micros: 40, agent: "a2", label: "case_resolved"},
		row{run: "own", ts: at(2), step: 1, micros: 7, agent: "a1", label: "abandoned"},
		// a3 pays a charge in a1's run and made no call in it: money, no run.
		row{run: "own", ts: at(2), step: 1, micros: 3, agent: "a3", charge: true})
	o := outcomes(t, db, dec)
	wantCounts(t, "the month", o.CostPerRun, "ok=1 failed=1 none=0 unclear=0 norun=0 known=150 all=150")
	if len(o.Agents) != 3 || o.Shared != 1 {
		t.Fatalf("agents %+v, shared %d", o.Agents, o.Shared)
	}
	wantCounts(t, "a1", o.Agents[0].CostPerRun, "ok=1 failed=1 none=0 unclear=0 norun=0 known=107 all=107")
	wantCounts(t, "a2", o.Agents[1].CostPerRun, "ok=1 failed=0 none=0 unclear=0 norun=0 known=40 all=40")
	wantCounts(t, "a3", o.Agents[2].CostPerRun, "ok=0 failed=0 none=0 unclear=0 norun=0 known=3 all=3")
	if o.Agents[0].Shared != 1 || o.Agents[1].Shared != 1 {
		t.Errorf("shared runs %d and %d, want 1 and 1", o.Agents[0].Shared, o.Agents[1].Shared)
	}
}

func TestTheSuccessOutcomesAreTheSettings(t *testing.T) {
	db := outcomeDB(t,
		row{run: "a", ts: at(0), step: 1, label: "case_resolved", micros: 1},
		row{run: "b", ts: at(0), step: 1, label: "refunded", micros: 1},
		row{run: "c", ts: at(0), step: 1, label: "Refunded", micros: 1},
		row{run: "d", ts: at(0), step: 1, micros: 1})
	wantCounts(t, "the default", outcomes(t, db, dec).CostPerRun, "ok=1 failed=2 none=1 unclear=0 norun=0 known=3 all=4")
	if err := connectors.Save(db, "tokenfuse-focus", map[string]string{"path": "/x", "success_outcomes": " refunded , case_resolved,refunded,(untagged)"}); err != nil {
		t.Fatal(err)
	}
	wantCounts(t, "two named", outcomes(t, db, dec).CostPerRun, "ok=2 failed=1 none=1 unclear=0 norun=0 known=3 all=4")
}

func TestAMonthTooLargeToAddUpIsRefusedNeverWrapped(t *testing.T) {
	const half = int64(5_000_000_000_000_000_000)
	db := outcomeDB(t,
		row{run: "a", ts: at(0), step: 1, label: "case_resolved", micros: half},
		row{run: "b", ts: at(0), step: 1, label: "case_resolved", micros: half})
	if o, err := finops.Outcomes(db, dec); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("%s with error %v, want ErrTooLarge", counts(o.CostPerRun), err)
	}
}

func TestTheSameMonthRendersTheSameRangeTwentyTimes(t *testing.T) {
	db := bareDB(t)
	importFolder(t, db, map[string][]byte{"export.csv": parityFile(t, "export-default.csv")})
	// Ties everywhere a map could show through: agents, labels, unclear runs.
	for i := 0; i < 12; i++ {
		id := fmt.Sprint(i)
		plant(t, db, row{run: "u" + id, ts: "2026-11-05T09:00:00Z", label: "a" + id, micros: 1, agent: "z" + id, model: "m" + id},
			row{run: "u" + id, ts: "2026-11-05T09:00:00Z", label: "b" + id, micros: 1, agent: "y" + id},
			row{run: "v" + id, ts: "2026-11-05T09:00:00Z", label: "c" + id, micros: 1, agent: "z" + id})
	}
	first := outcomes(t, db, parityMonth)
	units, _, err := aiUnits(db, parityMonth)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		if again := outcomes(t, db, parityMonth); !reflect.DeepEqual(first, again) {
			t.Fatalf("read %d differs:\n%+v\n%+v", i+2, first, again)
		}
		if again, _, err := aiUnits(db, parityMonth); err != nil || !reflect.DeepEqual(units, again) {
			t.Fatalf("read %d of the units differs (%v):\n%+v\n%+v", i+2, err, units, again)
		}
	}
}

// ------------------------------------------------------- the property test

// refMonth is the rule said a second way, by elimination and in fractions: a
// labelled row is out when a later one of its own numbering exists; what is
// left of each numbering is out when a later instant is left of another; one
// outcome left is the run's, two are unclear.
func refMonth(rows []row, success string) (kinds map[string]int, low, high *big.Rat, estimate int64) {
	kinds = map[string]int{}
	known, all := new(big.Int), new(big.Int)
	runs := map[string][]row{}
	for _, r := range rows {
		spend := r.micros
		if r.blocked || r.basis == "fallback" {
			spend = 0
		}
		if r.basis == "fallback" && !r.blocked {
			estimate += r.micros
		}
		all.Add(all, big.NewInt(spend))
		if r.run == "" {
			if !r.charge {
				kinds["norun"]++
			}
			continue
		}
		runs[r.run] = append(runs[r.run], r)
	}
	for _, rs := range runs {
		var left []row
		for _, r := range rs {
			beaten := r.label == ""
			for _, q := range rs {
				if q.label == "" || q.door != r.door || (q.step == nil) != (r.step == nil) {
					continue
				}
				switch {
				case r.step == nil:
					beaten = beaten || q.ts > r.ts
				case q.step.(int) != r.step.(int):
					beaten = beaten || q.step.(int) > r.step.(int)
				default:
					beaten = beaten || q.ts > r.ts
				}
			}
			if !beaten {
				left = append(left, r)
			}
		}
		labels := map[string]bool{}
		for _, r := range left {
			last := true
			for _, q := range left {
				last = last && q.ts <= r.ts
			}
			if last {
				labels[r.label] = true
			}
		}
		calls, spend := 0, new(big.Int)
		for _, r := range rs {
			if !r.charge {
				calls++
			}
			if !r.blocked && r.basis != "fallback" {
				spend.Add(spend, big.NewInt(r.micros))
			}
		}
		kind := "none"
		if len(labels) > 1 {
			kind = "unclear"
		} else if labels[success] {
			kind = "ok"
		} else if len(labels) == 1 {
			kind = "failed"
		}
		if calls > 0 {
			kinds[kind]++
		}
		if len(labels) == 1 {
			known.Add(known, spend)
		}
	}
	// A month whose every amount is an estimate has no cost to divide.
	if n := int64(kinds["ok"]); n > 0 && (all.Sign() > 0 || estimate == 0) {
		low, high = new(big.Rat).SetFrac(known, big.NewInt(n)), new(big.Rat).SetFrac(all, big.NewInt(n))
	}
	return kinds, low, high, estimate
}

func TestTheRangeHoldsOverGeneratedRuns(t *testing.T) {
	db := outcomeDB(t)
	rng := rand.New(rand.NewSource(121))
	labels := []string{"", "", "", "case_resolved", "case_resolved", "abandoned", "escalated"}
	seen := map[string]int{}
	for i := 0; i < 400; i++ {
		if _, err := db.Exec(`DELETE FROM ai_calls`); err != nil {
			t.Fatal(err)
		}
		var rows []row
		nRuns := 1 + rng.Intn(6)
		for j := rng.Intn(30); j >= 0; j-- {
			r := row{run: fmt.Sprint("r", rng.Intn(nRuns)), ts: at(rng.Intn(4)), label: labels[rng.Intn(len(labels))],
				micros: rng.Int63n(3_000_000), agent: fmt.Sprint("a", rng.Intn(3))}
			if rng.Intn(12) == 0 {
				r.run = ""
			}
			if rng.Intn(4) > 0 {
				r.step = rng.Intn(4)
				r.charge = rng.Intn(8) == 0
			}
			if rng.Intn(6) == 0 {
				r.door = "openai-wire"
			}
			if !r.charge && rng.Intn(7) == 0 {
				r.blocked = true
			} else if rng.Intn(9) == 0 {
				r.basis = "fallback"
			}
			rows = append(rows, r)
		}
		plant(t, db, rows...)
		o := outcomes(t, db, dec)
		kinds, low, high, estimate := refMonth(rows, "case_resolved")
		got := map[string]int{"ok": o.Successful, "failed": o.Failed, "none": o.Untagged, "unclear": o.Ambiguous, "norun": o.NoRunCalls}
		for k, n := range got {
			if kinds[k] != n {
				t.Fatalf("month %d: %d %s, the reference has %d\n%+v", i, n, k, kinds[k], rows)
			}
			if n > 0 {
				seen[k]++
			}
		}
		if int64(o.Estimate) != estimate {
			t.Fatalf("month %d: %d left out, the reference has %d", i, o.Estimate, estimate)
		}
		if estimate > 0 {
			seen["left out"]++
		}
		if o.HasVal() != (low != nil) {
			t.Fatalf("month %d: has a figure %v, the reference %v", i, o.HasVal(), low != nil)
		}
		for _, c := range append(agentsOf(o), o.CostPerRun) {
			if c.Low() > c.High() || c.Known > c.All {
				t.Fatalf("month %d: the lower figure is above the upper: %s", i, counts(c))
			}
			if c.Closed() && (c.Low() != c.High() || c.Estimate != 0 || c.Gap() != "") {
				t.Fatalf("month %d: closed on two figures: %s", i, counts(c))
			}
		}
		if low != nil {
			for name, p := range map[string]struct {
				got  money.Micros
				want *big.Rat
			}{"lower": {o.Low(), low}, "upper": {o.High(), high}} {
				if want := new(big.Int).Quo(p.want.Num(), p.want.Denom()); want.Int64() != int64(p.got) {
					t.Fatalf("month %d: the %s figure is %d, the reference %s", i, name, p.got, p.want)
				}
				dollars := new(big.Rat).Quo(p.want, big.NewRat(1_000_000, 1)).FloatString(2)
				if p.got >= 10_000 && p.got.String() != dollars {
					t.Fatalf("month %d: the %s figure reads %s, one rounding of the exact amount reads %s", i, name, p.got, dollars)
				}
			}
			if o.Closed() {
				seen["closed"]++
			}
		}
		var agents, table, estimates money.Micros
		for _, a := range o.Agents {
			agents += a.All
			estimates += a.Estimate
		}
		for _, r := range o.Rows {
			table += r.Cost
		}
		if agents != o.All || table != o.All || estimates != o.Estimate {
			t.Fatalf("month %d: %d by agent and %d by outcome, want %d", i, agents, table, o.All)
		}
	}
	for _, k := range []string{"ok", "failed", "none", "unclear", "norun", "closed", "left out"} {
		if seen[k] < 10 {
			t.Errorf("only %d of 400 months had %q, so the property was hardly tried there", seen[k], k)
		}
	}
}

func agentsOf(o finops.RunOutcomes) []finops.CostPerRun {
	var out []finops.CostPerRun
	for _, a := range o.Agents {
		out = append(out, a.CostPerRun)
	}
	return out
}
