package world_test

import (
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/money"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// useMeridian swaps the meridian estate in for one test and puts the default
// back, so no other test in the package ever sees it.
func useMeridian(t *testing.T) *world.Profile {
	t.Helper()
	if err := world.Use(world.MeridianEstate); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := world.Use(world.DefaultEstate); err != nil {
			t.Fatal(err)
		}
	})
	p := world.Current()
	if p == nil {
		t.Fatal("the meridian estate has no profile")
	}
	return p
}

func fingerprint() string {
	h := sha256.New()
	for _, r := range world.Generate() {
		fmt.Fprintf(h, "%s|%s|%s|%s|%s|%d|%v\n", r.Source, r.Day, r.Service, r.Team, r.Model, r.Billed, r.Quantity)
	}
	fmt.Fprintf(h, "%v|%v|%d|%d|%s|%s", world.Teams, world.Planted, len(world.Crew), len(world.Licences), world.FirstDay, world.LastDay)
	return fmt.Sprintf("%x", h.Sum(nil))
}

func TestTheDefaultEstateIsTheSameBeforeAndAfterASwap(t *testing.T) {
	before := fingerprint()
	if world.Name() != world.DefaultEstate || world.Current() != nil {
		t.Fatalf("the package starts on %q, want the default with no profile", world.Name())
	}
	useMeridian(t)
	if fingerprint() == before {
		t.Fatal("the meridian estate generated the default estate's ledger")
	}
	if err := world.Use(""); err != nil {
		t.Fatal(err)
	}
	if got := fingerprint(); got != before {
		t.Fatal("swapping to meridian and back changed the default estate")
	}
	if err := world.Use("nonesuch"); err == nil {
		t.Fatal("an unknown estate name was accepted")
	}
}

func TestMeridianEveryTeamsDecemberAISpendIsItsAgentsMonthToDate(t *testing.T) {
	p := useMeridian(t)
	got := map[string]money.Cents{}
	var total money.Cents
	for _, r := range world.Generate() {
		if r.Source == "ai" && r.Team != "" && r.Day[:7] == "2026-12" {
			got[r.Team] += r.Billed
			total += r.Billed
		}
	}
	if len(world.Teams) != 12 {
		t.Fatalf("%d teams, the scenario has 12", len(world.Teams))
	}
	for _, tm := range world.Teams {
		if want := p.TeamMTD(tm.Name); got[tm.Name] != want || want == 0 {
			t.Errorf("%s: December AI spend %s, its agents' month to date is %s", tm.Name, got[tm.Name], want)
		}
	}
	if want := money.Cents(56_168_138); total != want {
		t.Errorf("AI desk December total %s, the scenario's is %s", total, want)
	}
	for _, u := range p.Units {
		var s money.Cents
		for _, tm := range u.Teams {
			s += got[tm]
		}
		if s != u.MTD {
			t.Errorf("unit %s: %s against the scenario's %s", u.ID, s, u.MTD)
		}
	}
}

func TestMeridianClosedMonthsAreTheScenariosUnitSpend(t *testing.T) {
	p := useMeridian(t)
	unitOf := map[string]string{}
	for _, tm := range world.Teams {
		unitOf[tm.Name] = tm.Unit
	}
	got := map[string]money.Cents{}
	var shared = map[string]money.Cents{}
	for _, r := range world.Generate() {
		if r.Source != "ai" {
			continue
		}
		if r.Team == "" {
			shared[r.Day[:7]] += r.Billed
			continue
		}
		got[r.Day[:7]+"|"+unitOf[r.Team]] += r.Billed
	}
	months := p.ClosedMonths()
	if len(months) != 2 {
		t.Fatalf("closed months %v, want October and November", months)
	}
	for _, m := range p.Chargeback {
		if m.Status != "closed" {
			continue
		}
		var spend money.Cents
		for _, row := range m.Rows {
			spend += row.AISpend
			if g := got[m.Month+"|"+row.Unit]; g != row.AISpend {
				t.Errorf("%s %s: %s, the closed chargeback says %s", m.Month, row.Unit, g, row.AISpend)
			}
		}
		// The shared platform is 6.2% of the month's usage, to within the
		// per-day rounding.
		want := float64(spend) * 0.062
		if d := float64(shared[m.Month]) - want; d > 100 || d < -100 {
			t.Errorf("%s shared AI platform %s, want 6.2%% of %s", m.Month, shared[m.Month], spend)
		}
	}
}

func TestMeridianCloudDesksAreSizedToTheScenario(t *testing.T) {
	useMeridian(t)
	want := map[string]money.Cents{"aws": 148_000_000, "azure": 62_000_000, "gcp": 31_000_000, "onprem": 41_000_000, "saas": 18_500_000}
	got := map[string]money.Cents{}
	for _, r := range world.Generate() {
		if r.Day[:7] == "2026-11" {
			got[r.Source] += r.Billed
		}
	}
	for d, w := range want {
		if diff := (got[d] - w).Abs(); diff > w/1000 {
			t.Errorf("%s: November %s, the scenario sizes it at %s", d, got[d], w)
		}
	}
}

