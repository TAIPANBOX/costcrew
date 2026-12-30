package finops_test

import (
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/finops"
)

// The units' cost per outcome is cents divided by a count, written in
// micro-dollars: ten thousand times the cents, which does not fit where the
// cents barely do. It is refused, never converted.
func TestACostPerOutcomeTooLargeToHoldIsRefused(t *testing.T) {
	db := kpiDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	unit := unitWithAISpend(t, db)
	covExec(t, db, `UPDATE charges SET day='`+dec+`-05', billed_cents=0 WHERE source='ai'`)
	covExec(t, db, `UPDATE charges SET billed_cents=1152921504606846976 WHERE rowid=(SELECT rowid FROM charges WHERE source='ai' AND team<>'' ORDER BY team LIMIT 1)`)
	covExec(t, db, `CREATE TABLE IF NOT EXISTS business_outcomes(month TEXT, unit TEXT, outcome TEXT, outcomes INTEGER, person_cost_micros INTEGER)`)
	covExec(t, db, `INSERT INTO business_outcomes VALUES('`+dec+`','`+unit+`','claim',1,5000000)`)
	k := cpoKPI(t, db, dec)
	if k.HasVal || k.Value != "" || !strings.Contains(k.Blocked, "too large") {
		t.Errorf("a figure past 64 bits is %+v", k)
	}
	if feed, err := finops.HasOutcomeFeed(db, dec); err != nil || !feed {
		t.Errorf("the feed stays the month's measure: %v %v", feed, err)
	}
	caps, err := finops.Maturity(db, dec)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range caps {
		if c.Name == "Unit economics" && (c.Level != 1 || !strings.Contains(c.Evidence, "too large")) {
			t.Errorf("maturity: level %d, %q", c.Level, c.Evidence)
		}
	}
}
