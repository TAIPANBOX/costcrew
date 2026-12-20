package world

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/money"
)

// Call is one row of the gateway's per-call export, as an estate seeds it:
// the same columns the TokenFuse FOCUS reader keeps in ai_calls.
type Call struct {
	TS, Day, Team, Agent, RunID, Provider, Model string
	TokensIn, TokensOut                          int64
	Micros                                       int64
	Blocked                                      bool
	BlockReason                                  string
	ToolCalls                                    int
}

// Incident runs the gateway export carries by id, so the AI pages show the
// same runs the governance records name.
const (
	InjectionRunID = "run-lend-7f31c0"
	LoopRunID      = "run-sre-a2262"
)

// GatewayCalls is the open month's gateway export for an estate that has
// one (meridian), and nil for the default estate.
//
// Every agent's calls add up to its month-to-date spend to the cent, and
// every team's calls on one provider add up, day by day, to the AI desk's
// generated line for that team and provider, so the daily ledger the reader
// derives from these rows is the ledger the detector already scored.
//
// The run grain: the reference agent (the scenario's hero) is exported run
// by run, every one of its runs, the complex files after 2 December
// switching to the larger model inside the run. Every other agent is
// exported as three sampled runs a day at its own average run cost plus
// one row per day for the rest of its calls, which carries no run id; the
// runs page lists those as calls that named no run. A full run-by-run
// export of two and a half million runs would be the same totals in a
// table nobody can page through.
func GatewayCalls() []Call {
	p := Current()
	if p == nil {
		return nil
	}
	month := p.AsOf[:7]
	first, _ := time.Parse("2006-01-02", month+"-01")
	last, _ := time.Parse("2006-01-02", p.AsOf)
	var days []string
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		days = append(days, d.Format("2006-01-02"))
	}
	type grp struct{ team, service string }
	A := map[grp]map[string]float64{}
	for _, r := range Generate() {
		if r.Source != "ai" || r.Team == "" || r.Day[:7] != month {
			continue
		}
		g := grp{r.Team, r.Service}
		if A[g] == nil {
			A[g] = map[string]float64{}
		}
		A[g][r.Day] += float64(r.Billed)
	}
	causer := map[grp]Event{}
	for _, e := range Planted {
		if e.Source == "ai" && e.CausedBy != "" && e.Day[:7] == month {
			causer[grp{e.Team, e.Service}] = e
		}
	}

	// cents[agent][day]
	cents := map[string]map[string]money.Cents{}
	groups := make([]grp, 0, len(A))
	for g := range A {
		groups = append(groups, g)
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].team != groups[j].team {
			return groups[i].team < groups[j].team
		}
		return groups[i].service < groups[j].service
	})
	for _, g := range groups {
		var members []BizAgent
		for _, a := range p.Agents {
			if a.Team == g.team && a.Service() == g.service {
				members = append(members, a)
			}
		}
		e, hasCause := causer[g]
		pre := map[string]float64{}
		var sumPre, sumA float64
		for _, d := range days {
			v := A[g][d]
			if hasCause {
				t, _ := time.Parse("2006-01-02", d)
				v /= e.factorOn(d, t)
			}
			pre[d] = v
			sumPre += v
			sumA += A[g][d]
		}
		amt := map[string]map[string]float64{}
		var causeID string
		var causeMTD, othersMTD float64
		for _, a := range members {
			amt[a.ID] = map[string]float64{}
			if hasCause && a.ID == e.CausedBy {
				causeID, causeMTD = a.ID, float64(a.MTD)
			} else {
				othersMTD += float64(a.MTD)
			}
		}
		// The agent that caused a planted move carries as much of the
		// excess as its own month to date allows: all of it when the
		// excess is under half its month, else half its month, the rest of
		// the excess falling on its team-mates in proportion. Everybody's
		// month still adds up to the scenario's.
		if causeID != "" {
			var excess float64
			for _, d := range days {
				excess += A[g][d] - pre[d]
			}
			x := 1.0
			if excess > 0 && 0.5*causeMTD < excess {
				x = 0.5 * causeMTD / excess
			}
			for _, d := range days {
				c := (causeMTD-x*excess)*pre[d]/sumPre + x*(A[g][d]-pre[d])
				amt[causeID][d] = c
				for _, a := range members {
					if a.ID != causeID && othersMTD > 0 {
						amt[a.ID][d] = (A[g][d] - c) * float64(a.MTD) / othersMTD
					}
				}
			}
		} else {
			for _, a := range members {
				for _, d := range days {
					amt[a.ID][d] = float64(a.MTD) * A[g][d] / sumA
				}
			}
		}
		for _, a := range members {
			cents[a.ID] = map[string]money.Cents{}
			var cum float64
			var placed money.Cents
			for i, d := range days {
				cum += amt[a.ID][d]
				c := money.Cents(math.Round(cum)) - placed
				if i == len(days)-1 {
					c = a.MTD - placed // the agent's month to date, exactly
				}
				cents[a.ID][d] = c
				placed += c
			}
		}
	}

	var out []Call
	for _, a := range p.Agents {
		for di, d := range days {
			c := cents[a.ID][d]
			if c <= 0 {
				continue
			}
			if a.ID == p.HeroID {
				out = append(out, heroDay(a, d, di, len(days), c)...)
				continue
			}
			out = append(out, sampledDay(a, d, c)...)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].TS != out[j].TS {
			return out[i].TS < out[j].TS
		}
		return out[i].Agent < out[j].Agent
	})
	return out
}

