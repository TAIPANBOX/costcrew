package finops_test

import (
	"regexp"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/finops"
)

// A target with no number in it cannot be met or missed, so such a measure is
// neither: the library says it has no numeric target.
func TestAMeasureWithNoNumericTargetIsNeitherMetNorBelow(t *testing.T) {
	db := kpiDB(t)
	ks, err := finops.KPIs(db, "2026-09")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"anomaly-open-money": true, "saas-idle-seats": true, "cost-per-outcome": true,
		"cache-hit-rate": true, "carbon-per-workload": true}
	for _, k := range ks {
		if k.NoNumber != want[k.ID] {
			t.Errorf("%s (target %q): no numeric target %v, want %v", k.ID, k.Target, k.NoNumber, want[k.ID])
		}
		if k.NoNumber && k.Meets {
			t.Errorf("%s has no numeric target and is said to meet it", k.ID)
		}
	}
	for _, k := range ks {
		if k.NoNumber {
			one := []finops.KPI{{ID: k.ID, NoNumber: true, Meets: true}}
			if _, _, meeting := finops.KPICounts(one); meeting != 0 {
				t.Errorf("%s is counted among the measures meeting their target", k.ID)
			}
		}
	}
}

// A target that states no number and no comparison is a direction, so the
// library must know it as one: a new one would otherwise read "below" for good.
func TestEveryTargetWithNoNumberIsKnownAsOne(t *testing.T) {
	ks, err := finops.KPIs(kpiDB(t), "2026-09")
	if err != nil {
		t.Fatal(err)
	}
	stated := regexp.MustCompile(`[0-9<>=]|less than|more than|within`)
	for _, k := range ks {
		if k.NoNumber == stated.MatchString(k.Target) {
			t.Errorf("%s: target %q, no numeric target %v", k.ID, k.Target, k.NoNumber)
		}
	}
}
