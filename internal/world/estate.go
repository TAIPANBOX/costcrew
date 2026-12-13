package world

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/TAIPANBOX/costcrew/internal/money"
)

// EstateEnv names the environment variable -estate falls back to.
const EstateEnv = "COSTCREW_ESTATE"

// EstateEnvDefault is -estate's default: COSTCREW_ESTATE, or the default
// estate.
func EstateEnvDefault() string {
	if v := strings.TrimSpace(os.Getenv(EstateEnv)); v != "" {
		return v
	}
	return DefaultEstate
}

// A seeded estate is chosen once, at start, before anything reads it.
//
// The console has always opened onto one generated estate, and every page,
// seed and test reads it through this package's variables (Teams, Crew,
// Planted, FirstDay, LastDay and the rest). A second estate is therefore a
// second set of values for those same variables, swapped in by Use, rather
// than a parameter threaded through two hundred call sites: a call site that
// forgot the parameter would quietly read the other estate.
//
// The default estate is the one every existing test and gate measures, and
// Use("default") restores it exactly: the snapshot below is taken before the
// first swap, from the same constructors the package initialised it with.

// Estate names.
const (
	DefaultEstate  = "default"
	MeridianEstate = "meridian"
)

// estateState is everything Use swaps.
type estateState struct {
	name           string
	teams          []Team
	desks          []Desk
	crew           []Agent
	planted        []Event
	catalogue      []Series
	shared         []Shared
	firstDay       string
	lastDay        string
	seatPrice      map[string]int64
	licenceProduct map[string]string
	licenceRenews  map[string]string
	commitments    []commitmentRow
	noiseByModel   bool
	quietNoise     bool
	post           func([]Row) []Row
	profile        *Profile
}

// current is the estate the package variables hold now. Its post step and
// profile are read by Generate and Current; the rest is a record of what was
// swapped in, so Use can restore it.
var current = estateState{name: DefaultEstate}

var saved *estateState

func capture() *estateState {
	sp := map[string]int64{}
	for k, v := range seatPrice {
		sp[k] = int64(v)
	}
	return &estateState{
		name: DefaultEstate, teams: Teams, desks: Desks, crew: Crew,
		planted: Planted, catalogue: Catalogue, shared: SharedCosts,
		firstDay: FirstDay, lastDay: LastDay, seatPrice: sp,
		licenceProduct: licenceProduct, licenceRenews: licenceRenews,
		commitments: commitmentSpec,
	}
}

// Estates is every estate Use accepts, in a fixed order.
func Estates() []string { return []string{DefaultEstate, MeridianEstate} }

// Use makes the named estate the one the package's variables hold. An empty
// name is the default. It must run before any seed or page reads the
// estate; the console calls it from its flags, a test calls it with a
// cleanup that restores the default.
func Use(name string) error {
	if saved == nil {
		saved = capture()
	}
	var next *estateState
	switch name {
	case "", DefaultEstate:
		next = saved
	case MeridianEstate:
		next = meridianState()
	default:
		names := Estates()
		sort.Strings(names)
		return fmt.Errorf("no estate named %q (known: %v)", name, names)
	}
	apply(next)
	return nil
}

func apply(s *estateState) {
	Teams, Desks, Crew, Planted = s.teams, s.desks, s.crew, s.planted
	Catalogue, SharedCosts = s.catalogue, s.shared
	FirstDay, LastDay = s.firstDay, s.lastDay
	seatPrice = map[string]money.Cents{}
	for k, v := range s.seatPrice {
		seatPrice[k] = money.Cents(v)
	}
	licenceProduct, licenceRenews = s.licenceProduct, s.licenceRenews
	commitmentSpec = s.commitments
	current = *s
	// The three planes are derived from the ledger once, at package start;
	// a new estate has a new ledger, so they are derived again.
	Licences = buildLicences()
	UtilisationRows = buildUtilisation()
	Commitments = buildCommitments()
}

// Name is the estate the package holds now.
func Name() string { return current.name }

// Current is the profile of the estate the package holds now: the
// organisation's own records beside the generated ledger (its units, people,
// business agents, budgets and closed periods). nil for the default estate,
// which has none.
func Current() *Profile { return current.profile }
