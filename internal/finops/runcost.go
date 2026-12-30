package finops

// What one run cost, by component (invariant 123).
//
// Three kinds of figure, never added into one without a label: what the gateway
// measured (the model components of `tokenfuse run-cost`), what is an estimate
// (the gateway's fallback-priced calls, invariant 103, and the share of input
// that was tool results), and what is allocated from a cloud bill, which has a
// grain of one agent, day and component and no run.

import (
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"math/bits"
	"sort"
	"strings"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/money"
)

// ComponentLine is one model component of a run: what the gateway measured, and
// what it priced at its fallback rate beside it.
type ComponentLine struct {
	Key, Name      string
	Cost, Fallback money.Micros
	Tokens         int64
	// Measured and Estimated are what each amount covers: the component's tokens
	// in calls priced from the book, and in fallback-priced ones.
	Measured, Estimated Covered
}

// Covered is how many tokens a column of a component has, and for how many of
// them the money by kind of token is known. The rest is not split, which is not
// zero.
type Covered struct{ Tokens, Known int64 }

// HasTokens is false for the components the gateway counts no tokens for.
func (c ComponentLine) HasTokens() bool {
	return c.Key != "unmetered" && c.Key != "guardrail"
}

// componentNames lists the components in the order a page shows them: the
// eight of `tokenfuse run-cost`, then the money of rows that carry none by kind
// of token.
var componentNames = [][2]string{
	{"input", "Input"},
	{"cache_read", "Cache read"},
	{"cache_write_5m", "Cache write, 5 minutes"},
	{"cache_write_1h", "Cache write, 1 hour"},
	{"input_cache_unknown", "Input, cache state unknown"},
	{"output", "Output"},
	{"unmetered", "Calls with no token counts"},
	{"guardrail", "Guardrail charges"},
	{"unsplit", "Not split by kind of token"},
}

// cloudComponentNames are the components a cloud bill row can be mapped to.
var cloudComponentNames = map[string]string{
	"compute": "Compute", "memory": "Memory", "storage": "Storage", "tools": "Tools",
}

// CloudLine is money of one agent, day and component of a cloud bill, whether
// allocated to a run or not.
type CloudLine struct {
	Agent, Day, Component string
	Amount                money.Micros
}

// Name is the component as a page prints it.
func (l CloudLine) Name() string { return cloudComponentNames[l.Component] }

// CloudSplit is the cloud bill's agent rows divided among the runs.
type CloudSplit struct {
	ByRun       map[string][]CloudLine
	Unallocated []CloudLine // an agent-day with cloud money and no run
	Long        []LongLine  // a bill row longer than a day, never divided
	Money       CloudMoney
}

// LongLine is the mapped money of one service in one charge period longer than
// a day. The day a run used it is not in the bill.
type LongLine struct {
	Component, Service, Start, End, Agent string
	Amount                                money.Micros
}

// Name is the component as a page prints it.
func (l LongLine) Name() string { return cloudComponentNames[l.Component] }

// CloudMoney is where the mapped money of the bill went, so that a reader can
// check it: Mapped is every row with a component, added up before any row is
// looked at, and the other parts are the places it can be.
type CloudMoney struct {
	Any                                              bool
	Mapped                                           money.Micros
	Allocated, NoRun, NoAgent, Long, Twice, NotUsage money.Micros
	// Effective and Billed are Mapped by the column it was read from.
	Effective, Billed money.Micros
}

// ToolEstimate is what tool results were in the input, and how much of the run
// the estimate covers. nil means not known, which is not zero.
type ToolEstimate struct {
	Cost                                  *int64
	Tokens, New, Resent, Results          *int64
	SentCalls, MeasuredCalls, PricedCalls int
	// FallbackCalls is how many of PricedCalls were priced at the fallback rate.
	FallbackCalls int
}

