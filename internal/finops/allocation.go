// Package finops is the money work: giving shared cost an owner, closing a
// period so the numbers stop moving, and saying what the crew found.
//
// The distinction the whole package turns on is between cost that has a team
// and cost that does not. Direct cost is easy and nobody needs a product for
// it. What a FinOps team is actually asked to do is take the quarter of the
// bill that arrived with nobody's name on it and give it one, defensibly
// enough that the team it lands on does not simply refuse it.
package finops

import (
	"database/sql"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/TAIPANBOX/costcrew/internal/money"
)

// Method is how one pot of shared cost is split.
type Method string

const (
	// Proportional splits by each team's direct usage, which is the default
	// because it is the one a team argues with least: you pay for the discount
	// in proportion to what you used it on.
	Proportional Method = "proportional-usage"
	// Even splits equally, for a cost that exists because the organisation
	// exists rather than because anybody used anything.
	Even Method = "even-split"
	// Unallocated leaves it where it is, on purpose and visibly.
	Unallocated Method = "unallocated"
)

// Rule says what to do with one category of shared cost on one desk.
type Rule struct {
	ID       int
	Source   string // * for every desk
	Category string // Purchase, Tax, Credit
	Method   Method
	Note     string
}

const Schema = `
CREATE TABLE IF NOT EXISTS allocation_rules(
  id INTEGER PRIMARY KEY, source TEXT NOT NULL, category TEXT NOT NULL,
  method TEXT NOT NULL, note TEXT);
CREATE TABLE IF NOT EXISTS chargeback(
  period TEXT NOT NULL, source TEXT NOT NULL, team TEXT NOT NULL,
  direct_cents INTEGER NOT NULL, allocated_cents INTEGER NOT NULL,
  frozen_at TEXT, closed_by TEXT,
  PRIMARY KEY (period, source, team));
` + unitRulesSchema

// SeedRules writes the defaults, each with the reason it is the default.
func SeedRules(db *sql.DB) error {
	if _, err := db.Exec(Schema); err != nil {
		return err
	}
	var have int
	if err := db.QueryRow(`SELECT COUNT(*) FROM allocation_rules`).Scan(&have); err != nil {
		return err
	}
	if have > 0 {
		return nil
	}
	defaults := []Rule{
		{Source: "*", Category: "Purchase", Method: Proportional,
			Note: "A commitment is bought against usage, so it is split by usage. " +
				"The team that used the most of it carries the most of it."},
		{Source: "*", Category: "Tax", Method: Proportional,
			Note: "Tax follows the bill it was charged on."},
		{Source: "*", Category: "Credit", Method: Proportional,
			Note: "A discount is shared the way the spend that earned it was."},
	}
	for _, r := range defaults {
		if _, err := db.Exec(`INSERT INTO allocation_rules(source, category, method, note)
			VALUES (?,?,?,?)`, r.Source, r.Category, string(r.Method), r.Note); err != nil {
			return err
		}
	}
	return nil
}