func TestMeridianBudgetsAreTheScenarios(t *testing.T) {
	p := useMeridian(t)
	var sum money.Cents
	for _, tm := range world.Teams {
		b, ok := p.AIBudget(tm.Name)
		if !ok || b <= 0 {
			t.Errorf("%s has no AI budget", tm.Name)
		}
		sum += b
	}
	if sum != money.Cents(144_300_000) {
		t.Errorf("team AI budgets add to %s, the units' to 1,443,000.00", sum)
	}
	if p.TeamOwner["finops"] != "n.foster" || p.TeamOwner["lending"] != "r.okafor" {
		t.Errorf("team owners %v", p.TeamOwner)
	}
	for _, tm := range world.Teams {
		if p.TeamOwner[tm.Name] == "" {
			t.Errorf("team %s has no owner", tm.Name)
		}
	}
}

func TestMeridianWindowAndCrew(t *testing.T) {
	useMeridian(t)
	if world.FirstDay != "2025-10-01" || world.LastDay != "2026-12-13" {
		t.Fatalf("window %s..%s", world.FirstDay, world.LastDay)
	}
	found := false
	for _, a := range world.Crew {
		if a.Name == "ai-spend-watch" && a.Desk == "ai" {
			found = true
		}
	}
	if !found {
		t.Fatal("ai-spend-watch is not on the AI desk")
	}
	for _, e := range world.Planted {
		if e.ID == "CC-A-1207" && (e.CausedBy != "agent://meridian.io/lending/loan-doc-reviewer" || e.AnomalyID != "CC-A-1207") {
			t.Errorf("CC-A-1207 is planted as %+v", e)
		}
	}
}

func TestMeridianGatewayCallsAddUpToEveryAgentAndTheLedger(t *testing.T) {
	p := useMeridian(t)
	calls := world.GatewayCalls()
	byAgent := map[string]int64{}
	byDay := map[string]int64{}
	heroRuns := map[string]map[string]bool{}
	var injection, loop bool
	for _, c := range calls {
		byAgent[c.Agent] += c.Micros
		byDay[c.Team+"|"+world.ServiceOfModel(c.Model)+"|"+c.Day] += c.Micros
		if c.Agent == p.HeroID && c.RunID != "" {
			if heroRuns[c.RunID] == nil {
				heroRuns[c.RunID] = map[string]bool{}
			}
			heroRuns[c.RunID][c.Model] = true
		}
		injection = injection || (c.RunID == world.InjectionRunID && c.Blocked)
		loop = loop || (c.RunID == world.LoopRunID && c.Blocked && c.BlockReason == "killed")
	}
	for _, a := range p.Agents {
		if byAgent[a.ID] != int64(a.MTD)*10_000 {
			t.Errorf("%s: calls add to %d micros, its month to date is %s", a.Name, byAgent[a.ID], a.MTD)
		}
	}
	ledger := map[string]int64{}
	for _, r := range world.Generate() {
		if r.Source == "ai" && r.Team != "" && r.Day[:7] == "2026-12" {
			ledger[r.Team+"|"+r.Service+"|"+r.Day] += int64(r.Billed) * 10_000
		}
	}
	for k, v := range ledger {
		if d := byDay[k] - v; d > 200_000 || d < -200_000 {
			t.Errorf("%s: calls %d micros, ledger %d", k, byDay[k], v)
		}
	}
	// The step is the hero's: its own day after 2 December is far above its
	// day before, more than the team's line rose, because the excess is its.
	heroDay := map[string]int64{}
	for _, c := range calls {
		if c.Agent == p.HeroID {
			heroDay[c.Day] += c.Micros
		}
	}
	if r := float64(heroDay["2026-12-03"]) / float64(heroDay["2026-12-01"]); r < 1.7 {
		t.Errorf("the hero's day rose %.2fx across its own step; the excess is not on it", r)
	}
	hero, _ := p.Agent(p.HeroID)
	switched := 0
	for _, ms := range heroRuns {
		if len(ms) > 1 {
			switched++
		}
	}
	if len(heroRuns) < hero.Runs || switched == 0 {
		t.Errorf("the hero exports %d runs (%d switched), the scenario has %d", len(heroRuns), switched, hero.Runs)
	}
	if !injection || !loop {
		t.Errorf("incident runs in the export: injection %v, loop %v", injection, loop)
	}
}

func TestTheEstateFlagFallsBackToItsVariable(t *testing.T) {
	t.Setenv(world.EstateEnv, "")
	if got := world.EstateEnvDefault(); got != world.DefaultEstate {
		t.Errorf("unset: %q", got)
	}
	t.Setenv(world.EstateEnv, " meridian ")
	if got := world.EstateEnvDefault(); got != world.MeridianEstate {
		t.Errorf("COSTCREW_ESTATE=meridian: %q", got)
	}
	if err := world.Use("atlantis"); err == nil {
		t.Error("an estate nobody built was accepted")
	}
}
