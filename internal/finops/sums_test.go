package finops_test

// Invariant 99: totals the console adds up itself are refused past 64 bits, on
// every path that adds, and never wrap.

import (
	"database/sql"
	"errors"
	"math"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/finops"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

const most = int64(math.MaxInt64)

func TestTheRunsAndTheWarningsRefuseATotalPastSixtyFourBits(t *testing.T) {
	db := outcomeDB(t, row{run: "r1", ts: at(1), micros: most}, row{run: "r2", ts: at(2), micros: most})
	if _, err := finops.AIRuns(db, dec); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("AIRuns over two runs: %v, want ErrTooLarge", err)
	}
	mustExec(t, db, `UPDATE ai_calls SET identity_reason='agent_id_not_allowed'`)
	if _, err := finops.IdentityWarnings(db, dec); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("IdentityWarnings: %v, want ErrTooLarge", err)
	}
	mustExec(t, db, `UPDATE ai_calls SET run_id='r1'`) // one group: the store refuses the sum itself
	if _, err := finops.IdentityWarnings(db, dec); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("IdentityWarnings inside one group: %v, want ErrTooLarge", err)
	}
	db = outcomeDB(t, row{run: "r1", ts: at(1), micros: 1}, row{run: "r1", ts: at(2), micros: 1})
	mustExec(t, db, `UPDATE ai_calls SET tokens_in=?, tokens_out=0`, most)
	if _, err := finops.AIRuns(db, dec); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("AIRuns over tokens: %v, want ErrTooLarge", err)
	}
	db = outcomeDB(t, row{run: "r1", ts: at(1), micros: 1})
	mustExec(t, db, `UPDATE ai_calls SET tokens_in=?, tokens_out=?`, most, most)
	if _, err := finops.AIRuns(db, dec); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("AIRuns over one call's tokens: %v, want ErrTooLarge", err)
	}
}

func TestAModelsShareOfAVeryLargeRunIsNotWrapped(t *testing.T) {
	db := outcomeDB(t, row{run: "r1", ts: at(1), micros: most / 2, model: "m1"}, row{run: "r1", ts: at(2), micros: most / 2, model: "m2"})
	runs, err := finops.AIRuns(db, dec)
	if err != nil || len(runs) != 1 {
		t.Fatalf("%v %v", runs, err)
	}
	for _, m := range runs[0].Models {
		if m.Share() != "50%" {
			t.Errorf("%s did %s of the run, want 50%%", m.Model, m.Share())
		}
	}
}

func TestTheOutcomeTablesRefuseATotalPastSixtyFourBits(t *testing.T) {
	// A credit hides the size of the whole, wherever in the order it stands:
	// the two that are not credits still have to fit together, because the
	// page adds up some of the rows and not others.
	for _, micros := range [][3]int64{{most - 5, 10, -most + 5}, {most - 5, -most + 5, 10}, {10, -most + 5, most - 5}} {
		db := outcomeDB(t, row{run: "r1", ts: at(1), micros: micros[0], label: "a"}, row{run: "r2", ts: at(2), micros: micros[1], label: "b"},
			row{run: "r3", ts: at(3), micros: micros[2], label: "c"})
		if _, err := finops.Outcomes(db, dec); !errors.Is(err, finops.ErrTooLarge) {
			t.Errorf("Outcomes of %v: %v, want ErrTooLarge", micros, err)
		}
	}
}

