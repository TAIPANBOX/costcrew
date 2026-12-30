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

// cloudSpendCategories are the FOCUS charge categories that are what a resource
// used. A fee (Purchase) and a tax are money on the bill that no run used, so
// they stay where they are.
const cloudSpendCategories = `('Usage','Credit','Adjustment')`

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
// all. The day is UTC, as every day of the bill is.
func (s span) onDay(day time.Time) (share, bool) {
	next := day.Add(24 * time.Hour)
	if !s.first.Before(next) || s.last.Before(day) {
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
// unallocated.
func AllocateCloud(db *sql.DB) (CloudSplit, error) {
	out := CloudSplit{ByRun: map[string][]CloudLine{}}
	bill := map[cloudKey]money.Micros{}
	var keys []cloudKey
	rows, err := db.Query(`SELECT agent, day, component, billed_microusd FROM cloud_focus_rows
		WHERE agent IS NOT NULL AND component IS NOT NULL AND category IN ` + cloudSpendCategories + `
		ORDER BY 1,2,3`)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var k cloudKey
		var micros int64
		if err := rows.Scan(&k.agent, &k.day, &k.component, &micros); err != nil {
			return out, err
		}
		sum, seen := bill[k]
		if !seen {
			keys = append(keys, k)
		}
		sum, ok := sum.Plus(money.Micros(micros))
		if !ok || sum == math.MinInt64 {
			return out, ErrTooLarge
		}
		bill[k] = sum
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	if len(keys) == 0 {
		return out, nil
	}
	runs, err := agentRuns(db)
	if err != nil {
		return out, err
	}
	for _, k := range keys {
		amount := bill[k]
		if amount == 0 {
			continue
		}
		day, err := time.Parse("2006-01-02", k.day)
		if err != nil {
			return out, err
		}
		var on []share
		for _, s := range runs[k.agent] {
			if sh, ok := s.onDay(day); ok {
				on = append(on, sh)
			}
		}
		if len(on) == 0 {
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
			out.ByRun[on[i].run] = append(out.ByRun[on[i].run], CloudLine{k.agent, k.day, k.component, money.Micros(v)})
		}
	}
	return out, nil
}

// agentRuns reads each agent's runs, by the first and last call of each, for
// the agents the cloud bill names. A charge with no call of its own is not a
// call, and a call with no run id is in no run.
func agentRuns(db *sql.DB) (map[string][]span, error) {
	rows, err := db.Query(`SELECT agent, run_id, ts FROM ai_calls
		WHERE run_id IS NOT NULL AND run_id <> '' AND ` + connectors.CallSQL + `
		AND agent IN (SELECT agent FROM cloud_focus_rows WHERE agent IS NOT NULL AND component IS NOT NULL)
		ORDER BY agent, run_id`)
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

// count adds a count and remembers whether it did not fit.
func (a *adder) count(to *int64, v int64) {
	if (v > 0 && *to > math.MaxInt64-v) || (v < 0 && *to < math.MinInt64-v) {
		a.over = true
		return
	}
	*to += v
}

// addTo adds into an estimate's figure, which begins unknown.
func (a *adder) addTo(to **int64, v int64) {
	if *to == nil {
		*to = new(int64)
	}
	a.count(*to, v)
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
	rows, err := db.Query(`SELECT ts, agent, model, tokens_in, tokens_out, billed_microusd, blocked,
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
	found := false
	for rows.Next() {
		var ts, agent, model string
		var tokensIn, tokensOut, billed int64
		var blocked, isCall, fallback bool
		var read, write, write1h, inM, readM, writeM, write1hM, outM, trTokens, trNew, trCount sql.NullInt64
		if err := rows.Scan(&ts, &agent, &model, &tokensIn, &tokensOut, &billed, &blocked,
			&read, &write, &write1h, &inM, &readM, &writeM, &write1hM, &outM,
			&trTokens, &trNew, &trCount, &isCall, &fallback); err != nil {
			return out, false, err
		}
		found = true
		agents[agent] = true
		if out.First == "" {
			out.First = ts
		}
		out.Last = ts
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
		add := func(key string, micros, tokens int64) {
			l := lines[key]
			if fallback {
				sum.to(&l.Fallback, money.Micros(micros))
			} else {
				sum.to(&l.Cost, money.Micros(micros))
			}
			sum.count(&l.Tokens, tokens)
		}
		if !isCall {
			out.GuardrailCharges++
			add("guardrail", billed, 0)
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
		if !counted {
			add("unmetered", billed, 0)
		} else {
			inputKey := "input"
			if !read.Valid && tokensIn > 0 {
				inputKey = "input_cache_unknown"
			}
			// The money by kind is used only when its parts are the call's
			// whole amount: a row that says otherwise is not split.
			split := inM.Valid && outM.Valid && inM.Int64+readM.Int64+writeM.Int64+outM.Int64 == billed
			money := func(v int64) int64 {
				if split {
					return v
				}
				return 0
			}
			add(inputKey, money(inM.Int64), tokensIn)
			add("cache_read", money(readM.Int64), read.Int64)
			add("cache_write_5m", money(writeM.Int64-write1hM.Int64), write.Int64-write1h.Int64)
			add("cache_write_1h", money(write1hM.Int64), write1h.Int64)
			add("output", money(outM.Int64), tokensOut)
			if split {
				out.HasKindMoney = true
			} else {
				add("unsplit", billed, 0)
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
		sum.addTo(&t.New, trNew.Int64)
		sum.addTo(&t.Resent, max(trTokens.Int64-trNew.Int64, 0))
		sum.addTo(&t.Results, trCount.Int64)
		totalIn := tokensIn + read.Int64 + write.Int64
		if !inM.Valid || totalIn <= 0 {
			continue
		}
		inputCost := inM.Int64 + readM.Int64 + writeM.Int64
		if inputCost < 0 {
			continue
		}
		t.PricedCalls++
		part := uint64(min(max(trTokens.Int64, 0), totalIn))
		hi, lo := bits.Mul64(uint64(inputCost), part)
		q, _ := bits.Div64(hi, lo, uint64(totalIn)) // hi < totalIn: part <= totalIn
		sum.addTo(&t.Cost, int64(q))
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

	cloud, err := AllocateCloud(db)
	if err != nil {
		return out, false, err
	}
	out.Allocated = cloud.ByRun[run]
	sort.SliceStable(out.Allocated, func(i, j int) bool {
		a, b := out.Allocated[i], out.Allocated[j]
		if a.Day != b.Day {
			return a.Day < b.Day
		}
		return strings.Compare(a.Component, b.Component) < 0
	})
	for _, l := range out.Allocated {
		sum.to(&out.AllocatedTotal, l.Amount)
	}
	out.WithAllocated = out.Measured
	sum.to(&out.WithAllocated, out.AllocatedTotal)
	for _, l := range cloud.Unallocated {
		if agents[l.Agent] {
			out.Unrun = append(out.Unrun, l)
		}
	}
	if sum.over {
		return out, false, ErrTooLarge
	}
	err = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM cloud_focus_rows WHERE component IS NOT NULL)`).Scan(&out.Mapped)
	return out, true, err
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Covered is how many tokens a column of a component has, and for how many of
// them the money by kind of token is known. The rest is not split, which is not
// zero.
type Covered struct{ Tokens, Known int64 }

// LongLine is the mapped money of one service in one charge period longer than
// a day. The day a run used it is not in the bill.
type LongLine struct {
	Component, Service, Start, End, Agent string
	Amount                                money.Micros
}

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

// Name is the component as a page prints it.
func (l LongLine) Name() string { return cloudComponentNames[l.Component] }
