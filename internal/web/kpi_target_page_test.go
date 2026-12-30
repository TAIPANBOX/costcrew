package web_test

import (
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/finops"
)

func TestTheKPIPageSaysNoNumericTargetWhereThereIsNone(t *testing.T) {
	admin := signedInAdmin(t)
	_, body, _ := admin.get(t, "/kpis")
	for _, id := range []string{"anomaly-open-money", "saas-idle-seats"} {
		row := raw(t, body, `id="kpi-`+id+`"`, "</tr>")
		if strings.Contains(row, ">misses<") || strings.Contains(row, ">meets<") || !strings.Contains(row, ">no verdict: the target has no number<") {
			t.Errorf("%s is marked %s", id, row)
		}
	}
}

// The page says why there is no verdict: no data is not a target with no number.
func TestTheKPIPageSaysNoDataApartFromNoNumber(t *testing.T) {
	admin := signedInAdmin(t)
	_, body, _ := admin.get(t, "/kpis")
	row := raw(t, body, `id="kpi-carbon-per-workload"`, "</tr>")
	if !strings.Contains(row, ">no verdict: no data<") || strings.Contains(row, "no number") {
		t.Errorf("a refused direction is marked %s", row)
	}
}

// The executive digest says the verdict of each figure in the words of /kpis.
func TestTheLeadershipPageSaysEachVerdict(t *testing.T) {
	admin := signedInAdmin(t)
	_, kpis, _ := admin.get(t, "/kpis?period="+leadershipPeriod(t, admin))
	_, body, _ := admin.get(t, "/leadership")
	seen := 0
	for _, id := range []string{"allocation-coverage", "unallocated-share", "agent-attribution", "cost-per-outcome"} {
		row := raw(t, kpis, `id="kpi-`+id+`"`, "</tr>")
		tile := raw(t, body, `id="figure-`+id+`"`, "</div>\n  </div>")
		for _, v := range []string{"meets", "misses", "no verdict: no data", "no verdict: the target has no number"} {
			if strings.Contains(row, ">"+v+"<") {
				seen++
				if !strings.HasSuffix(tile, ": "+v) {
					t.Errorf("%s reads %q on /kpis and on the tile %s", id, v, tile)
				}
			}
		}
	}
	if seen != 4 {
		t.Errorf("%d of four verdicts read on /kpis", seen)
	}
}

func leadershipPeriod(t *testing.T, admin *harness) string {
	t.Helper()
	_, period, _, err := finops.Executive(admin.st.DB())
	if err != nil || period == "" {
		t.Fatal(period, err)
	}
	return period
}
