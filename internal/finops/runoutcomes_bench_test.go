package finops_test

import (
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/finops"
)

// BenchmarkAMonthOfAMillionCalls reads one month of 1,000,000 calls in 100,000
// runs by both rules:
//
//	go test ./internal/finops -run '^$' -bench AMonthOfAMillionCalls -benchtime 3x
func BenchmarkAMonthOfAMillionCalls(b *testing.B) {
	db := bareDB(b)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		b.Fatal(err)
	}
	if _, err := db.Exec(`WITH RECURSIVE n(i) AS (SELECT 0 UNION ALL SELECT i+1 FROM n WHERE i < 999999)
		INSERT INTO ai_calls(file_sha256,row_no,ts,day,team,agent,run_id,model,tokens_in,tokens_out,billed_microusd,blocked,basis,outcome,step)
		SELECT 'b', i, printf('2026-12-%02dT%02d:%02d:00Z', 1+(i/10)%28, i%24, i%60), printf('2026-12-%02d', 1+(i/10)%28), 'ops',
			'agent-'||((i/10)%50), 'run-'||(i/10), 'model-'||(i%4), 100, 50, 1000+i%977, 0, 'settled',
			CASE WHEN i%10=9 THEN CASE WHEN (i/10)%5=0 THEN 'abandoned' ELSE 'case_resolved' END END, i%10
		FROM n`); err != nil {
		b.Fatal(err)
	}
	b.Run("by runs", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if o, err := finops.Outcomes(db, dec); err != nil || o.Successful != 80_000 {
				b.Fatal(o.Successful, err)
			}
		}
	})
	b.Run("by tagged calls", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if _, has, _, _, err := finops.CostPerTaggedCall(db, dec); err != nil || !has {
				b.Fatal(has, err)
			}
		}
	})
}
