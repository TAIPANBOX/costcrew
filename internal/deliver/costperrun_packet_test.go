package deliver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/crew"
	"github.com/TAIPANBOX/costcrew/internal/finops"
)

func TestTheUnitEconomicsPacketCarriesBothRulesPerAgent(t *testing.T) {
	db := deliverTestDB(t)
	data, err := os.ReadFile(filepath.Join("..", "finops", "testdata", "parity", "export-default.csv"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "e.csv"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := connectors.Save(db, "tokenfuse-focus", map[string]string{"path": dir}); err != nil {
		t.Fatal(err)
	}
	if _, err := connectors.Import(db, "tokenfuse-focus", false, connectors.ImportOptions{}); err != nil {
		t.Fatal(err)
	}
	p := Packet(db, crew.Task{ID: 1, Desk: "ai"}, crew.Analyst{Name: "unit-econ-ai", State: "active", Skills: []string{"unit-economics"}}, false)
	for _, want := range []string{
		"agent://example.test/support-bot", "1.29 to 1.31 per successful run (5 succeeded, 2 did not, 1 run set no outcome; 6.53 total; previous rule 0.73 per tagged call, n=9)",
		finops.RuleChanged,
	} {
		if !strings.Contains(p, want) {
			t.Errorf("the packet does not say %q:\n%s", want, p)
		}
	}
	// An outcome is text from a file: a model is never handed it (invariant on
	// free text in packets).
	for _, label := range []string{"abandoned", "escalated"} {
		if strings.Contains(p, label) {
			t.Errorf("the packet carries the outcome %q itself:\n%s", label, p)
		}
	}
}

func TestTheUnitEconomicsPacketOfAnAgentWithNoSuccess(t *testing.T) {
	db := deliverTestDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	plantAICallRow(t, db, plantedAIRow{Agent: "unlucky", Model: "m", Day: "2026-09-05", Micros: 5_000_000, Outcome: "abandoned"})
	p := unitEconomicsSection(db)
	if !strings.Contains(p, "no successful run (0 succeeded, 1 did not; 5.00 total; previous rule 5.00 per tagged call, n=1)") {
		t.Errorf("an agent whose one run failed reads:\n%s", p)
	}
	if err := connectors.Save(db, "tokenfuse-focus", map[string]string{"success_outcomes": strings.Repeat("x", 900)}); err != nil {
		t.Fatal(err)
	}
	if p := unitEconomicsSection(db); !strings.Contains(p, "refused, ") || strings.Contains(p, "unlucky") {
		t.Errorf("a setting that cannot be used reads:\n%s", p)
	}
}

// The executive pack prints the library's own words, never a small cost
// rounded to 0.0, and no difference where none can be told.
func TestTheExecutiveLineOfACost(t *testing.T) {
	f := finops.ExecutiveFigure{KPI: finops.KPI{Name: "Cost", Value: "0.02", Unit: "USD per successful run", HasVal: true, Note: "N.", Was: "W."},
		Numeric: 0.02, HasPeriod: true, PrevHasVal: true, PrevValue: "0.03", PrevUnit: "USD per successful run", PrevNumeric: 0.03, Delta: -0.01, HasDelta: true}
	if got, want := executiveFigureLine(f), "Cost: 0.02 USD per successful run (was 0.03 USD per successful run, -0.01)\n  N.\n  W.\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	refused := finops.ExecutiveFigure{KPI: finops.KPI{Name: "Cost", Blocked: "no success", Was: "W."}}
	if got, want := executiveFigureLine(refused), "Cost: refused, no success\n  W.\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	share := finops.ExecutiveFigure{KPI: finops.KPI{Name: "Coverage", Value: "92.3", Unit: "%", HasVal: true},
		HasPeriod: true, PrevHasVal: true, PrevValue: "91.0", PrevUnit: "%", Delta: 1.3, HasDelta: true}
	if got, want := executiveFigureLine(share), "Coverage: 92.3% (was 91.0%, +1.3)\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	f.HasDelta, f.NoDelta, f.Low, f.PrevUnit = false, "counted by different rules", "0.01", "USD/outcome"
	if got, want := executiveFigureLine(f), "Cost: 0.01 to 0.02 USD per successful run (was 0.03 USD/outcome; no change stated: counted by different rules)\n  N.\n  W.\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
