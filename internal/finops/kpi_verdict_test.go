package finops_test

import (
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/finops"
)

// A measure meets its target, misses it or has no verdict, and the two reasons
// for none are not one.
func TestAMeasureHasThreeStatesAndTwoReasonsForNone(t *testing.T) {
	for _, c := range []struct {
		name string
		k    finops.KPI
		want string
	}{
		{"met", finops.KPI{HasVal: true, Target: ">= 90", Meets: true}, "meets"},
		{"missed", finops.KPI{HasVal: true, Target: "<= 5"}, "misses"},
		{"refused", finops.KPI{Target: ">= 90", Blocked: "nothing to read"}, "no verdict: no data"},
		{"refused with a value", finops.KPI{HasVal: true, Target: "less than it finds", Blocked: "no charge yet"}, "no verdict: no data"},
		{"no value and no reason", finops.KPI{Target: ">= 90"}, "no verdict: no data"},
		{"refused direction", finops.KPI{Target: "trending down", Blocked: "no source"}, "no verdict: no data"},
		{"direction", finops.KPI{HasVal: true, Target: "trending down"}, "no verdict: the target has no number"},
		{"a direction nobody listed", finops.KPI{HasVal: true, Target: "trending sideways"}, "no verdict: the target has no number"},
		{"a direction said to be met", finops.KPI{HasVal: true, Target: "as high as it goes", Meets: true}, "no verdict: the target has no number"},
		{"a comparison", finops.KPI{HasVal: true, Target: "less than it finds"}, "misses"},
		{"a number of zero", finops.KPI{HasVal: true, Target: "0", Meets: true}, "meets"},
	} {
		if got := c.k.Verdict().String(); got != c.want {
			t.Errorf("%s (target %q): %q, want %q", c.name, c.k.Target, got, c.want)
		}
		want := 0
		if c.want == "meets" {
			want = 1
		}
		if _, _, meeting := finops.KPICounts([]finops.KPI{c.k}); meeting != want {
			t.Errorf("%s: %d counted as meeting, want %d", c.name, meeting, want)
		}
	}
}

// "As low as it goes" states no number, and at exactly zero, with something to
// measure, the measure is as low as it goes.
func TestAFloorTargetAtZeroIsMet(t *testing.T) {
	db := kpiDB(t)
	verdict := func() string {
		t.Helper()
		ks, err := finops.KPIs(db, "2026-09")
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range ks {
			if k.ID == "anomaly-open-money" {
				return k.Verdict().String()
			}
		}
		t.Fatal("no open money measure")
		return ""
	}
	covExec(t, db, `DELETE FROM anomalies`)
	if got := verdict(); got != "no verdict: the target has no number" {
		t.Errorf("with no anomaly ever raised: %q", got)
	}
	mustExec(t, db, `INSERT INTO anomalies(id, source, team, service, day, direction, amount_cents, baseline_cents, excess_cents, z,
		rule_version, state, detected_at) VALUES('A-1','aws','t','s','2026-09-02','up',1,1,0,1,'1','accepted','2026-09-03T00:00:00Z')`)
	if got := verdict(); got != "meets" {
		t.Errorf("every anomaly closed, no money open: %q", got)
	}
	mustExec(t, db, `UPDATE anomalies SET state='open', excess_cents=1`)
	if got := verdict(); got != "no verdict: the target has no number" {
		t.Errorf("one cent open: %q", got)
	}
	mustExec(t, db, `UPDATE anomalies SET state='triaged'`)
	if got := verdict(); got != "no verdict: the target has no number" {
		t.Errorf("one anomaly nobody has explained yet: %q", got)
	}
}
