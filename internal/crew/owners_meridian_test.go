package crew_test

import (
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/crew"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// The bank's analysts are placed with its own people: the Head of FinOps
// and the desk heads the scenario names, and every team carries its head as
// owner, so no agent sits under the installer's name.
func TestTheBanksOwnersAreItsOwnPeople(t *testing.T) {
	if err := world.Use(world.MeridianEstate); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = world.Use(world.DefaultEstate) })
	db, au := withRoster(t)
	p := world.Current()
	accounts, _, err := crew.SeedOwners(db, au, "installer")
	if err != nil {
		t.Fatal(err)
	}
	if accounts != len(p.Owners) {
		t.Errorf("created %d accounts, the scenario names %d owners", accounts, len(p.Owners))
	}
	if n := ownerCounts(t, db)["installer"]; n != 0 {
		t.Errorf("%d analysts left under the installer", n)
	}
	for team, head := range p.TeamOwner {
		var owner string
		if err := db.QueryRow(`SELECT COALESCE(owner,'') FROM teams WHERE name=?`, team).Scan(&owner); err != nil || owner != head {
			t.Errorf("team %s owned by %q, its head is %s (%v)", team, owner, head, err)
		}
	}
}
