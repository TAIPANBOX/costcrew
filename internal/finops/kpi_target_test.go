package finops_test

import (
	"regexp"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/finops"
)

// A target with no number in it cannot be met or missed, so such a measure has
// no verdict.
func TestAMeasureWithNoNumericTargetIsNeitherMetNorBelow(t *testing.T) {
	db := kpiDB(t)
	ks, err := finops.KPIs(db, "2026-09")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"anomaly-open-money": true, "saas-idle-seats": true, "cost-per-outcome": true,
		"cache-hit-rate": true, "carbon-per-workload": true}
	for _, k := range ks {
		v := k.Verdict()
		if none := v == finops.NoNumber || v == finops.NoData; want[k.ID] && !none {
			t.Errorf("%s (target %q) is judged: %s", k.ID, k.Target, v)
		} else if !want[k.ID] && v == finops.NoNumber {
			t.Errorf("%s (target %q) has a number and reads %s", k.ID, k.Target, v)
		}
	}
}

// A target that states no number and no comparison is a direction, so the
// library must know it as one: a new one would otherwise read "misses" for good.
func TestEveryTargetWithNoNumberIsKnownAsOne(t *testing.T) {
	ks, err := finops.KPIs(kpiDB(t), "2026-09")
	if err != nil {
		t.Fatal(err)
	}
	stated := regexp.MustCompile(`[0-9<>=]|less than|more than|within`)
	for _, k := range ks {
		shipped := finops.KPI{HasVal: true, Target: k.Target}.Verdict()
		if (shipped == finops.NoNumber) == stated.MatchString(k.Target) {
			t.Errorf("%s: target %q reads %s", k.ID, k.Target, shipped)
		}
	}
}
