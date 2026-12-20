package anomaly_test

import (
	"testing"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/anomaly"
	"github.com/TAIPANBOX/costcrew/internal/detect"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// The meridian estate's two agent-caused findings are stored under the names
// the scenario and the stack's other consoles give them, and each names the
// agent that caused it, so a reader who follows CC-A-1207 from the gateway's
// console lands on the same finding here.
func TestMeridianPlantedFindingsKeepTheirNamesAndTheirAgents(t *testing.T) {
	if err := world.Use(world.MeridianEstate); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = world.Use(world.DefaultEstate) })
	db := seeded(t)
	if _, _, err := anomaly.Run(db, time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC), detect.Default(), nil); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ id, team, day, agent string }{
		{"CC-A-1207", "lending", "2026-12-02", "agent://meridian.io/lending/loan-doc-reviewer"},
		{"CC-A-1205", "support", "2026-12-05", "agent://meridian.io/support/tier1-chat-assistant-phone"},
	} {
		a, err := anomaly.Get(db, c.id)
		if err != nil {
			t.Errorf("%s is not stored under its own name: %v", c.id, err)
			continue
		}
		if a.Team != c.team || a.Day != c.day || a.CausedBy != c.agent {
			t.Errorf("%s: team %s, day %s, caused by %q", c.id, a.Team, a.Day, a.CausedBy)
		}
	}
}
