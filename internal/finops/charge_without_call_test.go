package finops_test

// Invariant 119: a charge with no call of its own (a guardrail's) is money and
// not a call, and an estimate of tool-result tokens reaches no figure. The
// fixture is internal/connectors/testdata/tokenfuse-focus-step-2026-12-29.csv:
// three admitted calls (0.018), a refused one, and a guardrail charge of 0.010
// on the second call's run, step, tag and instant.

import (
	"database/sql"
	"fmt"
	"reflect"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/anomaly"
	"github.com/TAIPANBOX/costcrew/internal/finops"
)

const (
	exportStep  = "tokenfuse-focus-step-2026-12-29.csv"
	stepMonth   = "2026-12"
	theCharge   = `tokens_in=0 AND blocked=0`
	chargeAlone = "agent://home.example/lab/charged-only"
)

// counted is every count of calls this package takes from ai_calls, by name.
// money is every amount beside it.
func counted(t *testing.T, db *sql.DB) (calls map[string]string, money map[string]int64) {
	t.Helper()
	fail := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	calls, money = map[string]string{}, map[string]int64{}
	agents, err := finops.AIByAgent(db, stepMonth)
	fail(err)
	for _, a := range agents {
		calls["agent "+a.Agent] = fmt.Sprint(a.Calls, a.BlockedCalls, a.WarnedCalls, a.FallbackCalls, a.Tokens)
		money["agent "+a.Agent] = int64(a.Cost)
	}
	models, err := finops.AIByModel(db, stepMonth)
	fail(err)
	for _, m := range models {
		calls["model "+m.Model] = fmt.Sprint(m.Calls, m.BlockedCalls, m.FallbackCalls, m.Tokens)
		money["model "+m.Model] = int64(m.Cost)
	}
	runs, err := finops.AIRuns(db, stepMonth)
	fail(err)
	for _, r := range runs {
		calls["run "+r.RunID] = fmt.Sprint(r.Calls, r.BlockedCalls, r.WarnedCalls, r.PIICalls, r.Tokens, r.State(), r.LastModel,
			r.Models[0].Calls, r.Doors[0].Calls)
		money["run "+r.RunID] = int64(r.Cost)
	}
	doors, err := finops.AIDoors(db, stepMonth)
	fail(err)
	calls["doors"], money["doors"] = fmt.Sprint(len(doors), doors[0].Calls), int64(doors[0].Cost)
	warn, err := finops.IdentityWarnings(db, stepMonth)
	fail(err)
	calls["warned"] = fmt.Sprint(warn.Calls, warn.Reported, warn.Unreported, warn.TeamCalls, len(warn.ByRun), warn.ByTeam[0].Reasons)
	money["warned"] = int64(warn.Cost)
	pii, err := finops.PIIFindings(db, stepMonth)
	fail(err)
	calls["pii"] = fmt.Sprint(pii.Calls, pii.Reported, pii.Unreported, pii.Kinds, pii.ByAgent)
	basis, err := finops.PriceBases(db, stepMonth)
	fail(err)
	calls["price basis"] = fmt.Sprint(basis.Calls(), basis.BookCalls, basis.FallbackCalls, basis.UnreportedCalls, basis.UnstatedCalls)
	before, from170, err := finops.ExportMix(db, stepMonth)
	fail(err)
	calls["export mix"] = fmt.Sprint(before, from170)
	settled, estimated, blocked, err := finops.BasisCounts(db, stepMonth)
	fail(err)
	calls["cost basis"] = fmt.Sprint(settled, estimated, blocked)
	outcomes, err := finops.OutcomeCountsByAgent(db, stepMonth)
	fail(err)
	calls["tagged calls"] = fmt.Sprint(outcomes)
	units, _, err := aiUnits(db, stepMonth)
	fail(err)
	for _, u := range units {
		calls["unit "+u.Team+u.Model] = fmt.Sprint(u.Actions, u.Tokens)
	}
	s, ok, err := finops.SignalsFor(db, anomaly.Anomaly{ID: "A-1", Source: "ai", Team: "lab", Service: "AWS API", Day: "2026-12-29"})
	fail(err)
	if !ok {
		t.Fatal("the gateway's calls gave the anomaly no signals")
	}
	calls["signals"] = fmt.Sprint(s.Calls, s.BlockedCalls, s.IdentityFindings, s.TokensPerCall)
	for _, a := range s.NewAgents {
		calls["signal agent "+a.Agent] = fmt.Sprint(a.Calls)
		money["signal agent "+a.Agent] = a.SpendMicros
	}
	return calls, money
}

