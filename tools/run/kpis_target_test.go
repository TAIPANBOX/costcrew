package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/estate"
	"github.com/TAIPANBOX/costcrew/internal/finops"
)

// The agents' tool says what the page says: a target that names a direction is
// neither met nor missed.
func TestTheKPIsToolSaysNoNumericTargetWhereThereIsNone(t *testing.T) {
	db := packetTestDB(t)
	for _, schema := range []string{finops.Schema, estate.BudgetSchema} {
		if _, err := db.Exec(schema); err != nil {
			t.Fatal(err)
		}
	}
	if err := finops.SeedRules(db); err != nil {
		t.Fatal(err)
	}
	out, err := runKPIsTool(context.Background(), db, nil, json.RawMessage(`{"period":"2026-07"}`))
	if err != nil {
		t.Fatal(err)
	}
	seen, refused := 0, 0
	for _, line := range strings.Split(out, "\n") {
		none := strings.HasSuffix(line, ", no verdict: the target has no number)")
		if strings.HasPrefix(line, "Money in unused seats") || strings.HasPrefix(line, "Money in open anomalies") {
			seen++
			if !none {
				t.Errorf("a direction is judged: %s", line)
			}
		} else if none {
			t.Errorf("a target with a number is not judged: %s", line)
		}
		if strings.Contains(line, "refuses: ") {
			refused++
			if !strings.HasSuffix(line, " (no verdict: no data)") {
				t.Errorf("a refusal without its verdict: %s", line)
			}
		}
		if strings.HasSuffix(line, ", below)") || strings.Contains(line, "numeric target") {
			t.Errorf("a verdict in other words than the page's: %s", line)
		}
	}
	if seen != 2 || refused == 0 {
		t.Errorf("%d of the two measures and %d refusals are in the answer:\n%s", seen, refused, out)
	}
}