// RunCost is one run: its model components, its tool-result estimate and its
// share of the cloud bill.
type RunCost struct {
	RunID                          string
	Agents, Models                 []string
	First, Last                    string
	Calls, SentCalls, BlockedCalls int
	GuardrailCharges               int
	FallbackCalls                  int
	// SettledAtEstimate is the calls and charges the gateway settled at its own
	// estimate of their cost. They are in Measured, as they are in `tokenfuse run-cost`.
	SettledAtEstimate int
	Components        []ComponentLine
	// HasKindMoney is true when a row carries money by kind of token, which only
	// the gateway's FOCUS 1.5 file does.
	HasKindMoney        bool
	Measured, Estimated money.Micros
	Tools               ToolEstimate

	Allocated                     []CloudLine
	AllocatedTotal, WithAllocated money.Micros
	// Unrun is the run's agents' cloud money on a day that had no run.
	Unrun []CloudLine
	// CloudRefused is true when the agents' cloud money does not fit 64 bits
	// together: the run keeps its measured figures and has no allocated one.
	CloudRefused bool
	// Mapped is true when some cloud row has a component, so component_map is
	// set and has matched.
	Mapped bool
}

// Component is the line of one key, empty for a key not listed.
func (c RunCost) Component(key string) ComponentLine {
	for _, l := range c.Components {
		if l.Key == key {
			return l
		}
	}
	return ComponentLine{}
}

// dividedCategories are the FOCUS charge categories that are what a resource
// used. A fee (Purchase) and a tax are money on the bill that no run used, so
// they stay where they are. The effective cost of what a fee bought is on the
// usage rows it covers.
const dividedCategories = `('Usage','Credit','Adjustment')`

// dividedMicrosSQL is the amount of a bill row that is divided: EffectiveCost
// where the row carried it, else BilledCost.
const dividedMicrosSQL = `COALESCE(split_microusd, billed_microusd)`

// cloudKey is the grain of the cloud bill's allocation.
type cloudKey struct{ agent, day, component string }

// span is one run's first and last call by one agent.
type span struct {
	run         string
	first, last time.Time
}

// share is one run's weight on one day: how long it ran in it, at least a
// second.
type share struct {
	run    string
	start  time.Time
	weight uint64
}

// onDay is how long a run ran inside a day, and whether it was in the day at
// all. The day is UTC, as every day of the bill is. A run that began before a
// day and made its last call exactly as it began ended with the day before.
func (s span) onDay(day time.Time) (share, bool) {
	next := day.Add(24 * time.Hour)
	if !s.first.Before(next) || s.last.Before(day) || (s.last.Equal(day) && s.first.Before(day)) {
		return share{}, false
	}
	from, to := s.first, s.last
	if from.Before(day) {
		from = day
	}
	if to.After(next) {
		to = next
	}
	ms := to.Sub(from).Milliseconds()
	if ms < 1000 {
		ms = 1000
	}
	return share{run: s.run, start: s.first, weight: uint64(ms)}, true
}

// divide splits an amount among runs in proportion to their weights, in whole
// micro-dollars, rounded toward zero, and gives what is left over to the
// longest run. A negative amount (a credit) is split the same way as a positive
// one. The shares come back in the order of the shares given, longest first.
func divide(amount int64, runs []share) []int64 {
	sign := int64(1)
	abs := uint64(amount)
	if amount < 0 {
		sign, abs = -1, uint64(-amount)
	}
	var total uint64
	for _, r := range runs {
		total += r.weight
	}
	out := make([]int64, len(runs))
	var given uint64
	for i, r := range runs {
		hi, lo := bits.Mul64(abs, r.weight)
		q, _ := bits.Div64(hi, lo, total) // hi < total: r.weight <= total
		given += q
		out[i] = sign * int64(q)
	}
	out[0] += sign * int64(abs-given)
	return out
}

// AllocateCloud divides every agent-day-component of the cloud bill among the
// runs of that agent on that day, longest first. An agent-day with none stays
// unallocated, and every other mapped amount is in one named place of Money.
func AllocateCloud(db *sql.DB) (CloudSplit, error) { return allocateCloud(db, nil) }

