package finops

import (
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/money"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// A business outcome feed: per month and business unit, how many of the
// unit's own outcomes were produced (applications reviewed, alerts closed,
// conversations resolved) and what one costs when people do it alone. It is
// the denominator the cost-per-outcome KPI refuses to invent. An estate with
// a scenario (meridian) seeds it from the scenario's unit economics; the
// default estate has none, and the KPI keeps refusing there.
const outcomeSchema = `
CREATE TABLE IF NOT EXISTS business_outcomes(
  month TEXT NOT NULL, unit TEXT NOT NULL, outcome TEXT NOT NULL,
  outcomes INTEGER NOT NULL, person_cost_micros INTEGER NOT NULL,
  PRIMARY KEY(month, unit));
`

// UnitOutcome is one unit's month: its outcomes, its AI cost for the month
// (the AI desk's rows for the unit's teams; the shared platform line is not
// in it), and what one outcome costs done by people alone.
type UnitOutcome struct {
	Unit, Outcome string
	Outcomes      int
	AICost        money.Cents
	// Estimate is what the gateway priced at its fallback rate for the unit's
	// teams: in no cost (invariant 103), while what it bought is in Outcomes.
	Estimate  money.Micros
	PersonPer float64
}

// AIPerOutcome is the unit's AI cost per outcome, in dollars.
func (u UnitOutcome) AIPerOutcome() float64 {
	if u.Outcomes == 0 {
		return 0
	}
	return float64(u.AICost) / 100 / float64(u.Outcomes)
}

// SeedOutcomes writes an estate's business outcomes once: the scenario's
// open month as it states them, and each closed month's outcomes at the
// open month's AI cost per outcome, so a closed month's KPI is the same
// unit economic over that month's own spend. A store that holds outcomes
// already is left alone.
func SeedOutcomes(db *sql.DB, p *world.Profile) (int, error) {
	if p == nil || len(p.UnitEconomics) == 0 {
		return 0, nil
	}
	if _, err := db.Exec(outcomeSchema); err != nil {
		return 0, err
	}
	var have int
	if err := db.QueryRow(`SELECT COUNT(*) FROM business_outcomes`).Scan(&have); err != nil {
		return 0, err
	}
	if have > 0 {
		return 0, nil
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	n := 0
	put := func(month string, u world.UnitEconomics, outcomes int) error {
		_, err := tx.Exec(`INSERT INTO business_outcomes(month, unit, outcome, outcomes, person_cost_micros)
			VALUES (?,?,?,?,?)`, month, u.Unit, u.Outcome, outcomes, int64(math.Round(u.HumanPer*1e6)))
		n++
		return err
	}
	open := p.AsOf[:7]
	for _, u := range p.UnitEconomics {
		if err := put(open, u, u.OutcomesMTD); err != nil {
			return n, err
		}
		for _, m := range p.Chargeback {
			if m.Month == open || u.AIPer <= 0 {
				continue
			}
			for _, r := range m.Rows {
				if r.Unit == u.Unit {
					if err := put(m.Month, u, int(math.Round(float64(r.AISpend)/100/u.AIPer))); err != nil {
						return n, err
					}
				}
			}
		}
	}
	return n, tx.Commit()
}

// OutcomesByUnit is a month's business outcomes beside each unit's AI cost.
// No feed, or nothing for the month, is an empty list and no error.
func OutcomesByUnit(db *sql.DB, month string) ([]UnitOutcome, error) {
	var exists int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='business_outcomes'`).
		Scan(&exists); err != nil || exists == 0 {
		return nil, err
	}
	rows, err := db.Query(`SELECT unit, outcome, outcomes, person_cost_micros FROM business_outcomes
		WHERE month=? ORDER BY unit`, month)
	if err != nil {
		return nil, err
	}
	var out []UnitOutcome
	// The size of every count and amount, so a unit's sum and any sum of units fit.
	var size adder
	var outcomes, total, estimates int64
	for rows.Next() {
		var u UnitOutcome
		var micros int64
		if err := rows.Scan(&u.Unit, &u.Outcome, &u.Outcomes, &micros); err != nil {
			rows.Close()
			return nil, err
		}
		size.size(&outcomes, int64(u.Outcomes))
		u.PersonPer = float64(micros) / 1e6
		out = append(out, u)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	unitOf := map[string]string{}
	for _, t := range world.Teams {
		unitOf[t.Name] = t.Unit
	}
	cost := map[string]money.Cents{}
	crows, err := db.Query(`SELECT team, SUM(billed_cents) FROM charges
		WHERE source='ai' AND team IS NOT NULL AND team<>'' AND day LIKE ? GROUP BY team`, month+"%")
	if err != nil {
		return nil, tooLarge(err)
	}
	for crows.Next() {
		var team string
		var c int64
		if err := crows.Scan(&team, &c); err != nil {
			crows.Close()
			return nil, tooLarge(err)
		}
		size.size(&total, c)
		cost[unitOf[team]] += money.Cents(c)
	}
	crows.Close()
	if err := crows.Err(); err != nil {
		return nil, tooLarge(err)
	}
	estimate, err := fallbackByTeam(db, month)
	if err != nil {
		return nil, tooLarge(err)
	}
	byUnit := map[string]money.Micros{}
	for team, m := range estimate {
		size.size(&estimates, int64(m))
		byUnit[unitOf[team]] += m
	}
	if size.over {
		return nil, ErrTooLarge
	}
	for i := range out {
		out[i].AICost, out[i].Estimate = cost[out[i].Unit], byUnit[out[i].Unit]
	}
	return out, nil
}

// fallbackByTeam is what the gateway priced at its fallback rate this month,
// by team. The daily ledger holds none of it.
func fallbackByTeam(db *sql.DB, month string) (map[string]money.Micros, error) {
	if has, err := aiCallsTableExists(db); err != nil || !has {
		return nil, err
	}
	rows, err := db.Query(`SELECT COALESCE(team,''), SUM(billed_microusd) FROM ai_calls
		WHERE day LIKE ? AND `+connectors.FallbackPricedSQL+` GROUP BY 1`, month+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]money.Micros{}
	for rows.Next() {
		var team string
		var m money.Micros
		if err := rows.Scan(&team, &m); err != nil {
			return nil, err
		}
		out[team] = m
	}
	return out, tooLarge(rows.Err())
}

// outcomesLeftOut names the units' money that is in no cost, or "".
func outcomesLeftOut(us []UnitOutcome) string {
	var sum money.Micros
	for _, u := range us {
		sum += u.Estimate
	}
	return leftOut(sum)
}

// feedOfEstimates is the refusal of a feed whose units have outcomes this month,
// no spend in the ledger and an amount priced at the fallback rate; "" otherwise.
// Units that spent nothing at all have no feed figure either, and leave the
// cost per outcome to the runs.
func feedOfEstimates(us []UnitOutcome) string {
	var cost money.Cents
	var estimate money.Micros
	var n int
	for _, u := range us {
		cost += u.AICost
		estimate += u.Estimate
		n += u.Outcomes
	}
	if n == 0 || cost != 0 || estimate == 0 {
		return ""
	}
	return fmt.Sprintf("the units' own outcome feed has %d business outcomes this month, and their teams have no spend in "+
		"the ledger: %s of theirs was priced at the gateway's fallback rate. That is an estimate and not a bill, so there is "+
		"no cost to divide. The cost per successful run is another measure and does not take its place.", n, inFull(estimate))
}

// feedTooLarge is a month whose cost per outcome, in micro-dollars, does not
// fit in 64 bits: it is refused, never converted (invariant 99). The sums behind
// it are refused by OutcomesByUnit.
func feedTooLarge(us []UnitOutcome) bool {
	var cost money.Cents
	var n int
	for _, u := range us {
		cost += u.AICost
		n += u.Outcomes
	}
	// Ten thousand micro-dollars to the cent. 2^63 is the first float past int64.
	return n > 0 && math.Abs(float64(cost))*10_000/float64(n) >= math.MaxInt64
}

// outcomeSummary is the cost per outcome across every unit that reports
// one, the same work done by people alone, and a note naming the widest
// and narrowest gap.
func outcomeSummary(us []UnitOutcome) (perOutcome money.Micros, note string, ok bool) {
	var cost money.Cents
	var n int
	var person float64
	for _, u := range us {
		cost += u.AICost
		n += u.Outcomes
		person += u.PersonPer * float64(u.Outcomes)
	}
	if n == 0 || cost == 0 || feedTooLarge(us) {
		return 0, "", false
	}
	per := float64(cost) / 100 / float64(n)
	sorted := append([]UnitOutcome(nil), us...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].PersonPer/math.Max(sorted[i].AIPerOutcome(), 1e-9) >
			sorted[j].PersonPer/math.Max(sorted[j].AIPerOutcome(), 1e-9)
	})
	var parts []string
	for _, u := range []UnitOutcome{sorted[0], sorted[len(sorted)-1]} {
		parts = append(parts, fmt.Sprintf("%s %.2f per %s against %.2f by people",
			u.Unit, u.AIPerOutcome(), u.Outcome, u.PersonPer))
	}
	note = fmt.Sprintf("%d business outcomes across %d units this month, from the units' own outcome feed; "+
		"the same work by people alone averages %.2f. Widest and narrowest gap: %s.",
		n, len(us), person/float64(n), strings.Join(parts, "; "))
	return money.Micros(math.Round(per * 1e6)), note, true
}

// HasOutcomeFeed is whether the units' own outcomes are the month's
// denominator, in place of the runs an agent tagged.
func HasOutcomeFeed(db *sql.DB, month string) (bool, error) {
	us, err := OutcomesByUnit(db, month)
	if err != nil {
		return false, err
	}
	_, _, ok := outcomeSummary(us)
	return ok || feedTooLarge(us) || feedOfEstimates(us) != "", nil
}