func Rules(db *sql.DB) ([]Rule, error) {
	rows, err := db.Query(`SELECT id, source, category, method, COALESCE(note,'')
		FROM allocation_rules ORDER BY source, category`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Rule
	for rows.Next() {
		var r Rule
		var m string
		if err := rows.Scan(&r.ID, &r.Source, &r.Category, &m, &r.Note); err != nil {
			return nil, err
		}
		r.Method = Method(m)
		out = append(out, r)
	}
	return out, rows.Err()
}

func SetRule(db *sql.DB, id int, method Method) error {
	switch method {
	case Proportional, Even, Unallocated:
	default:
		return fmt.Errorf("no such method: %q", method)
	}
	res, err := db.Exec(`UPDATE allocation_rules SET method=? WHERE id=?`, string(method), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("no such rule")
	}
	return nil
}

// ------------------------------------------------------------- allocation

// TeamCost is one team's month: what it spent directly, what was pushed onto
// it, and the two added together.
type TeamCost struct {
	Source    string
	Team      string
	Direct    money.Cents
	Allocated money.Cents
	Shares    map[string]money.Cents // which pot each allocated slice came from
}

func (t TeamCost) Loaded() money.Cents { return t.Direct + t.Allocated }

// Allocation is a month's answer, and it carries what it could NOT place as a
// first-class number rather than folding it in and hoping.
type Allocation struct {
	Period      string
	Teams       []TeamCost
	Direct      money.Cents
	Shared      money.Cents
	Placed      money.Cents
	Unallocated money.Cents
	Coverage    float64 // direct + placed, over the whole bill

	// BySource is the same four totals, broken down per desk. Added for
	// C9 (internal/finops/dataquality.go), which measures a DESK's own
	// untagged and unallocated share against T.untagged, never the whole
	// estate's: the KPI page's "unallocated-share" already reads Direct,
	// Shared and Unallocated above for the practice as a whole, and this is
	// the same arithmetic run once more, per source, from inside the SAME
	// pass rather than a second query that could disagree with it.
	BySource map[string]SourceAllocation
}

// SourceAllocation is one desk's own share of a month's Direct, Shared,
// Placed and Unallocated cost -- the same four fields Allocation carries for
// the whole estate.
type SourceAllocation struct {
	Direct, Shared, Placed, Unallocated money.Cents
}

// addSource folds one source's contribution into the per-source map. Go will
// not let a caller take the address of a map value directly
// (`&m[k]`), so this is the get-copy-modify-set every call site below shares
// rather than four copies of the same three lines.
func addSource(m map[string]SourceAllocation, source string, direct, shared, placed, unallocated money.Cents) {
	e := m[source]
	e.Direct += direct
	e.Shared += shared
	e.Placed += placed
	e.Unallocated += unallocated
	m[source] = e
}

// sharedCostPot is one row of shared cost with no team: a source, a
// category and an amount, before any rule has been applied to it.
type sharedCostPot struct {
	Source, Category string
	Amount           money.Cents
}

// halfOf64 bounds the direct and the shared cost of a month each, so the two
// added, whichever way a page cuts them, fit in 64 bits (invariant 99).
const halfOf64 = math.MaxInt64 / 2

// directCosts reads the rows that already have a team: source -> team ->
// cents, and the grand total. Factored out of Allocate so UnallocatedPots
// (below) can walk the exact same rows -- "len(teams) == 0, nothing on this
// desk to carry it" is a property of THIS map, and a second, separately
// written copy of the query is how the two functions would end up
// disagreeing about it.
func directCosts(db *sql.DB, period string) (map[string]map[string]money.Cents, money.Cents, error) {
	direct := map[string]map[string]money.Cents{}
	var total money.Cents
	rows, err := db.Query(`SELECT source, team, SUM(billed_cents) FROM charges
		WHERE substr(day,1,7)=? AND team IS NOT NULL AND team <> ''
		GROUP BY 1,2 ORDER BY 1,2`, period)
	if err != nil {
		return nil, 0, tooLarge(err)
	}
	defer rows.Close()
	var size adder
	var whole int64 // the size of every amount, so no part of it can wrap
	for rows.Next() {
		var src, team string
		var v int64
		if err := rows.Scan(&src, &team, &v); err != nil {
			return nil, 0, tooLarge(err)
		}
		if direct[src] == nil {
			direct[src] = map[string]money.Cents{}
		}
		size.size(&whole, v)
		direct[src][team] += money.Cents(v)
		total += money.Cents(v)
	}
	if size.over || whole > halfOf64 {
		return nil, 0, ErrTooLarge
	}
	return direct, total, tooLarge(rows.Err())
}

// sharedCostPots reads the rows that have no team: one pot per (source,
// category), and the grand total.
func sharedCostPots(db *sql.DB, period string) ([]sharedCostPot, money.Cents, error) {
	var pots []sharedCostPot
	var total money.Cents
	rows, err := db.Query(`SELECT source, category, SUM(billed_cents) FROM charges
		WHERE substr(day,1,7)=? AND (team IS NULL OR team='')
		GROUP BY 1,2 ORDER BY 1,2`, period)
	if err != nil {
		return nil, 0, tooLarge(err)
	}
	defer rows.Close()
	var size adder
	var whole int64
	for rows.Next() {
		var p sharedCostPot
		var v int64
		if err := rows.Scan(&p.Source, &p.Category, &v); err != nil {
			return nil, 0, tooLarge(err)
		}
		p.Amount = money.Cents(v)
		size.size(&whole, v)
		total += p.Amount
		pots = append(pots, p)
	}
	if size.over || whole > halfOf64 {
		return nil, 0, ErrTooLarge
	}
	return pots, total, tooLarge(rows.Err())
}

// ruleFor is the rule that applies to one (source, category) pot: the
// source-specific rule when one exists, else the wildcard ("*") rule, else
// ok=false when neither does. Allocate's own inline resolution before this
// refactor, extracted so UnallocatedPots can report the SAME rule's id, not
// only the method it resolves to -- "unallocated with the rule ids that
// produced it" (C2-SPEC.md section 2) needs the id, and a second copy of
// this loop is exactly how it would drift from what Allocate itself applies.
func ruleFor(rules []Rule, source, category string) (Rule, bool) {
	var wildcard Rule
	haveWildcard := false
	for _, r := range rules {
		if r.Category != category {
			continue
		}
		if r.Source == source {
			return r, true
		}
		if r.Source == "*" {
			wildcard, haveWildcard = r, true
		}
	}
	return wildcard, haveWildcard
}

// Allocate splits a month's shared cost across the teams that spent directly.
//
// Money is redistributed in CENTS and the remainder is handed to the largest
// team rather than dropped. Splitting 100.00 three ways loses a cent to
// rounding, and a chargeback that does not add up to the invoice is one the
// finance team sends straight back.
func Allocate(db *sql.DB, period string) (Allocation, error) {
	out := Allocation{Period: period, BySource: map[string]SourceAllocation{}}

	rules, err := Rules(db)
	if err != nil {
		return out, err
	}

	direct, directTotal, err := directCosts(db, period)
	if err != nil {
		return out, err
	}
	out.Direct = directTotal
	for src, teams := range direct {
		var srcDirect money.Cents
		for _, amt := range teams {
			srcDirect += amt
		}
		addSource(out.BySource, src, srcDirect, 0, 0, 0)
	}

	pots, sharedTotal, err := sharedCostPots(db, period)
	if err != nil {
		return out, err
	}
	out.Shared = sharedTotal
	for _, p := range pots {
		addSource(out.BySource, p.Source, 0, p.Amount, 0, 0)
	}

	alloc := map[string]map[string]TeamCost{}
	get := func(src, team string) TeamCost {
		if alloc[src] == nil {
			alloc[src] = map[string]TeamCost{}
		}
		tc, ok := alloc[src][team]
		if !ok {
			tc = TeamCost{Source: src, Team: team, Shares: map[string]money.Cents{}}
		}
		return tc
	}

	for src, teams := range direct {
		for team, amt := range teams {
			tc := get(src, team)
			tc.Direct = amt
			alloc[src][team] = tc
		}
	}

	for _, p := range pots {
		r, ok := ruleFor(rules, p.Source, p.Category)
		m := Unallocated
		if ok {
			m = r.Method
		}
		if m == Unallocated {
			out.Unallocated += p.Amount
			addSource(out.BySource, p.Source, 0, 0, 0, p.Amount)
			continue
		}
		teams := direct[p.Source]
		if len(teams) == 0 {
			// Nothing on this desk to carry it. Left where it is and counted,
			// rather than quietly spread onto teams that never touched it.
			out.Unallocated += p.Amount
			addSource(out.BySource, p.Source, 0, 0, 0, p.Amount)
			continue
		}
		names := make([]string, 0, len(teams))
		for t := range teams {
			names = append(names, t)
		}
		sort.Strings(names)

		var basis money.Cents
		for _, t := range names {
			if m == Even {
				basis += 1
			} else {
				basis += teams[t]
			}
		}
		if basis == 0 {
			out.Unallocated += p.Amount
			addSource(out.BySource, p.Source, 0, 0, 0, p.Amount)
			continue
		}

		var placed money.Cents
		biggest, biggestAmt := names[0], money.Cents(0)
		for _, t := range names {
			var share money.Cents
			if m == Even {
				share = money.Cents(int64(p.Amount) / int64(len(names)))
			} else {
				share = money.Cents(int64(p.Amount) * int64(teams[t]) / int64(basis))
			}
			tc := get(p.Source, t)
			tc.Allocated += share
			tc.Shares[p.Category] += share
			alloc[p.Source][t] = tc
			placed += share
			if teams[t] > biggestAmt {
				biggest, biggestAmt = t, teams[t]
			}
		}
		// The remainder goes somewhere rather than nowhere. A chargeback that
		// does not add up to the invoice is one finance sends back.
		if rem := p.Amount - placed; rem != 0 {
			tc := get(p.Source, biggest)
			tc.Allocated += rem
			tc.Shares[p.Category] += rem
			alloc[p.Source][biggest] = tc
			placed += rem
		}
		out.Placed += placed
		addSource(out.BySource, p.Source, 0, 0, placed, 0)
	}

	for _, teams := range alloc {
		for _, tc := range teams {
			out.Teams = append(out.Teams, tc)
		}
	}
	sort.Slice(out.Teams, func(i, j int) bool {
		if out.Teams[i].Source != out.Teams[j].Source {
			return out.Teams[i].Source < out.Teams[j].Source
		}
		return out.Teams[i].Loaded() > out.Teams[j].Loaded()
	})

	total := out.Direct + out.Shared
	if total != 0 {
		out.Coverage = float64(out.Direct+out.Placed) / float64(total) * 100
	}
	return out, nil
}

// UnallocatedPot is one pot of shared cost that stayed unplaced this period,
// individually, and why: the rule (by id) that left it there, when one
// exists, or the data reason none could. RuleID is 0 exactly when no rule,
// source-specific or wildcard, names this category at all -- Method is then
// "" too, since there is nothing to report.
type UnallocatedPot struct {
	Source, Category string
	Amount           money.Cents
	RuleID           int
	Method           Method
	Reason           string
}

// UnallocatedPots is Allocate's own unallocated pots, individually, each
// with the rule that produced it: C2-SPEC.md section 2, "unallocated with
// the rule ids that produced it". It walks the exact same rows and the exact
// same rule resolution Allocate itself uses (directCosts, sharedCostPots,
// ruleFor), so the two can never disagree about which pots ended up
// unallocated or why; TestUnallocatedPotsSumToTheAllocationsOwnUnallocatedTotal
// holds that agreement as a test rather than only as a comment.
func UnallocatedPots(db *sql.DB, period string) ([]UnallocatedPot, error) {
	rules, err := Rules(db)
	if err != nil {
		return nil, err
	}
	direct, _, err := directCosts(db, period)
	if err != nil {
		return nil, err
	}
	pots, _, err := sharedCostPots(db, period)
	if err != nil {
		return nil, err
	}

	var out []UnallocatedPot
	for _, p := range pots {
		r, ok := ruleFor(rules, p.Source, p.Category)
		if !ok {
			out = append(out, UnallocatedPot{
				Source: p.Source, Category: p.Category, Amount: p.Amount,
				Reason: "no allocation rule names this category, on this desk or on any",
			})
			continue
		}
		if r.Method == Unallocated {
			out = append(out, UnallocatedPot{
				Source: p.Source, Category: p.Category, Amount: p.Amount,
				RuleID: r.ID, Method: r.Method,
				Reason: fmt.Sprintf("rule %d leaves it unallocated: %s", r.ID, r.Note),
			})
			continue
		}
		teams := direct[p.Source]
		if len(teams) == 0 {
			out = append(out, UnallocatedPot{
				Source: p.Source, Category: p.Category, Amount: p.Amount,
				RuleID: r.ID, Method: r.Method,
				Reason: fmt.Sprintf("rule %d splits by %s, but nothing on this desk to carry it",
					r.ID, MethodNote(r.Method)),
			})
			continue
		}
		var basis money.Cents
		for _, amt := range teams {
			if r.Method == Even {
				basis += 1
			} else {
				basis += amt
			}
		}
		if basis == 0 {
			out = append(out, UnallocatedPot{
				Source: p.Source, Category: p.Category, Amount: p.Amount,
				RuleID: r.ID, Method: r.Method,
				Reason: fmt.Sprintf("rule %d splits proportionally, but every team's usage "+
					"nets to zero this period, so there is nothing to split by", r.ID),
			})
		}
	}
	return out, nil
}

// Months lists the periods the estate covers, newest first.
func Months(db *sql.DB) ([]string, error) {
	rows, err := db.Query(`SELECT DISTINCT substr(day,1,7) FROM charges ORDER BY 1 DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func MethodNote(m Method) string {
	switch m {
	case Proportional:
		return "split by each team's direct usage"
	case Even:
		return "split equally between the teams on the desk"
	case Unallocated:
		return "left where it is, and counted as unallocated"
	}
	return string(m)
}

func ValidMethods() []Method { return []Method{Proportional, Even, Unallocated} }

func MethodFrom(s string) (Method, error) {
	for _, m := range ValidMethods() {
		if strings.EqualFold(string(m), s) {
			return m, nil
		}
	}
	return "", fmt.Errorf("no such method: %q", s)
}

// BudgetsFor is one desk's budgets in one month, which the desk page needs
// without the whole history the budgets page shows.
func BudgetsFor(db *sql.DB, source, period string) ([]struct {
	Team                     string
	Budget, Actual, Variance money.Cents
}, error) {
	rows, err := db.Query(`
		SELECT b.team, b.budget_cents, COALESCE(a.spent,0)
		FROM budgets b
		LEFT JOIN (SELECT team, SUM(billed_cents) spent FROM charges
		           WHERE source=? AND category='Usage' AND substr(day,1,7)=?
		           GROUP BY 1) a ON a.team = b.team
		WHERE b.source=? AND b.month=? ORDER BY b.team`,
		source, period, source, period)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []struct {
		Team                     string
		Budget, Actual, Variance money.Cents
	}
	for rows.Next() {
		var team string
		var budget, actual int64
		if err := rows.Scan(&team, &budget, &actual); err != nil {
			return nil, err
		}
		out = append(out, struct {
			Team                     string
			Budget, Actual, Variance money.Cents
		}{team, money.Cents(budget), money.Cents(actual),
			money.Cents(actual) - money.Cents(budget)})
	}
	return out, rows.Err()
}