// allocateCloud is AllocateCloud for the agents given, or for the whole bill
// when none are: a run's page needs its own agents only, and an amount of
// another agent that does not fit is not its business.
func allocateCloud(db *sql.DB, agents []string) (CloudSplit, error) {
	out := CloudSplit{ByRun: map[string][]CloudLine{}}
	only, args := "", []any{}
	if agents != nil {
		list, err := json.Marshal(agents)
		if err != nil {
			return out, err
		}
		only, args = ` AND agent IN (SELECT value FROM json_each(?))`, []any{string(list)}
	}
	rows, err := db.Query(`SELECT COALESCE(agent,''), day, component, category IN `+dividedCategories+`,
			COALESCE(undivided,''), COALESCE(split_basis,'')='`+connectors.EffectiveCost+`', SUM(`+dividedMicrosSQL+`)
		FROM cloud_focus_rows WHERE component IS NOT NULL`+only+`
		GROUP BY 1,2,3,4,5,6 ORDER BY 1,2,3,4,5,6`, args...)
	if err != nil {
		return out, tooLarge(err)
	}
	defer rows.Close()
	bill := map[cloudKey]money.Micros{}
	var keys []cloudKey
	var sum adder
	m := &out.Money
	for rows.Next() {
		var k cloudKey
		var usage, effective bool
		var undivided string
		var amount money.Micros
		if err := rows.Scan(&k.agent, &k.day, &k.component, &usage, &undivided, &effective, &amount); err != nil {
			return out, err
		}
		m.Any = true
		sum.to(&m.Mapped, amount)
		if effective {
			sum.to(&m.Effective, amount)
		} else {
			sum.to(&m.Billed, amount)
		}
		switch {
		case !usage:
			sum.to(&m.NotUsage, amount)
		case undivided == connectors.UndividedLong:
			sum.to(&m.Long, amount)
		case k.agent == "":
			sum.to(&m.NoAgent, amount)
		case undivided == connectors.UndividedTwice:
			sum.to(&m.Twice, amount)
		default:
			whole, seen := bill[k]
			if !seen {
				keys = append(keys, k)
			}
			sum.to(&whole, amount)
			// The one amount that cannot be negated cannot be divided.
			sum.over = sum.over || whole == math.MinInt64
			bill[k] = whole
		}
	}
	if err := rows.Err(); err != nil {
		return out, tooLarge(err)
	}
	if sum.over {
		return CloudSplit{}, ErrTooLarge
	}
	if m.Long != 0 {
		if out.Long, err = longLines(db, only, args); err != nil {
			return CloudSplit{}, err
		}
	}
	if len(keys) == 0 {
		return out, nil
	}
	runs, err := agentRuns(db, only, args)
	if err != nil {
		return out, err
	}
	// The keys come by agent and day, so an agent's runs are put by its bill's
	// days once, and not looked through again for every amount.
	var agent string
	var byDay map[string][]share
	for i, k := range keys {
		if i == 0 || k.agent != agent {
			agent = k.agent
			if byDay, err = runsByDay(runs[agent], keys[i:]); err != nil {
				return out, err
			}
		}
		amount := bill[k]
		if amount == 0 {
			continue
		}
		on := byDay[k.day]
		if len(on) == 0 {
			sum.to(&m.NoRun, amount)
			out.Unallocated = append(out.Unallocated, CloudLine{k.agent, k.day, k.component, amount})
			continue
		}
		sort.Slice(on, func(i, j int) bool {
			if on[i].weight != on[j].weight {
				return on[i].weight > on[j].weight
			}
			if !on[i].start.Equal(on[j].start) {
				return on[i].start.Before(on[j].start)
			}
			return on[i].run < on[j].run
		})
		for i, v := range divide(int64(amount), on) {
			sum.to(&m.Allocated, money.Micros(v))
			out.ByRun[on[i].run] = append(out.ByRun[on[i].run], CloudLine{k.agent, k.day, k.component, money.Micros(v)})
		}
	}
	if sum.over {
		return CloudSplit{}, ErrTooLarge
	}
	return out, nil
}

