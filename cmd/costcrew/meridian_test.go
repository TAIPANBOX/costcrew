package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/money"
	"github.com/TAIPANBOX/costcrew/internal/store"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// The meridian estate, built the way an operator builds it: the binary,
// -estate meridian, an empty folder. Then the store it wrote is read back
// and held to the scenario: the AI desk's December spend per team is the
// sum of that team's agents, the two closed months carry each unit's spend
// and the shared platform at 6.2%, CC-A-1207 and CC-A-1205 are found under
// their own names and attributed to the agents that caused them, and the
// gateway export's run grain is in. The same folder then refuses to start
// under the default estate.
func TestTheMeridianEstateIsBuiltAndHeldToTheScenario(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "costcrew")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("building: %v\n%s", err, out)
	}
	data := filepath.Join(dir, "data")
	logPath := filepath.Join(dir, "boot.log")
	f, err := os.Create(logPath)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "-addr", "127.0.0.1:0", "-data", data, "-estate", "meridian")
	cmd.Env = append(os.Environ(), "COSTCREW_DEMO=1")
	cmd.Stdout, cmd.Stderr = f, f
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if !waitForLine(logPath, "listening", 180*time.Second) {
		_ = cmd.Process.Kill()
		b, _ := os.ReadFile(logPath)
		t.Fatalf("the meridian estate never reached listening:\n%s", b)
	}
	_ = cmd.Process.Kill()
	_, _ = cmd.Process.Wait()
	f.Close()

	if err := world.Use(world.MeridianEstate); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = world.Use(world.DefaultEstate) })
	p := world.Current()

	db, err := store.OpenReadOnly(data)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	for _, tm := range world.Teams {
		var got int64
		if err := db.QueryRow(`SELECT COALESCE(SUM(billed_cents),0) FROM charges
			WHERE source='ai' AND team=? AND day LIKE '2026-12%'`, tm.Name).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if want := p.TeamMTD(tm.Name); money.Cents(got) != want {
			t.Errorf("%s: December AI charges %s, its agents' month to date %s", tm.Name, money.Cents(got), want)
		}
	}
	for _, a := range p.Agents {
		var micros int64
		if err := db.QueryRow(`SELECT COALESCE(SUM(billed_microusd),0) FROM ai_calls WHERE agent=? AND blocked=0`, a.ID).Scan(&micros); err != nil {
			t.Fatal(err)
		}
		if micros != int64(a.MTD)*10_000 {
			t.Errorf("%s: gateway rows %d micros, month to date %s", a.Name, micros, a.MTD)
		}
	}

	// The closed months: per unit, AI desk direct spend and its share of the
	// shared platform, frozen.
	unitOf := map[string]string{}
	for _, tm := range world.Teams {
		unitOf[tm.Name] = tm.Unit
	}
	for _, m := range p.Chargeback {
		if m.Status != "closed" {
			continue
		}
		rows, err := db.Query(`SELECT team, direct_cents, allocated_cents FROM chargeback WHERE period=? AND source='ai'`, m.Month)
		if err != nil {
			t.Fatal(err)
		}
		direct, alloc := map[string]int64{}, map[string]int64{}
		n := 0
		for rows.Next() {
			var team string
			var d, a int64
			if err := rows.Scan(&team, &d, &a); err != nil {
				t.Fatal(err)
			}
			direct[unitOf[team]] += d
			alloc[unitOf[team]] += a
			n++
		}
		rows.Close()
		if n == 0 {
			t.Errorf("%s is not closed", m.Month)
			continue
		}
		for _, r := range m.Rows {
			if money.Cents(direct[r.Unit]) != r.AISpend {
				t.Errorf("%s %s: closed AI spend %s, scenario %s", m.Month, r.Unit, money.Cents(direct[r.Unit]), r.AISpend)
			}
			if d := money.Cents(alloc[r.Unit]) - r.Shared; d.Abs() > 100 {
				t.Errorf("%s %s: shared platform %s, scenario %s", m.Month, r.Unit, money.Cents(alloc[r.Unit]), r.Shared)
			}
		}
	}

	for _, c := range []struct{ id, team, agent string }{
		{"CC-A-1207", "lending", p.HeroID},
		{"CC-A-1205", "support", "agent://meridian.io/support/tier1-chat-assistant-phone"},
	} {
		var team, by, kind, handler, state string
		err := db.QueryRow(`SELECT COALESCE(team,''), COALESCE(caused_by,''), caused_by_kind,
			COALESCE(handled_by,''), state FROM anomalies WHERE id=?`, c.id).Scan(&team, &by, &kind, &handler, &state)
		if err != nil {
			t.Errorf("%s was not found: %v", c.id, err)
			continue
		}
		if team != c.team || by != c.agent || kind != "agent" || handler != "ai-spend-watch" {
			t.Errorf("%s: team %q caused by %q (%s), handled by %q", c.id, team, by, kind, handler)
		}
	}
	// The queue reads like a bank's: fifteen to twenty findings over the
	// fourteen months, three to five open, a couple dismissed with reasons,
	// and each found the morning after its day.
	var total, open, dismissed int
	_ = db.QueryRow(`SELECT COUNT(*), SUM(state IN ('open','triaged')), SUM(state='dismissed') FROM anomalies`).Scan(&total, &open, &dismissed)
	if total < 15 || total > 20 || open < 3 || open > 5 || dismissed < 2 {
		t.Errorf("%d findings, %d open, %d dismissed; a bank's year is 15-20, 3-5 open, a couple dismissed", total, open, dismissed)
	}
	for id, want := range map[string]string{"CC-A-1207": "2026-12-03T06:00:00Z", "CC-A-1205": "2026-12-06T06:00:00Z"} {
		var at string
		_ = db.QueryRow(`SELECT detected_at FROM anomalies WHERE id=?`, id).Scan(&at)
		if at != want {
			t.Errorf("%s detected at %q, want the morning after its day, %s", id, at, want)
		}
	}
	var unclosed int
	_ = db.QueryRow(`SELECT COUNT(*) FROM anomalies WHERE state IN ('accepted','dismissed')
		AND (closed_at IS NULL OR closed_at <= detected_at)`).Scan(&unclosed)
	if unclosed > 0 {
		t.Errorf("%d closed findings have no close after their detection", unclosed)
	}
	var heroRuns, routines int
	_ = db.QueryRow(`SELECT COUNT(DISTINCT run_id) FROM ai_calls WHERE agent=?`, p.HeroID).Scan(&heroRuns)
	_ = db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE goal LIKE 'Routine:%'`).Scan(&routines)
	if heroRuns < 8000 || routines == 0 {
		t.Errorf("hero runs %d, routine tasks %d", heroRuns, routines)
	}
	var owners int
	_ = db.QueryRow(`SELECT COUNT(*) FROM teams WHERE owner IS NOT NULL`).Scan(&owners)
	if owners != len(world.Teams) {
		t.Errorf("%d teams carry an owner, want %d", owners, len(world.Teams))
	}

	// The same folder under the default estate is refused, before anything
	// is seeded beside the meridian ledger.
	out, err := exec.Command(bin, "-addr", "127.0.0.1:0", "-data", data).CombinedOutput()
	if err == nil || !strings.Contains(string(out), `built from the "meridian" estate`) {
		t.Errorf("a meridian store started under the default estate: %v\n%s", err, out)
	}
}
