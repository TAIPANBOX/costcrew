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
	// An amount priced at the fallback rate is named, though no run had the old rule's figure.
	if _, err := db.Exec(`UPDATE ai_calls SET outcome='case_resolved', price_basis=CASE run_id WHEN 'r2' THEN 'fallback' ELSE 'book' END`); err != nil {
		t.Fatal(err)
	}
	if out, err = runKPIsTool(context.Background(), db, nil, json.RawMessage(`{"period":"2026-07"}`)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "1.00 USD per successful run (target") || !strings.Contains(out, "1.00 more was priced at the gateway's fallback rate") {
		t.Errorf("a figure that leaves an estimate out reads:\n%s", out)
	}
	// And also where the old rule has nothing to say: only a refused call set the outcome.
	if _, err := db.Exec(`UPDATE ai_calls SET outcome=NULL WHERE run_id='r1';
		INSERT INTO ai_calls(file_sha256,row_no,ts,day,run_id,agent,model,tokens_in,tokens_out,billed_microusd,blocked,basis,outcome)
		VALUES('t',3,'2026-07-05T09:05:00Z','2026-07-05','r1','a','m',1,0,0,1,'blocked','case_resolved');
		UPDATE ai_calls SET outcome=NULL WHERE run_id='r2'`); err != nil {
		t.Fatal(err)
	}
	if out, err = runKPIsTool(context.Background(), db, nil, json.RawMessage(`{"period":"2026-07"}`)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Previous rule") || !strings.Contains(out, "1.00 more was priced at the gateway's fallback rate") {
		t.Errorf("an open figure with no previous rule reads:\n%s", out)
	}
}
