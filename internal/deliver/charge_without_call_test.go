package deliver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/crew"
)

// Invariant 119 in the packets: the charge is in the month's total, the calls
// are the calls, and an agent that only paid a charge is still named.
func TestThePacketsNameAChargeWithNoCallAsSpendAndNotAsACall(t *testing.T) {
	db := deliverTestDB(t)
	data, err := os.ReadFile(filepath.Join("..", "connectors", "testdata", "tokenfuse-focus-step-2026-12-29.csv"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "focus.csv"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := connectors.Save(db, "tokenfuse-focus", map[string]string{"path": dir}); err != nil {
		t.Fatal(err)
	}
	if msg, err := connectors.Import(db, "tokenfuse-focus", false, connectors.ImportOptions{ReplaceGenerated: true}); err != nil {
		t.Fatalf("%v (%s)", err, msg)
	}
	task := crew.Task{ID: 1, Desk: "ai"}
	p := Packet(db, task, crew.Analyst{Name: "ai-spend", State: "active", Skills: []string{"ai-spend-analysis"}}, false)
	for _, want := range []string{
		"total: 0.03, 4 calls, 1 blocked",
		"basis: 3 settled, 0 estimated",
		"charges with no call of their own (a guardrail's): 1, 0.01, spend inside the total above and not calls",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("the ai-spend packet does not say %q:\n%s", want, p)
		}
	}
	if _, err := db.Exec(`UPDATE ai_calls SET agent='charged-only' WHERE tokens_in=0 AND blocked=0`); err != nil {
		t.Fatal(err)
	}
	p = Packet(db, task, crew.Analyst{Name: "unit-econ-ai", State: "active", Skills: []string{"unit-economics"}}, false)
	if !strings.Contains(p, "said rather than invented, for: charged-only") {
		t.Errorf("the unit-econ-ai packet leaves out an agent whose spend is a charge:\n%s", p)
	}
}

func TestThePacketNamesAFallbackPricedCharge(t *testing.T) {
	db := deliverTestDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	plantAICallRow(t, db, plantedAIRow{Agent: "a", Model: "m", Day: "2026-12-29", Micros: 20_000})
	plantAICallRow(t, db, plantedAIRow{Agent: "a", Model: "m", Day: "2026-12-29", Micros: 10_000})
	if _, err := db.Exec(`UPDATE ai_calls SET cost_only=1, price_basis='fallback' WHERE billed_microusd=10000`); err != nil {
		t.Fatal(err)
	}
	p := aiSpendSection(db)
	for _, want := range []string{"0 calls, 0.01, an estimate and not a bill", "[+0.01 fallback-priced over 0 calls", "[+0.01 fallback-priced, an estimate"} {
		if !strings.Contains(p, want) {
			t.Errorf("the packet does not say %q:\n%s", want, p)
		}
	}
}
