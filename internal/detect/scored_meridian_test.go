package detect_test

import (
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/detect"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// The meridian estate is scored the same way as the default one: every
// planted event that must be found is found, on the day it was planted and
// in its direction, and none of the controls is reported.
func TestMeridianPlantedEventsAreScored(t *testing.T) {
	if err := world.Use(world.MeridianEstate); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = world.Use(world.DefaultEstate) })
	ids := map[string]bool{}
	for _, e := range world.MustDetect() {
		ids[e.ID] = true
		f, ok := near(findingsFor(t, e), e.Day)
		if !ok {
			t.Errorf("%s was missed (%s)", e.ID, e.Why)
			continue
		}
		if (f.Direction == detect.Down) != (e.Shape == world.Drop) {
			t.Errorf("%s: direction %q for a %q", e.ID, f.Direction, e.Shape)
		}
	}
	for _, id := range []string{"CC-A-1207", "CC-A-1205"} {
		if !ids[id] {
			t.Errorf("%s is not planted as an event the detector must find", id)
		}
	}
	for _, e := range world.MustIgnore() {
		if f, ok := near(findingsFor(t, e), e.Day); ok {
			t.Errorf("control %s was reported: %s", e.ID, f.Excess)
		}
	}
}
