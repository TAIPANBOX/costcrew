package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/estate"
	"github.com/TAIPANBOX/costcrew/internal/finops"
)

// An analyst that asks for the KPIs reads the range, what it is made of and the
// figure under the rule before, and is not left to compare one with the other.
func TestTheKPIsToolGivesTheRangeAndBothRules(t *testing.T) {
	db := packetTestDB(t)
	for _, q := range []string{finops.Schema, estate.BudgetSchema} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := finops.SeedRules(db); err != nil {
		t.Fatal(err)
	}
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,run_id,agent,model,tokens_in,tokens_out,billed_microusd,blocked,basis,outcome)
		VALUES('t',1,'2026-07-05T09:00:00Z','2026-07-05','r1','a','m',1,1,2000000,0,'settled','case_resolved'),
		('t',2,'2026-07-05T09:01:00Z','2026-07-05','r2','a','m',1,1,1000000,0,'settled',NULL)`); err != nil {
		t.Fatal(err)
	}
	out, err := runKPIsTool(context.Background(), db, nil, json.RawMessage(`{"period":"2026-07"}`))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"2.00 to 3.00 USD per successful run (target", "The range is open: 1 run set no outcome", "Previous rule: 3.00 USD per tagged call"} {
		if !strings.Contains(out, want) {
			t.Errorf("the tool does not say %q:\n%s", want, out)
		}
	}
	// With no successful run the reason and the old figure stand together.
	if _, err := db.Exec(`UPDATE ai_calls SET outcome='abandoned' WHERE run_id='r1'`); err != nil {
		t.Fatal(err)
	}
	if out, err = runKPIsTool(context.Background(), db, nil, json.RawMessage(`{"period":"2026-07"}`)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "refuses: 1 run ended with an outcome") || !strings.Contains(out, "Previous rule: 3.00 USD per tagged call") {
		t.Errorf("the refusal reads:\n%s", out)
	}
}
