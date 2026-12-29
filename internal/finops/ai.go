package finops

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/money"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// LatestRealAIMonth is the most recent month with real (provenance IS NOT
// NULL) AI charges, if any. The AI page uses it to decide which month to
// show once a connector has written real rows: unlike the generated world,
// whose "current" month is fixed at world.LastDay, real data lands on
// whatever month the imported file happens to cover, and a page that kept
// looking at the generated world's own last day would show nothing real
// simply because the file was for a different month.
func LatestRealAIMonth(db *sql.DB) (month string, ok bool, err error) {
	var day sql.NullString
	err = db.QueryRow(`SELECT MAX(day) FROM charges
		WHERE source='ai' AND unit='tokens' AND provenance IS NOT NULL`).Scan(&day)
	if err != nil {
		return "", false, err
	}
	// A month whose every call was priced at the gateway's fallback rate has
	// no charges row (invariant 103), and is still a month of real calls.
	if has, err := aiCallsTableExists(db); err != nil {
		return "", false, err
	} else if has {
		var calls sql.NullString
		if err := db.QueryRow(`SELECT MAX(day) FROM ai_calls`).Scan(&calls); err != nil {
			return "", false, err
		}
		if calls.Valid && (!day.Valid || calls.String > day.String) {
			day = calls
		}
	}
	if !day.Valid || len(day.String) < 7 {
		return "", false, nil
	}
	return day.String[:7], true, nil
}

// AIUnits reads the AI desk's economics for one month from the STORE, the
// way world.AIUnits() reads them from the generated series in memory. The AI
// page uses this once real rows exist and falls back to world.AIUnits()
// otherwise, so a fresh install still has something to show.
//
// o is the month's Outcomes, read once and handed in: what a refused figure
// still knows is how the runs ended, and that is all this takes from it.
//
// Tagged says which Actions this call returned: the month's runs that
// ended with an outcome, each counted once, in the team and model of the call
// that set it (invariant 121), when there are any; or the same fixed
// ratio world.AIUnits() uses when none do. It is a MONTH-WIDE decision, not
// a per-row one — mixing tagged and estimated Actions within the same
// column would print two different kinds of number with nothing to tell
// them apart, and the page says which one it printed.
func AIUnits(db *sql.DB, month string, o RunOutcomes) (AIUnitTable, error) {
	var t AIUnitTable
	if o.ends == nil {
		return t, errors.New("the month's calls were not read, so what ended in them is unknown")
	}
	// provenance IS NOT NULL: without it this reads the GENERATED rows too,
	// since they are also source='ai' AND unit='tokens', and the AI page
	// would then say "read from a connector" on an install where nothing
	// was ever imported — found by the parity gate comparing a fresh
	// install against itself, where /ai differed only in that label despite
	// neither server ever having imported anything.
	rows, err := db.Query(`SELECT COALESCE(team,''), model,
			COALESCE(SUM(billed_cents),0), COALESCE(SUM(quantity),0)
		FROM charges WHERE source='ai' AND unit='tokens' AND provenance IS NOT NULL
			AND day LIKE ?
		GROUP BY COALESCE(team,''), model`, month+"%")
	if err != nil {
		return t, err
	}
	type key struct{ team, model string }
	byKey := map[key]*world.AIUnit{}
	for rows.Next() {
		var team, model string
		var cents int64
		var qty float64
		if err := rows.Scan(&team, &model, &cents, &qty); err != nil {
			rows.Close()
			return t, err
		}
		byKey[key{team, model}] = &world.AIUnit{
			Month: month, Team: team, Model: model,
			Cost: money.Cents(cents), Tokens: int64(qty),
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return t, err
	}
	rows.Close()

	for k, e := range o.ends {
		t.Tagged = true
		if u, ok := byKey[key(k)]; ok {
			u.Actions += e.runs
			t.Estimated += e.estimated
		} else {
			t.NoRow += e.runs
		}
	}

	if !t.Tagged {
		// The same fixed ratio world.AIUnits() uses, for the same reason:
		// there is nothing else to derive it from until an outcome is
		// tagged.
		for _, u := range byKey {
			u.Actions = int(u.Tokens / 4_800)
			u.Deflected = u.Actions * 38 / 100
		}
	}

	keys := make([]key, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	// Sorted, not map order: invariant 7 (TestAIUnitsAreOrderedTheSameEveryCall,
	// TestPagesRenderTheSameTwice) exists precisely because ranging a Go map
	// is a rotation from a random start, not a shuffle, and the store-backed
	// path must hold the same property the in-memory one does.
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].team != keys[j].team {
			return keys[i].team < keys[j].team
		}
		return keys[i].model < keys[j].model
	})
	t.Units = make([]world.AIUnit, 0, len(keys))
	for _, k := range keys {
		t.Units = append(t.Units, *byKey[k])
	}
	return t, nil
}

