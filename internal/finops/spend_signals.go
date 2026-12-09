package finops

// The gateway's own signals for an AI-desk anomaly (invariant 116): what the
// calls behind the day's spend did differently from the 28 days before, so a
// person, an analyst or typryx's triage.anomaly_class can tell the causes
// apart rather than guess them from one daily total:
//
//   runaway agent      an agent making far more calls than its own days,
//                      at the price it always paid;
//   change of price    flat volume at another unit price per token;
//   misconfiguration   a model nobody called before, or far more tokens per
//                      call, or calls the gateway refused;
//   a key used from    a credential the gateway knows, used by an agent or
//   a new source       through a door it was never used from, often with the
//                      gateway's own identity findings beside it.
//
// It reads ai_calls only, scoped exactly as the anomaly's series was derived
// (deriveCharges: the team, and the provider whose service is "<provider>
// API"). It decides nothing: it is evidence, and a signal is a threshold
// crossed, named with the threshold.

import (
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/anomaly"
	"github.com/TAIPANBOX/costcrew/internal/connectors"
)

const (
	// SignalBaselineDays is the window the day is compared with.
	SignalBaselineDays = 28
	// RunawayFactor: an agent is far above its own baseline when its calls on
	// the day are at least this many times its average day.
	RunawayFactor = 3
	// PriceMoveBP: a model's unit price moved when it differs from its
	// baseline by at least this many basis points (10%).
	PriceMoveBP = 1000
)

// AgentSignal is one agent's day against its own baseline.
type AgentSignal struct {
	Agent                            string
	Calls, BaselineCalls             int64
	SpendMicros, BaselineSpendMicros int64
}

// PriceMove is one model whose unit price moved.
type PriceMove struct {
	Model string
	// Micros per million tokens (in and out together), on the day and over
	// the baseline; ChangeBP is the move in basis points of the baseline.
	MicrosPerM, BaselineMicrosPerM, ChangeBP int64
}

// KeySource is a known credential used from an agent and door it was never
// used from in the baseline.
type KeySource struct {
	Key, Agent, Door string
	Calls            int64
}

// SpendSignals is the evidence for one AI-desk anomaly.
type SpendSignals struct {
	Day                                  string
	Calls, BaselineCalls                 int64
	BaselineDays                         int
	TokensPerCall, BaselineTokensPerCall int64
	BlockedCalls, IdentityFindings       int64
	AgentsAboveBaseline                  []AgentSignal
	NewAgents                            []string
	PriceMoves                           []PriceMove
	NewModels                            []string
	KeysFromNewSource                    []KeySource
	NewKeys                              []string
}

type sigRow struct {
	day, agent, model, key, door, identity string
	in, out, micros                        int64
	blocked, fallback                      bool
}