func stepDB(t *testing.T, sql ...string) *sql.DB {
	t.Helper()
	db := bareDB(t)
	importExports(t, db, exportStep)
	for _, q := range sql {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func TestEveryCountOfCallsLeavesOutAChargeWithNoCall(t *testing.T) {
	// Every admitted row carries an identity finding and a PII finding, as the
	// guardrail's row can: it repeats its call's attribution.
	const marked = `UPDATE ai_calls SET identity_reason='agent_id_missing', pii_findings='pii_card=1' WHERE blocked=0`
	calls, money := counted(t, stepDB(t, marked))
	bare, bareMoney := counted(t, stepDB(t, marked, `DELETE FROM ai_calls WHERE `+theCharge))
	for name, want := range bare {
		if got := calls[name]; got != want {
			t.Errorf("%s: counts %q with the charge on record and %q without it; a charge is not a call", name, got, want)
		}
	}
	for name, without := range bareMoney {
		want := without + 10_000
		if name == "run run-s2" || name == "run run-s3" {
			want = without
		}
		if got := money[name]; got != want {
			t.Errorf("%s: %d micros with the charge and %d without, want %d: the charge is money", name, got, without, want)
		}
	}
	if calls["cost basis"] != "3 0 1" || calls["tagged calls"] != "map[agent://home.example/lab/caseworker:2]" {
		t.Errorf("cost basis %q and tagged calls %q, want 3 settled, 1 blocked and 2 tagged", calls["cost basis"], calls["tagged calls"])
	}

	// The same charges reported as the reservation: no estimated call appears.
	est, _ := counted(t, stepDB(t, `UPDATE ai_calls SET basis='estimated', identity_reason='x', pii_findings='pii_card=1' WHERE `+theCharge,
		`UPDATE ai_calls SET identity_reason='x', pii_findings='pii_card=1' WHERE tokens_in > 0`))
	if est["cost basis"] != "3 0 1" {
		t.Errorf("an estimated guardrail charge reads as an estimated call: %q", est["cost basis"])
	}
}

// A run's last word is its last call. A charge settled after a refusal does not
// make a stopped run read as one that went on.
func TestAChargeIsNotARunsLastCall(t *testing.T) {
	db := stepDB(t, `UPDATE ai_calls SET run_id='run-s2', ts='2026-12-29T09:01:05.000Z', model='other' WHERE `+theCharge)
	runs, err := finops.AIRuns(db, stepMonth)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range runs {
		if r.RunID == "run-s2" {
			if r.State() != "stopped by the gateway: budget_exceeded" || r.LastModel != "amazon.nova-2-lite-v1:0" || r.Calls != 1 || r.Cost != 10_000 {
				t.Errorf("run-s2: %q, last model %q, %d calls, %s; want it stopped on its one call, with the charge as its cost",
					r.State(), r.LastModel, r.Calls, r.Cost)
			}
			return
		}
	}
	t.Error("run-s2 is not among the runs")
}

func TestCostPerOutcomeKeepsAChargeAndCountsItsTagOnce(t *testing.T) {
	check := func(what string, db *sql.DB, tags, spenders int) {
		t.Helper()
		o, err := finops.Outcomes(db, stepMonth)
		if err != nil {
			t.Fatal(err)
		}
		counts, err := finops.OutcomeCountsByAgent(db, stepMonth)
		if err != nil {
			t.Fatal(err)
		}
		tagged := 0
		for _, n := range counts {
			tagged += n
		}
		byAgent, err := finops.AIByAgent(db, stepMonth)
		if err != nil {
			t.Fatal(err)
		}
		spent := 0
		for _, r := range byAgent {
			if r.Spent() {
				spent++
			}
		}
		// The charge repeats its call's tag: two runs with an outcome and two
		// tagged calls, never three, and its money is in its run's.
		if o.Successful != 1 || o.Failed != 1 || tagged != 2 || o.Known != 28_000 {
			t.Errorf("%s: %d+%d runs and %d tagged calls per outcome, %d micros with an outcome; want 1+1, 2 and 28000",
				what, o.Successful, o.Failed, tagged, int64(o.Known))
		}
		// An agent whose only row this month is a charge still spent.
		if spent != spenders || o.AgentsSpent != spenders || tags != len(counts) {
			t.Errorf("%s: %d agents spent (%d by runs), %d tagged; want %d and %d", what, spent, o.AgentsSpent, len(counts), spenders, tags)
		}
	}
	check("a charge beside its call", stepDB(t), 1, 1)
	check("a charge alone under its agent", stepDB(t, `UPDATE ai_calls SET agent='`+chargeAlone+`' WHERE `+theCharge), 1, 2)
}

func TestTheChargesWithNoCallAreShownByThemselves(t *testing.T) {
	db := stepDB(t)
	b, err := finops.PriceBases(db, stepMonth)
	if err != nil {
		t.Fatal(err)
	}
	v := reflect.ValueOf(b)
	for name, want := range map[string]int64{"Charges": 1, "ChargesCost": 10_000, "BookCalls": 3, "BookCost": 18_000, "UnstatedCalls": 0, "UnstatedCost": 0} {
		f := v.FieldByName(name)
		if !f.IsValid() || f.Int() != want {
			t.Errorf("PriceBasis.%s = %v, want %d: %+v", name, f, want, b)
		}
	}
}

// The estimate is beside billed tokens and never in them, so a store whose
// estimates are enormous reads exactly as one that has none.
func TestAToolResultEstimateReachesNoFigure(t *testing.T) {
	const marked = `UPDATE ai_calls SET identity_reason='x', pii_findings='pii_card=1' WHERE blocked=0`
	calls, money := counted(t, stepDB(t, marked, `UPDATE ai_calls SET tool_result_tokens_est=900000000,
		tool_result_new_tokens_est=700000000, tool_result_count=5000000`))
	none, noneMoney := counted(t, stepDB(t, marked, `UPDATE ai_calls SET tool_result_tokens_est=NULL,
		tool_result_new_tokens_est=NULL, tool_result_count=NULL`))
	if !reflect.DeepEqual(calls, none) || !reflect.DeepEqual(money, noneMoney) {
		t.Errorf("an estimate of tool-result tokens moved a figure:\nwith    %v %v\nwithout %v %v", calls, money, none, noneMoney)
	}
	if got := calls["model amazon.nova-2-lite-v1:0"]; got != "4 1 0 2210" {
		t.Errorf("calls, blocked, fallback and billed tokens read %q, want 4 1 0 2210", got)
	}
}

// A run whose only row this month is a charge made no call this month, and
// says so instead of reading as a run of zero calls that ran.
func TestARunOfOnlyAChargeSaysSo(t *testing.T) {
	db := stepDB(t, `UPDATE ai_calls SET run_id='run-charge' WHERE `+theCharge)
	runs, err := finops.AIRuns(db, stepMonth)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range runs {
		if r.RunID == "run-charge" {
			if r.State() != "no call this month, only a charge" || r.LastModel != "amazon.nova-2-lite-v1:0" || r.Calls != 0 || r.Cost != 10_000 {
				t.Errorf("run-charge: %q on %q, %d calls, %s", r.State(), r.LastModel, r.Calls, r.Cost)
			}
			return
		}
	}
	t.Error("run-charge is not among the runs")
}
