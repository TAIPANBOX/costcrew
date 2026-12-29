package web_test

import (
	"strings"
	"testing"
)

func TestTheKPIPageSaysNoNumericTargetWhereThereIsNone(t *testing.T) {
	admin := signedInAdmin(t)
	_, body, _ := admin.get(t, "/kpis")
	for _, id := range []string{"anomaly-open-money", "saas-idle-seats"} {
		row := reads(t, body, `id="kpi-`+id+`"`, "</tr>")
		if strings.Contains(row, ">below<") || strings.Contains(row, ">meets<") || !strings.Contains(row, "no numeric target") {
			t.Errorf("%s is marked %s", id, row)
		}
	}
}