func TestTheUnitsTotalsAreRefusedPastSixtyFourBits(t *testing.T) {
	team := world.Teams[0].Name
	var second string
	for _, x := range world.Teams[1:] {
		if x.Unit == world.Teams[0].Unit {
			second = x.Name
		}
	}
	if second == "" {
		t.Fatal("no two teams of one unit")
	}
	charge := func(db *sql.DB, team, model string, cents int64, qty float64) {
		if _, err := db.Exec(`INSERT INTO charges(source,day,service,team,category,billed_cents,provenance,unit,model,quantity)
			VALUES('ai','2026-12-05','x',?,'Usage',?,'tokenfuse-focus','tokens',?,?)`, team, cents, model, qty); err != nil {
			t.Fatal(err)
		}
	}
	db := kpiDB(t)
	feed := func(db *sql.DB, unit string, n int64) {
		if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS business_outcomes(month TEXT NOT NULL, unit TEXT NOT NULL,
			outcome TEXT NOT NULL, outcomes INTEGER NOT NULL, person_cost_micros INTEGER NOT NULL, PRIMARY KEY(month, unit))`); err != nil {
			t.Fatal(err)
		}
		mustExec(t, db, `INSERT INTO business_outcomes(month,unit,outcome,outcomes,person_cost_micros) VALUES(?,?,'x',?,1)`, dec, unit, n)
	}
	feed(db, "one unit", most)
	feed(db, "another", most)
	if _, err := finops.OutcomesByUnit(db, dec); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("OutcomesByUnit over counts: %v, want ErrTooLarge", err)
	}
	mustExec(t, db, `DELETE FROM business_outcomes`)
	feed(db, world.Teams[0].Unit, 1)
	charge(db, team, "m1", most, 1)
	charge(db, second, "m1", most, 1)
	if _, err := finops.OutcomesByUnit(db, dec); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("OutcomesByUnit: %v, want ErrTooLarge", err)
	}
	if _, err := finops.Allocate(db, dec); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("Allocate: %v, want ErrTooLarge", err)
	}
	o, err := finops.Outcomes(outcomeDB(t), dec)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := finops.AIUnits(db, dec, o); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("AIUnits: %v, want ErrTooLarge", err)
	}
	db = kpiDB(t)
	charge(db, team, "m1", 1, 1e30)
	if _, err := finops.AIUnits(db, dec, o); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("AIUnits over 1e30 tokens: %v, want ErrTooLarge", err)
	}
}

func TestAnInvoiceAClosedMonthAndAnAnomalysSignalsRefuseWhatDoesNotFit(t *testing.T) {
	db := kpiDB(t)
	for _, team := range []string{"a", "b"} {
		mustExec(t, db, `INSERT INTO charges(source,day,service,team,category,billed_cents,provenance,invoice_id)
			VALUES('aws','2026-12-05','x',?,'Usage',?,'aws-data-exports',?)`, team, most, team)
		mustExec(t, db, `INSERT INTO chargeback(period,source,team,direct_cents,allocated_cents) VALUES(?,'aws',?,?,0)`, dec, team, most/2)
	}
	if _, _, _, err := finops.InvoiceReconciliation(db, dec); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("InvoiceReconciliation: %v, want ErrTooLarge", err)
	}
	if _, err := finops.FrozenPeriod(db, dec); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("FrozenPeriod: %v, want ErrTooLarge", err)
	}
	one, two := ordinary(), ordinary()
	one.micros, two.micros, two.model = most, most, "another"
	if _, _, err := finops.SignalsFor(signalsDB(t, []sigCall{one, two}), sigAnomaly); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("SignalsFor: %v, want ErrTooLarge", err)
	}
}

// Two amounts of one group are added by the store, whose own refusal has to
// come out as the same one.
func TestASumTheStoreRefusesIsTheSameRefusal(t *testing.T) {
	db := kpiDB(t)
	for _, team := range []any{world.Teams[0].Name, world.Teams[0].Name, nil, nil} {
		mustExec(t, db, `INSERT INTO charges(source,day,service,team,category,billed_cents,provenance,invoice_id,unit,model,quantity)
			VALUES('ai','2026-12-05','x',?,'Usage',?,'tokenfuse-focus','i','tokens','m',1)`, team, most)
	}
	mustExec(t, db, `CREATE TABLE IF NOT EXISTS business_outcomes(month TEXT NOT NULL, unit TEXT NOT NULL,
		outcome TEXT NOT NULL, outcomes INTEGER NOT NULL, person_cost_micros INTEGER NOT NULL, PRIMARY KEY(month, unit))`)
	mustExec(t, db, `INSERT INTO business_outcomes VALUES(?,?,'x',1,1)`, dec, world.Teams[0].Unit)
	o, err := finops.Outcomes(outcomeDB(t), dec)
	if err != nil {
		t.Fatal(err)
	}
	one := ordinary()
	one.micros = most
	for name, read := range map[string]func() error{
		"InvoiceReconciliation": func() error { _, _, _, err := finops.InvoiceReconciliation(db, dec); return err },
		"OutcomesByUnit":        func() error { _, err := finops.OutcomesByUnit(db, dec); return err },
		"Allocate":              func() error { _, err := finops.Allocate(db, dec); return err },
		"AIUnits":               func() error { _, err := finops.AIUnits(db, dec, o); return err },
		"SignalsFor": func() error {
			_, _, err := finops.SignalsFor(signalsDB(t, []sigCall{one, one}), sigAnomaly)
			return err
		},
	} {
		if err := read(); !errors.Is(err, finops.ErrTooLarge) {
			t.Errorf("%s: %v, want ErrTooLarge", name, err)
		}
	}
}