// runsByDay is which runs were in each day the first agent of keys has money
// on, and for how long. The keys are in order of agent and day.
func runsByDay(runs []span, keys []cloudKey) (map[string][]share, error) {
	var days []time.Time
	for i, k := range keys {
		if k.agent != keys[0].agent {
			break
		}
		if i > 0 && k.day == keys[i-1].day {
			continue
		}
		day, err := time.Parse("2006-01-02", k.day)
		if err != nil {
			return nil, err
		}
		days = append(days, day)
	}
	out := make(map[string][]share, len(days))
	for _, s := range runs {
		from := sort.Search(len(days), func(i int) bool { return s.first.Before(days[i].AddDate(0, 0, 1)) })
		for _, day := range days[from:] {
			if s.last.Before(day) {
				break
			}
			if sh, ok := s.onDay(day); ok {
				key := day.Format("2006-01-02")
				out[key] = append(out[key], sh)
			}
		}
	}
	return out, nil
}

// tooLarge is the store's own refusal of a sum past 64 bits, under this
// package's name for it.
func tooLarge(err error) error {
	if err != nil && strings.Contains(err.Error(), "integer overflow") {
		return ErrTooLarge
	}
	return err
}

// longLines are the mapped rows longer than a day, one line for each service
// and period, the latest first.
func longLines(db *sql.DB, only string, args []any) ([]LongLine, error) {
	rows, err := db.Query(`SELECT component, service, COALESCE(period_start,day), COALESCE(period_end,''), COALESCE(agent,''),
			SUM(`+dividedMicrosSQL+`)
		FROM cloud_focus_rows WHERE component IS NOT NULL AND undivided='`+connectors.UndividedLong+`'
			AND category IN `+dividedCategories+only+`
		GROUP BY 1,2,3,4,5 ORDER BY 3 DESC, 4, 1, 2, 5`, args...)
	if err != nil {
		return nil, tooLarge(err)
	}
	defer rows.Close()
	var out []LongLine
	for rows.Next() {
		var l LongLine
		if err := rows.Scan(&l.Component, &l.Service, &l.Start, &l.End, &l.Agent, &l.Amount); err != nil {
			return nil, err
		}
		if l.Amount != 0 {
			out = append(out, l)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, tooLarge(err)
	}
	return out, nil
}

// agentRuns reads each agent's runs, by the first and last call of each, for
// the agents the cloud bill names. A charge with no call of its own is not a
// call, a call the gateway refused ran nowhere, and a call with no run id is in
// no run.
func agentRuns(db *sql.DB, only string, args []any) (map[string][]span, error) {
	rows, err := db.Query(`SELECT agent, run_id, ts FROM ai_calls
		WHERE run_id IS NOT NULL AND run_id <> '' AND blocked=0 AND `+connectors.CallSQL+`
		AND agent IN (SELECT agent FROM cloud_focus_rows WHERE agent IS NOT NULL AND component IS NOT NULL)`+only+`
		ORDER BY agent, run_id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]span{}
	for rows.Next() {
		var agent, run, ts string
		if err := rows.Scan(&agent, &run, &ts); err != nil {
			return nil, err
		}
		at, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			return nil, err
		}
		at = at.UTC()
		list := out[agent]
		if n := len(list); n > 0 && list[n-1].run == run {
			if at.Before(list[n-1].first) {
				list[n-1].first = at
			}
			if at.After(list[n-1].last) {
				list[n-1].last = at
			}
			continue
		}
		out[agent] = append(list, span{run: run, first: at, last: at})
	}
	return out, rows.Err()
}

// RunBreakdown is what one run cost. found is false for a run no row names.
func RunBreakdown(db *sql.DB, run string) (RunCost, bool, error) {
	out := RunCost{RunID: run}
	if run == "" {
		return out, false, nil
	}
	lines := map[string]*ComponentLine{}
	for _, n := range componentNames {
		lines[n[0]] = &ComponentLine{Key: n[0], Name: n[1]}
	}
	rows, err := db.Query(`SELECT ts, agent, model, tokens_in, tokens_out, billed_microusd, blocked, basis='estimated',
			cache_read_tokens, cache_write_tokens, cache_write_1h_tokens,
			in_microusd, cache_read_microusd, cache_write_microusd, cache_write_1h_microusd, out_microusd,
			tool_result_tokens_est, tool_result_new_tokens_est, tool_result_count,
			`+connectors.CallSQL+`, `+connectors.FallbackPricedSQL+`
		FROM ai_calls WHERE run_id = ? ORDER BY ts, rowid`, run)
	if err != nil {
		return out, false, err
	}
	defer rows.Close()
	var sum adder
	agents, models := map[string]bool{}, map[string]bool{}
	var first, last time.Time
	found := false
	for rows.Next() {
		var ts, agent, model string
		var tokensIn, tokensOut, billed int64
		var blocked, estimatedBasis, isCall, fallback bool
		var read, write, write1h, inM, readM, writeM, write1hM, outM, trTokens, trNew, trCount sql.NullInt64
		if err := rows.Scan(&ts, &agent, &model, &tokensIn, &tokensOut, &billed, &blocked, &estimatedBasis,
			&read, &write, &write1h, &inM, &readM, &writeM, &write1hM, &outM,
			&trTokens, &trNew, &trCount, &isCall, &fallback); err != nil {
			return out, false, err
		}
		found = true
		agents[agent] = true
		at, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			return out, false, err
		}
		// From the first to the last call, by their instants. A run of charges
		// alone has theirs.
		if isCall && out.Calls == 0 {
			first, last = time.Time{}, time.Time{}
		}
		if isCall || out.Calls == 0 {
			if first.IsZero() || at.Before(first) {
				first, out.First = at, ts
			}
			if last.IsZero() || at.After(last) {
				last, out.Last = at, ts
			}
		}
		if isCall {
			out.Calls++
		}
		if blocked {
			// A refused call was never charged and used no token.
			out.BlockedCalls++
			continue
		}
		if fallback {
			sum.to(&out.Estimated, money.Micros(billed))
		} else {
			sum.to(&out.Measured, money.Micros(billed))
		}
		if estimatedBasis && !fallback {
			out.SettledAtEstimate++
		}
		// known is whether micros is what these tokens cost.
		add := func(key string, micros, tokens int64, known bool) {
			l := lines[key]
			cost, covers := &l.Cost, &l.Measured
			if fallback {
				cost, covers = &l.Fallback, &l.Estimated
			}
			sum.to(cost, money.Micros(micros))
			sum.count(&l.Tokens, tokens)
			sum.count(&covers.Tokens, tokens)
			if known {
				sum.count(&covers.Known, tokens)
			}
		}
		if !isCall {
			out.GuardrailCharges++
			add("guardrail", billed, 0, true)
			continue
		}
		counted := tokensIn != 0 || tokensOut != 0 || read.Int64 != 0 || write.Int64 != 0
		sent := counted || billed != 0
		if sent {
			out.SentCalls++
			models[model] = true
			if fallback {
				out.FallbackCalls++
			}
		}
		// A one-hour write is part of the write, so it is never more than it.
		hour := min(max(write1h.Int64, 0), max(write.Int64, 0))
		parts, split := splitMoney(billed, inM, readM, writeM, write1hM, outM)
		if !counted {
			add("unmetered", billed, 0, true)
		} else {
			inputKey := "input"
			if !read.Valid && tokensIn > 0 {
				inputKey = "input_cache_unknown"
			}
			add(inputKey, parts.in, tokensIn, split)
			add("cache_read", parts.read, read.Int64, split)
			add("cache_write_5m", parts.write5m, write.Int64-hour, split)
			add("cache_write_1h", parts.write1h, hour, split)
			add("output", parts.out, tokensOut, split)
			if split {
				out.HasKindMoney = true
			} else {
				add("unsplit", billed, 0, true)
			}
		}
		if !sent {
			continue
		}
		t := &out.Tools
		t.SentCalls++
		if !trTokens.Valid {
			continue
		}
		t.MeasuredCalls++
		sum.addTo(&t.Tokens, trTokens.Int64)
		if trNew.Valid {
			sum.addTo(&t.New, trNew.Int64)
			sum.addTo(&t.Resent, max(trTokens.Int64, 0)-min(max(trNew.Int64, 0), max(trTokens.Int64, 0)))
		}
		if trCount.Valid {
			sum.addTo(&t.Results, trCount.Int64)
		}
		totalIn := int64(0)
		for _, n := range []int64{tokensIn, read.Int64, write.Int64} {
			sum.count(&totalIn, n)
		}
		if !split || totalIn <= 0 {
			continue
		}
		t.PricedCalls++
		if fallback {
			t.FallbackCalls++
		}
		part := min(max(trTokens.Int64, 0), totalIn)
		sum.addTo(&t.Cost, partOf(parts.input(), part, totalIn))
	}
	if err := rows.Err(); err != nil {
		return out, false, err
	}
	if !found {
		return out, false, nil
	}
	for _, n := range componentNames {
		out.Components = append(out.Components, *lines[n[0]])
	}
	out.Agents, out.Models = sortedKeys(agents), sortedKeys(models)

	if sum.over {
		return out, false, ErrTooLarge
	}
	out.WithAllocated = out.Measured
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM cloud_focus_rows WHERE component IS NOT NULL)`).Scan(&out.Mapped); err != nil {
		return out, false, err
	}
	cloud, err := allocateCloud(db, out.Agents)
	if err != nil && !errors.Is(err, ErrTooLarge) {
		return out, false, err
	}
	out.CloudRefused = err != nil
	for _, l := range cloud.ByRun[run] {
		sum.to(&out.AllocatedTotal, l.Amount)
	}
	sum.to(&out.WithAllocated, out.AllocatedTotal)
	if out.CloudRefused || sum.over {
		out.CloudRefused, out.AllocatedTotal, out.WithAllocated = true, 0, out.Measured
		return out, true, nil
	}
	out.Allocated, out.Unrun = cloud.ByRun[run], cloud.Unallocated
	sort.SliceStable(out.Allocated, func(i, j int) bool {
		a, b := out.Allocated[i], out.Allocated[j]
		if a.Day != b.Day {
			return a.Day < b.Day
		}
		return strings.Compare(a.Component, b.Component) < 0
	})
	return out, true, nil
}

// kindMoney is one call's money by kind of token.
type kindMoney struct{ in, read, write5m, write1h, out int64 }

// input is what every kind of input cost.
func (k kindMoney) input() int64 { return k.in + k.read + k.write5m + k.write1h }

// splitMoney is a row's money by kind of token. It is used only when it holds
// together: its parts are the call's whole amount, added without wrapping, and
// the one-hour write is a part of the write. A row that says otherwise is not
// split.
func splitMoney(billed int64, in, read, write, write1h, out sql.NullInt64) (kindMoney, bool) {
	var whole int64
	var sum adder
	for _, v := range []int64{in.Int64, read.Int64, write.Int64, out.Int64} {
		sum.over = sum.over || v < 0
		sum.count(&whole, v)
	}
	if !in.Valid || !out.Valid || sum.over || whole != billed || write1h.Int64 < 0 || write1h.Int64 > write.Int64 {
		return kindMoney{}, false
	}
	return kindMoney{in.Int64, read.Int64, write.Int64 - write1h.Int64, write1h.Int64, out.Int64}, true
}

// partOf is amount times part over whole, rounded down, with the product in 128
// bits. None is negative, and part is at most whole.
func partOf(amount, part, whole int64) int64 {
	hi, lo := bits.Mul64(uint64(amount), uint64(part))
	q, _ := bits.Div64(hi, lo, uint64(whole)) // hi < whole: part <= whole
	return int64(q)
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
