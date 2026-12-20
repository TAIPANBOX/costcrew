package history

import (
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/crew"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// The bank's queue is worked the way its own record says: the agent-caused
// step waits for a person, the cache incident is accepted, the planned moves
// are dismissed with the plan as the reason, a few are open, and every
// finding is dated the morning after its day. Its FinOps routines are on
// the board, the latest run of each waiting for a stamp.
func TestTheBankQueueIsWorkedAsItsRecordSays(t *testing.T) {
	if err := world.Use(world.MeridianEstate); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = world.Use(world.DefaultEstate) })
	db := seededStore(t)
	n, err := crew.SeedRoutines(db)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := crew.SeedRoutines(db); err != nil || again != 0 || n == 0 {
		t.Fatalf("routines: %d seeded, %d on a second run, %v", n, again, err)
	}
	if _, err := Seed(db, nil); err != nil {
		t.Fatal(err)
	}
	s := anomalyStates(t, db)
	if s["open"]+s["triaged"] < 3 || s["dismissed"] != 2 || s["explained"] != 2 || s["accepted"] < 5 {
		t.Errorf("states %v: want 3+ open or taken, 2 dismissed, 2 explained, the rest accepted", s)
	}
	var state, by, detected string
	if err := db.QueryRow(`SELECT state, handled_by, detected_at FROM anomalies WHERE id='CC-A-1207'`).
		Scan(&state, &by, &detected); err != nil {
		t.Fatal(err)
	}
	if state != "explained" || by != "ai-spend-watch" || detected != "2026-12-03T06:00:00Z" {
		t.Errorf("CC-A-1207: %s by %s, detected %s", state, by, detected)
	}
	var closed string
	if err := db.QueryRow(`SELECT state, closed_at FROM anomalies WHERE id='CC-A-1205'`).Scan(&state, &closed); err != nil {
		t.Fatal(err)
	}
	if state != "accepted" || closed[:10] != "2026-12-06" {
		t.Errorf("CC-A-1205: %s, closed %s; the fix landed the next afternoon", state, closed)
	}
	var dismissedWithPlan int
	_ = db.QueryRow(`SELECT COUNT(*) FROM anomalies WHERE state='dismissed' AND
		(reason LIKE 'Planned:%' OR reason LIKE 'By design:%')`).Scan(&dismissedWithPlan)
	if dismissedWithPlan != 2 {
		t.Errorf("%d dismissals carry the plan as their reason, want 2", dismissedWithPlan)
	}
	var drafts int
	_ = db.QueryRow(`SELECT COUNT(*) FROM artifacts a JOIN tasks t ON t.id=a.task
		WHERE t.goal LIKE 'Routine:%' AND a.state='draft'`).Scan(&drafts)
	if drafts == 0 {
		t.Error("no routine's latest finding waits for a stamp")
	}
}