// AIUnitTable is the AI page's table of price and volume.
type AIUnitTable struct {
	Units     []world.AIUnit
	Tagged    bool // Actions are runs that ended with an outcome, not a ratio
	NoRow     int  // runs that ended in a call whose team and model have no row
	Estimated int  // of the Actions, runs with an amount that is in no row's cost
}

// ActionsNote says what the Actions column does not hold, or "".
func (t AIUnitTable) ActionsNote() string {
	var out []string
	if n := t.NoRow; n > 0 {
		out = append(out, fmt.Sprintf("%d more %s ended with an outcome and %s in no row above: the call that set it is for a team "+
			"and model with no spend this month, as when the gateway refused it or priced it at its fallback rate.",
			n, plural(n, "run", "runs"), plural(n, "is", "are")))
	}
	if n := t.Estimated; n > 0 {
		out = append(out, fmt.Sprintf("%d of these actions %s a run with an amount priced at the gateway's fallback rate, which is in no "+
			"cost here, so Per action is too low in %s row.", n, plural(n, "is", "are each"), plural(n, "its", "their")))
	}
	return strings.Join(out, " ")
}

// AgentAIRow is one agent's economics for the month, read from ai_calls
// rather than from charges: charges has no agent column, by design, because
// the daily ledger is where a team's spend is reconciled and an individual
// agent's calls are not.
//
// Cost is money.Micros, not money.Cents: this is a PER-AGENT figure, not a
// daily-ledger sum, and an agent whose calls this month are all a few tenths
// of a cent each must not print as $0.00. Micros.String() shows four
// decimals for exactly that case and two otherwise, so this prints the same
// way charges.billed_cents does once the amount clears a cent.
type AgentAIRow struct {
	Agent        string
	Calls        int
	Tokens       int64
	Cost         money.Micros
	BlockedCalls int
	// Credential is true when Agent is not an agent at all but the
	// credential a call was made with: TokenFuse 1.7.0 files a call refused
	// for identity under key:<key id>, never under the agent id it claimed
	// (invariant 90).
	Credential bool
	// Blocked is BlockedCalls split by the reason the gateway gave, largest
	// first; a reason of "" with Known false is a blocked row from an export
	// written before TokenFuse 1.7.0, which carried no reason at all.
	Blocked []ReasonCount
	// WarnedCalls is how many of the row's calls the gateway forwarded
	// although its identity check failed (TOKENFUSE_IDENTITY_STRICT=warn),
	// and WarnedCost what they cost. They are in Calls and Cost too: real
	// spend, filed under the agent id each claimed (invariant 100).
	WarnedCalls int
	WarnedCost  money.Micros
	// FallbackCalls and FallbackCost are the row's calls the gateway priced at
	// a basis other than its book: an estimate, kept out of Cost (invariant
	// 103).
	FallbackCalls int
	FallbackCost  money.Micros
}

// Spent is true when the agent had something to pay for this month: a call the
// gateway let through, or a charge with no call of its own (invariant 119),
// whose money would otherwise leave every figure divided by outcomes.
func (r AgentAIRow) Spent() bool { return r.Calls > r.BlockedCalls || r.Cost != 0 }

// CredentialPrefix is how TokenFuse 1.7.0 files a call refused for identity:
// under the credential, key:<key id>. It cannot be mistaken for an agent id,
// which is an agent:// URI or a plain name.
const CredentialPrefix = "key:"

// IsCredential says whether an ai_calls agent is a credential, not an agent.
func IsCredential(agent string) bool { return strings.HasPrefix(agent, CredentialPrefix) }

// ReasonCount is one block reason and how many calls it stopped.
type ReasonCount struct {
	Reason string
	Known  bool // false: the row's export carried no x_block_reason column
	Calls  int
	Filers int // distinct agents or credentials the calls are filed under
}

// Label is the reason as the page prints it.
func (r ReasonCount) Label() string {
	if !r.Known {
		return "not in this export"
	}
	if r.Reason == "" {
		return "none given"
	}
	return r.Reason
}

// IdentityMismatch is the one reason this console reads more into than its
// name: the gateway refused the call because the agent id it carried did
// not belong to the credential that sent it, so it was never forwarded.
const IdentityMismatch = "identity_mismatch"

// Meaning is what a reader can take from a reason, and no more. The reasons
// are TokenFuse's Breaker's own wire strings; only the ones whose meaning is
// in their name, or that this console's invariant 89 is about, are spelled
// out, and every other one is named as the gateway named it.
func (r ReasonCount) Meaning() string {
	switch {
	case !r.Known:
		return "The export was written before TokenFuse 1.7.0, which did not say why a call " +
			"was blocked; a refusal for identity in it is filed under the agent the caller claimed."
	case r.Reason == IdentityMismatch:
		return "The agent id did not belong to the credential that sent it. The call was not " +
			"forwarded, nothing was spent, and it is filed under the credential, not the agent it claimed."
	case r.Reason == "budget_exceeded":
		return "The run's budget would have been passed. What the gateway reserved before " +
			"refusing is not carried in the export."
	case r.Reason == "unit_budget_exceeded":
		return "The business unit's budget would have been passed. What the gateway reserved " +
			"before refusing is not carried in the export."
	case r.Reason == "":
		return "Blocked with no reason in the row."
	default:
		return "Refused by the gateway for the reason it names. What it reserved before " +
			"refusing is not carried in the export."
	}
}

