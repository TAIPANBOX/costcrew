package deliver

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/crew"
	"github.com/TAIPANBOX/costcrew/internal/finops"
)

func TestTheUnitEconomicsPacketCarriesEachAgentsFigure(t *testing.T) {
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
		"agent://example.test/support-bot", "1.29 to 1.31 per successful run (5 succeeded, 2 did not, 1 run set no outcome; 6.53 total)",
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
	if !strings.Contains(p, "no successful run (0 succeeded, 1 did not; 5.00 total)") {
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
	f := finops.ExecutiveFigure{KPI: finops.KPI{Name: "Cost", Value: "0.02", Unit: "USD per successful run", HasVal: true, Note: "N.", Target: "trending down"},
		Numeric: 0.02, HasPeriod: true, PrevHasVal: true, PrevValue: "0.03", PrevUnit: "USD per successful run", PrevNumeric: 0.03, Delta: -0.01, HasDelta: true}
	f.Open = true
	if got, want := executiveFigureLine(f), "Cost: 0.02 USD per successful run (was 0.03 USD per successful run, -0.01) [target trending down, no verdict: the target has no number]\n  N.\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	refused := finops.ExecutiveFigure{KPI: finops.KPI{Name: "Cost", Blocked: "no success", Target: "trending down"}}
	if got, want := executiveFigureLine(refused), "Cost: refused, no success [target trending down, no verdict: no data]\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	share := finops.ExecutiveFigure{KPI: finops.KPI{Name: "Coverage", Value: "92.3", Unit: "%", HasVal: true, Target: ">= 90", Meets: true},
		HasPeriod: true, PrevHasVal: true, PrevValue: "91.0", PrevUnit: "%", Delta: 1.3, HasDelta: true}
	if got, want := executiveFigureLine(share), "Coverage: 92.3% (was 91.0%, +1.3) [target >= 90, meets]\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	f.HasDelta, f.NoDelta, f.Low, f.PrevUnit = false, "counted by different rules", "0.01", "USD/outcome"
	if got, want := executiveFigureLine(f), "Cost: 0.01 to 0.02 USD per successful run (was 0.03 USD/outcome; no change stated: counted by different rules) [target trending down, no verdict: the target has no number]\n  N.\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// Each agent's line carries its own figure, and what it leaves out.
func TestTheUnitEconomicsPacketNamesEachAgentsOwnFigureAndEstimate(t *testing.T) {
	db := deliverTestDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	plant := func(agent string, micros int64, basis any) {
		plantAICallRow(t, db, plantedAIRow{Agent: agent, Model: "m", Day: "2026-09-05", Micros: micros, Outcome: "case_resolved"})
		if _, err := db.Exec(`UPDATE ai_calls SET price_basis=? WHERE row_no=?`, basis, plantedAIDeskRowNo); err != nil {
			t.Fatal(err)
		}
	}
	plant("dear", 5_000_000, "book")
	plant("cheap", 2_000_000, "book")
	plant("cheap", 7_000_000, "fallback")
	plant("guessed", 9_000_000, "fallback")
	p := unitEconomicsSection(db)
	line := func(agent string) string {
		for _, l := range strings.Split(p, "\n") {
			if strings.HasPrefix(l, "  "+agent+" ") {
				return l
			}
		}
		t.Fatalf("no line for %s:\n%s", agent, p)
		return ""
	}
	for agent, want := range map[string][]string{
		"dear":    {" 5.00 per successful run (1 succeeded, 0 did not; 5.00 total)"},
		"cheap":   {" 1.00 per successful run (2 succeeded, 0 did not; 2.00 total;", "7.00 more was priced at the gateway's fallback rate", "too low"},
		"guessed": {" no figure (1 succeeded", "9.00 more was priced at the gateway's fallback rate"},
	} {
		for _, w := range want {
			if !strings.Contains(line(agent), w) {
				t.Errorf("%s does not say %q:\n%s", agent, w, line(agent))
			}
		}
	}
	if strings.Contains(line("dear"), "fallback") {
		t.Errorf("an agent with no estimate is given one:\n%s", line("dear"))
	}
}

// The note goes with an open figure.
func TestTheExecutiveLineOfAnOpenFigureKeepsItsNote(t *testing.T) {
	f := finops.ExecutiveFigure{KPI: finops.KPI{Name: "Cost", Value: "0.25", Unit: "USD per successful run", HasVal: true, Open: true, Note: "15.00 more.", Target: "trending down"}}
	if got, want := executiveFigureLine(f), "Cost: 0.25 USD per successful run (no previous period) [target trending down, no verdict: the target has no number]\n  15.00 more.\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// A month whose amounts do not fit together is refused in the packet, not
// printed wrapped.
func TestTheAISpendSectionRefusesATotalItCannotAdd(t *testing.T) {
	db := deliverTestDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{"one", "two"} {
		plantAICallRow(t, db, plantedAIRow{Agent: a, Model: a, Day: "2026-09-05", Micros: math.MaxInt64/2 + 1})
		if _, err := db.Exec(`UPDATE ai_calls SET price_basis='book' WHERE row_no=?`, plantedAIDeskRowNo); err != nil {
			t.Fatal(err)
		}
	}
	p := aiSpendSection(db)
	if !strings.Contains(p, "refused, ") || !strings.Contains(p, "too large to add up") || strings.Contains(p, "total:") {
		t.Errorf("the section reads:\n%s", p)
	}
	// Forwarded under identity warn mode, the same calls are added up first.
	if _, err := db.Exec(`UPDATE ai_calls SET identity_reason='agent_id_not_allowed'`); err != nil {
		t.Fatal(err)
	}
	if again := aiSpendSection(db); again != p {
		t.Errorf("with the calls forwarded under warn mode the section reads:\n%s", again)
	}
}