// hpick is a stable value in [0,1) for a key.
func hpick(key string) float64 { return hashPct(key, 0, 1) }

func clock(day, key string) string {
	s := int(hpick(key+"|t") * 86_000)
	return fmt.Sprintf("%sT%02d:%02d:%02dZ", day, s/3600, (s/60)%60, s%60)
}

func tokensFor(micros int64, model string) (in, out int64) {
	t := int64(math.Round(float64(micros) / 10_000 * unitRate("tokens", model)))
	out = t * 15 / 100
	return t - out, out
}

func callRow(a BizAgent, model, day, ts, run string, micros int64, tools int) Call {
	in, out := tokensFor(micros, model)
	return Call{TS: ts, Day: day, Team: a.Team, Agent: a.ID, RunID: run,
		Provider: ProviderOfModel(model), Model: model,
		TokensIn: in, TokensOut: out, Micros: micros, ToolCalls: tools}
}

// ProviderOfModel is the provider name the gateway export carries.
func ProviderOfModel(model string) string {
	if ServiceOfModel(model) == "OpenAI API" {
		return "OpenAI"
	}
	return "Anthropic"
}

// split divides total micros by weights, the remainder on the last part.
func split(total int64, w []float64) []int64 {
	var sum float64
	for _, x := range w {
		sum += x
	}
	out := make([]int64, len(w))
	var placed int64
	for i, x := range w {
		if i == len(w)-1 {
			out[i] = total - placed
			break
		}
		out[i] = int64(float64(total) * x / sum)
		placed += out[i]
	}
	return out
}