// SignalsFor reads the signals for an anomaly. ok is false when the anomaly is
// not on the AI desk or the gateway recorded nothing for its series that day.
func SignalsFor(db *sql.DB, an anomaly.Anomaly) (SpendSignals, bool, error) {
	s := SpendSignals{Day: an.Day, BaselineDays: SignalBaselineDays}
	if an.Source != "ai" {
		return s, false, nil
	}
	day, err := time.Parse("2006-01-02", an.Day)
	if err != nil {
		return s, false, nil
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='ai_calls'`).Scan(&n); err != nil || n == 0 {
		return s, false, err
	}
	from := day.AddDate(0, 0, -SignalBaselineDays).Format("2006-01-02")
	q, err := db.Query(`SELECT day, agent, model, COALESCE(key_id,''), COALESCE(door,'`+connectors.DoorMain+`'),
			COALESCE(identity_reason,''), tokens_in, tokens_out, billed_microusd, blocked,
			CASE WHEN `+connectors.FallbackPricedSQL+` THEN 1 ELSE 0 END
		FROM ai_calls WHERE day BETWEEN ? AND ? AND COALESCE(team,'')=?
		AND trim(COALESCE(provider,''))||' API'=?`, from, an.Day, an.Team, an.Service)
	if err != nil {
		return s, false, fmt.Errorf("reading the gateway's calls for the anomaly: %w", err)
	}
	var rows []sigRow
	for q.Next() {
		var r sigRow
		var blocked, fallback int
		if err := q.Scan(&r.day, &r.agent, &r.model, &r.key, &r.door, &r.identity, &r.in, &r.out,
			&r.micros, &blocked, &fallback); err != nil {
			q.Close()
			return s, false, err
		}
		r.blocked, r.fallback = blocked != 0, fallback != 0
		rows = append(rows, r)
	}
	q.Close()
	if err := q.Err(); err != nil {
		return s, false, err
	}

	type tally struct{ calls, micros, tokens int64 }
	agentsDay, agentsBase := map[string]*tally{}, map[string]*tally{}
	priceDay, priceBase := map[string]*tally{}, map[string]*tally{}
	modelsBase := map[string]bool{}
	type src struct{ key, agent, door string }
	keySrcBase, keysBase := map[src]bool{}, map[string]bool{}
	keySrcDay := map[src]int64{}
	var tokDay, tokBase int64
	add := func(m map[string]*tally, k string, r sigRow) {
		t, ok := m[k]
		if !ok {
			t = &tally{}
			m[k] = t
		}
		t.calls++
		t.micros += r.micros
		t.tokens += r.in + r.out
	}
	seenDay := false
	for _, r := range rows {
		onDay := r.day == an.Day
		if onDay {
			seenDay = true
			if r.identity != "" {
				s.IdentityFindings++
			}
		}
		if r.blocked {
			if onDay {
				s.BlockedCalls++
			}
			continue
		}
		if onDay {
			s.Calls++
			tokDay += r.in + r.out
			add(agentsDay, r.agent, r)
			if !r.fallback {
				add(priceDay, r.model, r)
			}
			if r.key != "" {
				keySrcDay[src{r.key, r.agent, r.door}]++
			}
			continue
		}
		s.BaselineCalls++
		tokBase += r.in + r.out
		add(agentsBase, r.agent, r)
		modelsBase[r.model] = true
		if !r.fallback {
			add(priceBase, r.model, r)
		}
		if r.key != "" {
			keySrcBase[src{r.key, r.agent, r.door}] = true
			keysBase[r.key] = true
		}
	}
	if !seenDay {
		return s, false, nil
	}
	if s.Calls > 0 {
		s.TokensPerCall = tokDay / s.Calls
	}
	if s.BaselineCalls > 0 {
		s.BaselineTokensPerCall = tokBase / s.BaselineCalls
	}

	for agent, d := range agentsDay {
		b, known := agentsBase[agent]
		if !known {
			s.NewAgents = append(s.NewAgents, agent)
			continue
		}
		if d.calls*SignalBaselineDays >= RunawayFactor*b.calls {
			s.AgentsAboveBaseline = append(s.AgentsAboveBaseline, AgentSignal{Agent: agent,
				Calls: d.calls, BaselineCalls: b.calls, SpendMicros: d.micros, BaselineSpendMicros: b.micros})
		}
	}
	sort.Slice(s.AgentsAboveBaseline, func(i, j int) bool {
		a, b := s.AgentsAboveBaseline[i], s.AgentsAboveBaseline[j]
		if a.SpendMicros != b.SpendMicros {
			return a.SpendMicros > b.SpendMicros
		}
		return a.Agent < b.Agent
	})
	sort.Strings(s.NewAgents)

	for model, d := range priceDay {
		b, ok := priceBase[model]
		if !ok || d.tokens == 0 || b.tokens == 0 {
			continue
		}
		now := d.micros * 1_000_000 / d.tokens
		base := b.micros * 1_000_000 / b.tokens
		if base == 0 {
			continue
		}
		change := (now - base) * 10_000 / base
		if change >= PriceMoveBP || change <= -PriceMoveBP {
			s.PriceMoves = append(s.PriceMoves, PriceMove{Model: model, MicrosPerM: now,
				BaselineMicrosPerM: base, ChangeBP: change})
		}
	}
	sort.Slice(s.PriceMoves, func(i, j int) bool { return s.PriceMoves[i].Model < s.PriceMoves[j].Model })
	for model := range agentsModels(rows, an.Day) {
		if !modelsBase[model] {
			s.NewModels = append(s.NewModels, model)
		}
	}
	sort.Strings(s.NewModels)

	newKeys := map[string]bool{}
	for k, calls := range keySrcDay {
		if !keysBase[k.key] {
			newKeys[k.key] = true
			continue
		}
		if !keySrcBase[k] {
			s.KeysFromNewSource = append(s.KeysFromNewSource, KeySource{Key: k.key, Agent: k.agent, Door: k.door, Calls: calls})
		}
	}
	for k := range newKeys {
		s.NewKeys = append(s.NewKeys, k)
	}
	sort.Strings(s.NewKeys)
	sort.Slice(s.KeysFromNewSource, func(i, j int) bool {
		a, b := s.KeysFromNewSource[i], s.KeysFromNewSource[j]
		if a.Key != b.Key {
			return a.Key < b.Key
		}
		if a.Agent != b.Agent {
			return a.Agent < b.Agent
		}
		return a.Door < b.Door
	})
	return s, true, nil
}

func agentsModels(rows []sigRow, day string) map[string]bool {
	out := map[string]bool{}
	for _, r := range rows {
		if r.day == day && !r.blocked {
			out[r.model] = true
		}
	}
	return out
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// keysFromNewSource counts the distinct keys among the new sources.
func (s SpendSignals) keysFromNewSource() int {
	keys := map[string]bool{}
	for _, k := range s.KeysFromNewSource {
		keys[k.Key] = true
	}
	return len(keys)
}

// Summary is the signals in counts alone: no agent, key, model, team or door
// is named, so it can go wherever names may not (typryx's anomaly field, a
// packet under -prompt-data aggregates).
func (s SpendSignals) Summary() string {
	avg := 0.0
	if s.BaselineDays > 0 {
		avg = float64(s.BaselineCalls) / float64(s.BaselineDays)
	}
	parts := []string{
		fmt.Sprintf("%d calls against %.1f a day over the %d days before", s.Calls, avg, s.BaselineDays),
		fmt.Sprintf("%d %s far above its own baseline (%dx its average day or more)", len(s.AgentsAboveBaseline),
			plural(len(s.AgentsAboveBaseline), "agent", "agents"), RunawayFactor),
		fmt.Sprintf("%d %s new on the day", len(s.NewAgents), plural(len(s.NewAgents), "agent", "agents")),
	}
	var moves []string
	for _, p := range s.PriceMoves {
		moves = append(moves, fmt.Sprintf("%+.1f%%", float64(p.ChangeBP)/100))
	}
	priceText := fmt.Sprintf("unit price per token moved on %d %s", len(s.PriceMoves), plural(len(s.PriceMoves), "model", "models"))
	if len(moves) > 0 {
		priceText += " (" + strings.Join(moves, ", ") + ")"
	}
	parts = append(parts, priceText,
		fmt.Sprintf("%d %s new on the day", len(s.NewModels), plural(len(s.NewModels), "model", "models")),
		fmt.Sprintf("tokens per call %d against %d", s.TokensPerCall, s.BaselineTokensPerCall),
		fmt.Sprintf("%d %s blocked by the gateway", s.BlockedCalls, plural(int(s.BlockedCalls), "call", "calls")),
		fmt.Sprintf("%d %s used from a new source", s.keysFromNewSource(), plural(s.keysFromNewSource(), "key", "keys")),
		fmt.Sprintf("%d %s new on the day", len(s.NewKeys), plural(len(s.NewKeys), "key", "keys")),
		fmt.Sprintf("%d %s with an identity finding", s.IdentityFindings, plural(int(s.IdentityFindings), "call", "calls")),
	)
	return "AI desk signals from the gateway's calls: " + strings.Join(parts, "; ") + "."
}