// BlockedByReason is the month's blocked calls grouped by the reason the
// gateway gave, largest first, ties on the reason so the order is the same on
// every render (invariant 7).
func BlockedByReason(db *sql.DB, month string) ([]ReasonCount, error) {
	rows, err := db.Query(`SELECT block_reason IS NOT NULL, COALESCE(block_reason,''),
			COUNT(*), COUNT(DISTINCT agent)
		FROM ai_calls WHERE day LIKE ? AND blocked=1
		GROUP BY block_reason IS NOT NULL, COALESCE(block_reason,'')
		ORDER BY 3 DESC, 1 DESC, 2 ASC`, month+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ReasonCount
	for rows.Next() {
		var r ReasonCount
		if err := rows.Scan(&r.Known, &r.Reason, &r.Calls, &r.Filers); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ExportMix counts the month's calls by the export that wrote them: rows
// whose file carried TokenFuse 1.7.0's x_key_id column, and rows whose file
// did not (ai_calls.key_id NULL, invariant 89).
func ExportMix(db *sql.DB, month string) (before, from170 int, err error) {
	err = db.QueryRow(`SELECT COALESCE(SUM(key_id IS NULL AND `+connectors.CallSQL+`),0),
			COALESCE(SUM(key_id IS NOT NULL AND `+connectors.CallSQL+`),0)
		FROM ai_calls WHERE day LIKE ?`, month+"%").Scan(&before, &from170)
	return
}

// ExportMixNote is the sentence /ai prints when a month holds calls from both
// kinds of export, and "" otherwise. A call exported before 1.7.0 was settled
// by a gateway older than 1.7.0, which neither counted a thinking model's
// reasoning as output nor settled every listed model at its list rate. A call
// exported BY 1.7.0 may have been settled by either: the export reads the
// trace, and an old trace re-exported keeps its old settlement. So the note
// says what is certain and no more.
func ExportMixNote(before, from170 int) string {
	if before == 0 || from170 == 0 {
		return ""
	}
	return fmt.Sprintf("This month mixes %d call%s from an export written before TokenFuse 1.7.0 "+
		"with %d from 1.7.0 or later. The older ones were settled by a gateway that did not yet count "+
		"a thinking model's reasoning as output tokens or price every listed model at its list rate, "+
		"so their tokens and cost are not comparable one for one with calls settled under 1.7.0. "+
		"A call exported by 1.7.0 from an older trace keeps its older settlement.",
		before, map[bool]string{true: "", false: "s"}[before == 1], from170)
}

// AIByAgent is the per-agent table section 6 asks for. BlockedCalls is a
// COUNT, not an amount: the FOCUS row for a blocked call carries BilledCost
// zero, because the guard refused before anything was spent, and the amount
// it RESERVED before refusing is not in the export. Printing a dollar figure
// for that would be inventing one; the count is what is actually known.
func AIByAgent(db *sql.DB, month string) ([]AgentAIRow, error) {
	rows, err := db.Query(`SELECT agent, `+connectors.CallsSQL+`,
			COALESCE(SUM(tokens_in+tokens_out),0), `+spendMicrosSQL+`,
			SUM(CASE WHEN blocked=1 THEN 1 ELSE 0 END),
			SUM(`+connectors.IdentityWarnedSQL+` AND `+connectors.CallSQL+`),
			COALESCE(SUM(CASE WHEN `+connectors.IdentityWarnedSQL+` THEN billed_microusd ELSE 0 END),0),
			SUM(`+connectors.FallbackPricedSQL+` AND `+connectors.CallSQL+`),
			COALESCE(SUM(CASE WHEN `+connectors.FallbackPricedSQL+` THEN billed_microusd ELSE 0 END),0)
		FROM ai_calls WHERE day LIKE ?
		GROUP BY agent ORDER BY 4 DESC, agent ASC`, month+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AgentAIRow
	idx := map[string]int{}
	for rows.Next() {
		var r AgentAIRow
		var micros, warnedMicros, fallbackMicros int64
		if err := rows.Scan(&r.Agent, &r.Calls, &r.Tokens, &micros, &r.BlockedCalls,
			&r.WarnedCalls, &warnedMicros, &r.FallbackCalls, &fallbackMicros); err != nil {
			return nil, err
		}
		r.Cost = money.Micros(micros)
		r.WarnedCost = money.Micros(warnedMicros)
		r.FallbackCost = money.Micros(fallbackMicros)
		r.Credential = IsCredential(r.Agent)
		idx[r.Agent] = len(out)
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	br, err := db.Query(`SELECT agent, block_reason IS NOT NULL, COALESCE(block_reason,''), COUNT(*)
		FROM ai_calls WHERE day LIKE ? AND blocked=1
		GROUP BY agent, block_reason IS NOT NULL, COALESCE(block_reason,'')
		ORDER BY agent, 4 DESC, 2 DESC, 3 ASC`, month+"%")
	if err != nil {
		return nil, err
	}
	defer br.Close()
	for br.Next() {
		var agent string
		var rc ReasonCount
		if err := br.Scan(&agent, &rc.Known, &rc.Reason, &rc.Calls); err != nil {
			return nil, err
		}
		if i, ok := idx[agent]; ok {
			out[i].Blocked = append(out[i].Blocked, rc)
		}
	}
	return out, br.Err()
}

// WarnGroup is the calls one team, or one run, sent that the gateway
// forwarded under identity warn mode: how many, what they cost, and which of
// the identity check's findings each carried.
type WarnGroup struct {
	// Key is the team (the gateway's x_unit, "" when it resolved none) or
	// the run id ("" when the call named none).
	Key string
	// Agents is every agent id the group's warned calls claimed, sorted.
	Agents []string
	Calls  int
	Cost   money.Micros
	// Reasons is the identity check's findings, largest first.
	Reasons []ReasonCount
}

// ReasonText is the group's findings, "2 agent_id_not_allowed, 1
// unit_chosen_by_agent_id".
func (g WarnGroup) ReasonText() string {
	parts := make([]string, 0, len(g.Reasons))
	for _, r := range g.Reasons {
		parts = append(parts, fmt.Sprintf("%d %s", r.Calls, r.Reason))
	}
	return strings.Join(parts, ", ")
}

// IdentityWarn is the month's calls the gateway forwarded although its
// identity check failed. TOKENFUSE_IDENTITY_STRICT=warn lets such a call
// through and files it, and its spend, under the agent id it claimed, so
// without TokenFuse 1.8.0's x_identity_reason it reads exactly like an honest
// call. Calls and Cost are inside every spend figure on the AI page; this is
// how the page marks them (invariant 100).
type IdentityWarn struct {
	Calls int
	Cost  money.Micros
	// ByTeam and ByRun are the same calls cut two ways, largest cost first.
	ByTeam, ByRun []WarnGroup
	// TeamCalls is ByTeam as a lookup, for the flag on the team rows.
	TeamCalls map[string]int
	// Reported and Unreported count the month's calls by whether their export
	// carried x_identity_reason at all: one written before TokenFuse 1.8.0
	// did not, and a warned call in it cannot be told from an honest one.
	Reported, Unreported int
}

// IdentityWarnings reads the month's forwarded-under-warn calls, grouped by
// team and by run.
func IdentityWarnings(db *sql.DB, month string) (IdentityWarn, error) {
	w := IdentityWarn{TeamCalls: map[string]int{}}
	if err := db.QueryRow(`SELECT
			COALESCE(SUM(identity_reason IS NOT NULL AND `+connectors.CallSQL+`),0),
			COALESCE(SUM(identity_reason IS NULL AND `+connectors.CallSQL+`),0)
		FROM ai_calls WHERE day LIKE ?`, month+"%").Scan(&w.Reported, &w.Unreported); err != nil {
		return IdentityWarn{}, err
	}
	rows, err := db.Query(`SELECT COALESCE(team,''), COALESCE(run_id,''), agent, identity_reason,
			`+connectors.CallsSQL+`, COALESCE(SUM(billed_microusd),0)
		FROM ai_calls WHERE day LIKE ? AND `+connectors.IdentityWarnedSQL+`
		GROUP BY 1, 2, 3, 4`, month+"%")
	if err != nil {
		return IdentityWarn{}, err
	}
	defer rows.Close()
	byTeam, byRun := map[string]*warnAcc{}, map[string]*warnAcc{}
	for rows.Next() {
		var team, run, agent, reason string
		var n int
		var micros int64
		if err := rows.Scan(&team, &run, &agent, &reason, &n, &micros); err != nil {
			return IdentityWarn{}, err
		}
		w.Calls += n
		w.Cost += money.Micros(micros)
		for _, g := range []struct {
			m   map[string]*warnAcc
			key string
		}{{byTeam, team}, {byRun, run}} {
			a := g.m[g.key]
			if a == nil {
				a = &warnAcc{agents: map[string]bool{}, reasons: map[string]int{}}
				g.m[g.key] = a
			}
			a.calls += n
			a.cost += money.Micros(micros)
			a.agents[agent] = true
			a.reasons[reason] += n
		}
	}
	if err := rows.Err(); err != nil {
		return IdentityWarn{}, err
	}
	w.ByTeam, w.ByRun = warnGroups(byTeam), warnGroups(byRun)
	for _, g := range w.ByTeam {
		w.TeamCalls[g.Key] = g.Calls
	}
	return w, nil
}

type warnAcc struct {
	calls   int
	cost    money.Micros
	agents  map[string]bool
	reasons map[string]int
}

// warnGroups orders the groups by cost, then calls, then key, and each
// group's findings by count, then name, so the page renders the same every
// time (invariant 7).
func warnGroups(m map[string]*warnAcc) []WarnGroup {
	out := make([]WarnGroup, 0, len(m))
	for k, a := range m {
		g := WarnGroup{Key: k, Calls: a.calls, Cost: a.cost}
		for ag := range a.agents {
			g.Agents = append(g.Agents, ag)
		}
		sort.Strings(g.Agents)
		for r, n := range a.reasons {
			g.Reasons = append(g.Reasons, ReasonCount{Reason: r, Known: true, Calls: n})
		}
		sort.Slice(g.Reasons, func(i, j int) bool {
			if g.Reasons[i].Calls != g.Reasons[j].Calls {
				return g.Reasons[i].Calls > g.Reasons[j].Calls
			}
			return g.Reasons[i].Reason < g.Reasons[j].Reason
		})
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Cost != out[j].Cost {
			return out[i].Cost > out[j].Cost
		}
		if out[i].Calls != out[j].Calls {
			return out[i].Calls > out[j].Calls
		}
		return out[i].Key < out[j].Key
	})
	return out
}

// OnlyIdentityRefusals is true when every blocked call on the row was refused
// for identity: then nothing was reserved, and the page says that instead of
// saying the reserved amount is not carried.
func (r AgentAIRow) OnlyIdentityRefusals() bool {
	if len(r.Blocked) == 0 {
		return false
	}
	for _, b := range r.Blocked {
		if !b.Known || b.Reason != IdentityMismatch {
			return false
		}
	}
	return true
}

// BlockedText is the row's blocked calls by reason, "2 budget_exceeded, 1
// identity_mismatch", in the order AIByAgent read them.
func (r AgentAIRow) BlockedText() string {
	parts := make([]string, 0, len(r.Blocked))
	for _, b := range r.Blocked {
		parts = append(parts, fmt.Sprintf("%d %s", b.Calls, b.Label()))
	}
	return strings.Join(parts, ", ")
}

// MixedMoneyNote is invariant 20 extended to charges: a figure that mixes
// generated and real money says so. Empty when it does not, which — with
// the tokenfuse-focus reader's own refusal 1 holding — is every store this
// step builds going forward; the one way to still see both is a store built
// BEFORE this step, with generated AI rows a connector was never pointed at
// replacing.
func MixedMoneyNote(db *sql.DB, source, month string) (string, error) {
	var genN, realN int
	var genCents, realCents int64
	err := db.QueryRow(`SELECT
			COALESCE(SUM(CASE WHEN provenance IS NULL THEN 1 ELSE 0 END),0),
			COALESCE(SUM(CASE WHEN provenance IS NULL THEN billed_cents ELSE 0 END),0),
			COALESCE(SUM(CASE WHEN provenance IS NOT NULL THEN 1 ELSE 0 END),0),
			COALESCE(SUM(CASE WHEN provenance IS NOT NULL THEN billed_cents ELSE 0 END),0)
		FROM charges WHERE source=? AND day LIKE ?`, source, month+"%").
		Scan(&genN, &genCents, &realN, &realCents)
	if err != nil {
		return "", err
	}
	// Row COUNTS decide this, not the cents: a real row can legitimately sum
	// to zero cents (a call under half a cent rounds down) and still be a
	// real row that must not be hidden by a comparison that only looks at
	// the amount.
	if genN == 0 || realN == 0 {
		return "", nil
	}
	return fmt.Sprintf("This total mixes %s of real spend a connector wrote with %s still "+
		"carried from the generated estate: this store was built before this reader existed "+
		"and its generated AI rows were never replaced.",
		money.Cents(realCents), money.Cents(genCents)), nil
}

// AttributionCoverage is the share of real AI spend (provenance IS NOT NULL)
// this month with an agent attributed to it, and whether there was any real
// AI spend to measure at all. hasData is false on every store before a
// connector like tokenfuse-focus has run, which is when the KPI stays
// blocked rather than reporting a hollow 0% or a meaningless 100%.
func AttributionCoverage(db *sql.DB, month string) (pct float64, hasData bool, err error) {
	var total, attributed int64
	err = db.QueryRow(`
		SELECT COALESCE(SUM(c.billed_cents),0), COALESCE(SUM(CASE WHEN EXISTS(
				SELECT 1 FROM attribution a
				WHERE a.source = c.source AND a.team = COALESCE(c.team,'')
				  AND a.service = c.service AND c.day BETWEEN a.day_start AND a.day_end
			) THEN c.billed_cents ELSE 0 END),0)
		FROM charges c
		WHERE c.source='ai' AND c.provenance IS NOT NULL AND c.day LIKE ?`,
		month+"%").Scan(&total, &attributed)
	if err != nil {
		return 0, false, err
	}
	if total == 0 {
		return 0, false, nil
	}
	return float64(attributed) / float64(total) * 100, true, nil
}

// ------------------------------------------------------------ C7: the AI desk

// aiCallsTableExists is CostPerTaggedCall's own guard: a store built before
// this step, or one estate.Seed alone has touched, has no ai_calls table at
// all, and KPIs() must report that as a refusal for this one measure rather
// than an error for the whole library. In production the table always
// exists by the time any request reaches here (cmd/costcrew/main.go calls
// connectors.EnsureFocusSchema once, unconditionally, at every start,
// before anything is served); this guard is for every OTHER caller of
// CostPerTaggedCall that builds its own store without repeating that
// sequence -- KPIs()'s own existing tests among them.
func aiCallsTableExists(db *sql.DB) (bool, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='ai_calls'`).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ModelAIRow is AgentAIRow's own shape, grouped by model instead of agent:
// aiSpendSection (C7-SPEC.md section 2) needs both cuts of the same
// ai_calls rows, and this codebase's convention is one query per cut
// (AIByAgent, AIByModel) rather than one row shape trying to serve both.
type ModelAIRow struct {
	Model        string
	Calls        int
	Tokens       int64
	Cost         money.Micros
	BlockedCalls int
	// FallbackCalls and FallbackCost: as AgentAIRow's, kept out of Cost.
	FallbackCalls int
	FallbackCost  money.Micros
}

// AIByModel is AIByAgent's own query, grouped by model rather than agent,
// ordered by cost the same way (see AIByAgent's own comment for why
// BlockedCalls is a count, never an amount).
func AIByModel(db *sql.DB, month string) ([]ModelAIRow, error) {
	rows, err := db.Query(`SELECT model, `+connectors.CallsSQL+`,
			COALESCE(SUM(tokens_in+tokens_out),0), `+spendMicrosSQL+`,
			SUM(CASE WHEN blocked=1 THEN 1 ELSE 0 END),
			SUM(`+connectors.FallbackPricedSQL+` AND `+connectors.CallSQL+`),
			COALESCE(SUM(CASE WHEN `+connectors.FallbackPricedSQL+` THEN billed_microusd ELSE 0 END),0)
		FROM ai_calls WHERE day LIKE ?
		GROUP BY model ORDER BY 4 DESC, model ASC`, month+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ModelAIRow
	for rows.Next() {
		var r ModelAIRow
		var micros, fallbackMicros int64
		if err := rows.Scan(&r.Model, &r.Calls, &r.Tokens, &micros, &r.BlockedCalls,
			&r.FallbackCalls, &fallbackMicros); err != nil {
			return nil, err
		}
		r.Cost = money.Micros(micros)
		r.FallbackCost = money.Micros(fallbackMicros)
		out = append(out, r)
	}
	return out, rows.Err()
}

// OutcomeCountsByAgent is how many of an agent's non-blocked calls this
// month carry an outcome (x_outcome, non-empty): the denominator
// CostPerTaggedCall divides an agent's own cost by. An
// agent absent from the returned map tagged zero, the same as an agent
// present with 0 -- callers key it by AgentAIRow.Agent and treat a missing
// key as zero, never as an error.
func OutcomeCountsByAgent(db *sql.DB, month string) (map[string]int, error) {
	rows, err := db.Query(`SELECT agent, COUNT(*) FROM ai_calls
		WHERE day LIKE ? AND blocked=0 AND outcome IS NOT NULL AND outcome<>'' AND `+connectors.CallSQL+`
		GROUP BY agent`, month+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var agent string
		var n int
		if err := rows.Scan(&agent, &n); err != nil {
			return nil, err
		}
		out[agent] = n
	}
	return out, rows.Err()
}

// BasisCounts is the month's ai_calls split by x_cost_basis
// (settled|estimated|blocked): aiSpendSection's own "estimated share",
// because an estimated figure is not the same evidentiary strength as a
// settled one, and the packet says which basis it is reporting on.
func BasisCounts(db *sql.DB, month string) (settled, estimated, blocked int, err error) {
	err = db.QueryRow(`SELECT
			COALESCE(SUM(basis='settled' AND `+connectors.CallSQL+`),0),
			COALESCE(SUM(basis='estimated' AND `+connectors.CallSQL+`),0),
			COALESCE(SUM(basis='blocked' AND `+connectors.CallSQL+`),0)
		FROM ai_calls WHERE day LIKE ?`, month+"%").Scan(&settled, &estimated, &blocked)
	return
}

// CostPerTaggedCall is the cost per outcome as it was counted up to v0.12, by
// tagged calls and not by runs. It is shown beside the figure that replaced it
// (Outcomes) until v0.14.0 and then goes.
//
// C7-SPEC.md section 2: every agent that spent this month (at least one non-blocked
// call) contributes its WHOLE cost to the numerator, and every outcome any
// of them tagged contributes one to the denominator -- an agent whose calls
// cost money and tagged nothing still counts in the cost, which is the
// point: a cost per outcome that only ever counted tagged calls would get
// CHEAPER as an agent tagged less, not more honest. hasVal is false, and
// agentsWithNone equals agentsTotal, when nothing was tagged at all; the
// KPI's own refusal names that count, and its Note carries the same count
// as a caveat even while it reports, when the coverage is only partial.
//
// A charge with no call of its own is in its agent's cost, and the tag it
// repeats from its call is not a second outcome (invariant 119).
//
// An agent whose only calls this month were blocked spent nothing and is
// counted in neither agentsTotal nor agentsWithNone: it never had a cost
// needing a denominator, so it is not an agent that "set none" -- it is an
// agent that was not asked. Sum stays in Micros throughout, never rounded
// to Cents until String() renders it for a reader: invariant 25 applied
// here the same way deriveCharges already applies it to the daily ledger.
//
// A store nobody has ever pointed the tokenfuse-focus reader at (or an
// older one from before this step) has no ai_calls table at all -- checked
// first, and treated as "nothing to report" rather than a database error,
// the same principle the anomalies and tasks queries elsewhere in this file
// already hold with COALESCE for an empty table, extended here to a table
// that may not exist yet at all. KPIs() must never fail outright because
// one measure's own table is missing; this file's own header says why.
func CostPerTaggedCall(db *sql.DB, month string) (perOutcome money.Micros, hasVal bool, agentsWithNone, agentsTotal int, err error) {
	has, err := aiCallsTableExists(db)
	if err != nil {
		return 0, false, 0, 0, err
	}
	if !has {
		return 0, false, 0, 0, nil
	}
	byAgent, err := AIByAgent(db, month)
	if err != nil {
		return 0, false, 0, 0, err
	}
	counts, err := OutcomeCountsByAgent(db, month)
	if err != nil {
		return 0, false, 0, 0, err
	}
	var totalCost money.Micros
	var totalOutcomes int
	for _, r := range byAgent {
		if !r.Spent() {
			continue
		}
		agentsTotal++
		totalCost += r.Cost
		n := counts[r.Agent]
		totalOutcomes += n
		if n == 0 {
			agentsWithNone++
		}
	}
	if totalOutcomes == 0 {
		return 0, false, agentsWithNone, agentsTotal, nil
	}
	return money.Micros(int64(totalCost) / int64(totalOutcomes)), true, agentsWithNone, agentsTotal, nil
}

// spendMicrosSQL is a group's spend: what it was billed, less every call the
// gateway priced at a basis other than its book (invariant 103). The daily
// ledger leaves those calls out the same way (deriveCharges), so a per-agent
// or per-model figure and the ledger agree.
const spendMicrosSQL = `COALESCE(SUM(CASE WHEN ` + connectors.FallbackPricedSQL +
	` THEN 0 ELSE billed_microusd END),0)`

// BasisGroup is the calls one price basis covers for one model.
type BasisGroup struct {
	Basis, Model string
	Calls        int
	Cost         money.Micros
}

// PriceBasis is the month's admitted calls by the price the gateway settled
// them at (invariant 103). Book is spend. Fallback is every call priced at a
// basis other than the book, the gateway's estimate, kept out of spend and
// listed by basis and model. Unreported is calls whose export carried no
// x_price_basis at all, and Unstated calls whose export carried the column
// and left it empty: both are spend, as they always were, and the page says
// their basis was not reported.
type PriceBasis struct {
	BookCalls, FallbackCalls, UnreportedCalls, UnstatedCalls int
	BookCost, FallbackCost, UnreportedCost, UnstatedCost     money.Micros
	Fallback                                                 []BasisGroup
	// Charges is the rows that are a charge with no call of their own, a
	// guardrail's, and ChargesCost what they cost: spend, in none of the
	// counts of calls above (invariant 119).
	Charges     int
	ChargesCost money.Micros
}

// Calls is every admitted call the month holds.
func (p PriceBasis) Calls() int {
	return p.BookCalls + p.FallbackCalls + p.UnreportedCalls + p.UnstatedCalls
}

// PriceBases reads the month's admitted calls by price basis.
func PriceBases(db *sql.DB, month string) (PriceBasis, error) {
	var p PriceBasis
	if has, err := aiCallsTableExists(db); err != nil || !has {
		return p, err
	}
	var charges int64
	if err := db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(billed_microusd),0) FROM ai_calls
		WHERE day LIKE ? AND blocked=0 AND NOT `+connectors.CallSQL+` AND NOT `+connectors.FallbackPricedSQL, month+"%").Scan(&p.Charges, &charges); err != nil {
		return p, err
	}
	p.ChargesCost = money.Micros(charges)
	rows, err := db.Query(`SELECT price_basis IS NOT NULL, COALESCE(price_basis,''), model,
			`+connectors.CallsSQL+`, COALESCE(SUM(billed_microusd),0)
		FROM ai_calls WHERE day LIKE ? AND blocked=0 AND (`+connectors.CallSQL+` OR `+connectors.FallbackPricedSQL+`)
		GROUP BY 1, 2, 3 ORDER BY 5 DESC, 2, 3`, month+"%")
	if err != nil {
		return p, err
	}
	defer rows.Close()
	for rows.Next() {
		var reported bool
		var basis, model string
		var n int
		var micros int64
		if err := rows.Scan(&reported, &basis, &model, &n, &micros); err != nil {
			return p, err
		}
		cost := money.Micros(micros)
		switch {
		case !reported:
			p.UnreportedCalls += n
			p.UnreportedCost += cost
		case basis == "":
			p.UnstatedCalls += n
			p.UnstatedCost += cost
		case basis == connectors.PriceBook || basis == connectors.PriceKnown:
			p.BookCalls += n
			p.BookCost += cost
		default:
			p.FallbackCalls += n
			p.FallbackCost += cost
			p.Fallback = append(p.Fallback, BasisGroup{Basis: basis, Model: model, Calls: n, Cost: cost})
		}
	}
	return p, rows.Err()
}

// PIIKind is one kind of personal data and how many times the gateway's
// scanner found it and let it through.
type PIIKind struct {
	Kind  string
	Found int
}

// PIIAgent is one agent's calls that carried personal data the scanner let
// through, and what it found in them.
type PIIAgent struct {
	Agent string
	Calls int
	Kinds []PIIKind
}

// KindsText is "1 pii_card, 2 pii_email", the order the kinds are held in.
func KindsText(kinds []PIIKind) string {
	parts := make([]string, 0, len(kinds))
	for _, k := range kinds {
		parts = append(parts, fmt.Sprintf("%d %s", k.Found, k.Kind))
	}
	return strings.Join(parts, ", ")
}

// PIILetThrough is the month's admitted calls in which the gateway's scanner
// found personal data and let the call through (TOKENFUSE_DLP_PII=shadow),
// read from x_pii_findings: kinds and counts, never the values (invariant
// 103). Reported and Unreported count the month's admitted calls by whether
// their export carried the column at all.
type PIILetThrough struct {
	Calls                int
	Kinds                []PIIKind
	ByAgent              []PIIAgent
	Reported, Unreported int
}

// addPII adds one x_pii_findings value ("pii_card=1,pii_email=2", checked at
// import) into counts.
func addPII(counts map[string]int, v string) {
	for _, pair := range strings.Split(v, ",") {
		k, n, ok := strings.Cut(pair, "=")
		if !ok {
			continue
		}
		if c, err := strconv.Atoi(n); err == nil {
			counts[k] += c
		}
	}
}

// piiKinds orders counts largest first, ties on the kind (invariant 7).
func piiKinds(counts map[string]int) []PIIKind {
	out := make([]PIIKind, 0, len(counts))
	for k, n := range counts {
		out = append(out, PIIKind{Kind: k, Found: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Found != out[j].Found {
			return out[i].Found > out[j].Found
		}
		return out[i].Kind < out[j].Kind
	})
	return out
}

// PIIFindings reads the month's personal data let through, by kind and by
// agent.
func PIIFindings(db *sql.DB, month string) (PIILetThrough, error) {
	var p PIILetThrough
	if has, err := aiCallsTableExists(db); err != nil || !has {
		return p, err
	}
	if err := db.QueryRow(`SELECT
			COALESCE(SUM(pii_findings IS NOT NULL AND `+connectors.CallSQL+`),0),
			COALESCE(SUM(pii_findings IS NULL AND `+connectors.CallSQL+`),0)
		FROM ai_calls WHERE day LIKE ? AND blocked=0`, month+"%").Scan(&p.Reported, &p.Unreported); err != nil {
		return p, err
	}
	rows, err := db.Query(`SELECT agent, pii_findings FROM ai_calls
		WHERE day LIKE ? AND `+connectors.PIILetThroughSQL+` AND `+connectors.CallSQL, month+"%")
	if err != nil {
		return p, err
	}
	defer rows.Close()
	total := map[string]int{}
	byAgent := map[string]map[string]int{}
	calls := map[string]int{}
	for rows.Next() {
		var agent, v string
		if err := rows.Scan(&agent, &v); err != nil {
			return p, err
		}
		p.Calls++
		calls[agent]++
		if byAgent[agent] == nil {
			byAgent[agent] = map[string]int{}
		}
		addPII(total, v)
		addPII(byAgent[agent], v)
	}
	if err := rows.Err(); err != nil {
		return p, err
	}
	p.Kinds = piiKinds(total)
	for a, m := range byAgent {
		p.ByAgent = append(p.ByAgent, PIIAgent{Agent: a, Calls: calls[a], Kinds: piiKinds(m)})
	}
	sort.Slice(p.ByAgent, func(i, j int) bool {
		if p.ByAgent[i].Calls != p.ByAgent[j].Calls {
			return p.ByAgent[i].Calls > p.ByAgent[j].Calls
		}
		return p.ByAgent[i].Agent < p.ByAgent[j].Agent
	})
	return p, nil
}