// sampledDay: three runs at the agent's own average run cost, each two or
// three calls, then the rest of the day's spend in one row with no run id.
// The loop incident's run (INC-2262) is one of its agent's sampled runs,
// ending on the call the gateway refused.
func sampledDay(a BizAgent, day string, c money.Cents) []Call {
	total := int64(c) * 10_000
	var out []Call
	var used int64
	for k := 0; k < 3; k++ {
		key := a.ID + "|" + day + "|" + fmt.Sprint(k)
		run := fmt.Sprintf("run-%s-%s", shortHash(a.ID), shortHash(key))
		cost := int64(a.AvgRunCost * (0.6 + hpick(key)) * 1_000_000)
		if used+cost > total*6/10 {
			break
		}
		n := 2 + int(hpick(key+"|n")*2)
		w := make([]float64, n)
		for i := range w {
			w[i] = 0.5 + hpick(fmt.Sprintf("%s|w%d", key, i))
		}
		ts := clock(day, key)
		for i, m := range split(cost, w) {
			out = append(out, callRow(a, a.Model, day, ts, run, m, i%2))
		}
		used += cost
	}
	if a.Name == "rca-copilot" && day == "2026-12-02" {
		// INC-2262: the same trace query, 46 times, stopped at 4.10 USD.
		const loop = 4_100_000
		if used+loop < total {
			w := make([]float64, 45)
			for i := range w {
				w[i] = 1
			}
			ts := "2026-12-02T11:27:05Z"
			for _, m := range split(loop, w) {
				out = append(out, callRow(a, a.Model, day, ts, LoopRunID, m, 1))
			}
			out = append(out, Call{TS: ts, Day: day, Team: a.Team, Agent: a.ID, RunID: LoopRunID,
				Provider: ProviderOfModel(a.Model), Model: a.Model, Blocked: true, BlockReason: "killed"})
			used += loop
		}
	}
	out = append(out, callRow(a, a.Model, day, day+"T23:59:59Z", "", total-used, 0))
	return out
}

// heroDay: every run of the day, its spend split by run weight. From the
// day its planted step starts, about one run in four is a complex file the
// routing rule sends on to the larger model, and those runs cost about
// three times an ordinary one.
func heroDay(a BizAgent, day string, di, ndays int, c money.Cents) []Call {
	total := int64(c) * 10_000
	runs := a.Runs*(di+1)/ndays - a.Runs*di/ndays
	if runs < 1 {
		runs = 1
	}
	stepped := day >= meridianScenario().Anomaly.Day
	type run struct {
		id      string
		complex bool
		w       float64
	}
	rs := make([]run, runs)
	ws := make([]float64, runs)
	for i := range rs {
		key := fmt.Sprintf("%s|%s|%d", a.ID, day, i)
		rs[i] = run{id: "run-lend-" + shortHash(key)}
		rs[i].w = 0.55 + hpick(key)
		if stepped && hpick(key+"|cx") < 0.24 {
			rs[i].complex = true
			rs[i].w *= 3
		}
		ws[i] = rs[i].w
	}
	inj := day == "2026-12-09"
	if inj {
		// INC-2291's run: 0.41 USD, and a decision write the gateway held.
		rs[0] = run{id: InjectionRunID}
		ws[0] = 0
	}
	costs := split(total-boolMicros(inj, 410_000), ws)
	var out []Call
	for i, r := range rs {
		key := fmt.Sprintf("%s|%s|%d", a.ID, day, i)
		ts := clock(day, key)
		if r.id == InjectionRunID {
			ts = "2026-12-09T14:22:07Z"
			for _, m := range split(410_000, []float64{1, 1, 1}) {
				out = append(out, callRow(a, a.Model, day, ts, r.id, m, 1))
			}
			out = append(out, Call{TS: ts, Day: day, Team: a.Team, Agent: a.ID, RunID: r.id,
				Provider: ProviderOfModel(a.Model), Model: a.Model, Blocked: true,
				BlockReason: "tainted_input"})
			continue
		}
		n := 2 + int(hpick(key+"|n")*3)
		if r.complex {
			parts := split(costs[i], []float64{0.3, 0.7})
			for j, m := range split(parts[0], make1(n)) {
				out = append(out, callRow(a, a.Model, day, ts, r.id, m, j%2))
			}
			for j, m := range split(parts[1], make1(2)) {
				out = append(out, callRow(a, "claude-opus-5-5", day, ts, r.id, m, j%2))
			}
			continue
		}
		for j, m := range split(costs[i], make1(n)) {
			out = append(out, callRow(a, a.Model, day, ts, r.id, m, j%2))
		}
	}
	return out
}

func make1(n int) []float64 {
	w := make([]float64, n)
	for i := range w {
		w[i] = 1
	}
	return w
}

func boolMicros(b bool, v int64) int64 {
	if b {
		return v
	}
	return 0
}

func shortHash(s string) string {
	return fmt.Sprintf("%08x", hashOf(s, 1<<31))
}
