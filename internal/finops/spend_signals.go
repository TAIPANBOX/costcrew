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
	"math"
	"math/bits"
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
	// the day are at least this many times its average day, the average taken
	// over the days since it first called in the window (an agent hired three
	// days ago is judged on three days, not twenty-eight).
	RunawayFactor = 3
	// RunawayMinCalls: below this many calls on the day no agent is a
	// runaway, however rare it was (one call today after one a month ago is
	// not a loop).
	RunawayMinCalls = 10
	// PriceMoveBP: a model's unit price moved when it differs from its
	// baseline by at least this many basis points (10%).
	PriceMoveBP = 1000
	// OutputShareBP: the unit price compared is blended over input and output
	// tokens, which are priced differently, so it is compared only while the
	// output share of the tokens held within this many basis points (one
	// percentage point). Longer answers at unchanged rates move the blend and
	// are not a change of price.
	OutputShareBP = 100
	// SignalListMax bounds each named list in the packet; the rest is counted.
	SignalListMax = 10
)

// AgentSignal is one agent's day against its own baseline (zero for an agent
// new on the day). ActiveDays is how many days of the baseline it existed for.
type AgentSignal struct {
	Agent                            string
	Calls, BaselineCalls             int64
	SpendMicros, BaselineSpendMicros int64
	ActiveDays                       int
}

// PriceMove is one model whose blended unit price moved.
type PriceMove struct {
	Model string
	// Micros per million tokens (in and out together), on the day and over
	// the baseline; ChangeBP is the move in basis points of the baseline.
	// FromZero is a model the baseline was charged nothing for and the day
	// was: a move no basis point can state.
	MicrosPerM, BaselineMicrosPerM, ChangeBP int64
	FromZero                                 bool
}

// KeySource is a known credential used from an agent and door it was never
// used from in the baseline. Blocked counts the calls the gateway refused.
type KeySource struct {
	Key, Agent, Door string
	Calls, Blocked   int64
}

// SpendSignals is the evidence for one AI-desk anomaly. Calls, tokens and the
// agents are the calls in the anomaly's series: admitted and priced from the
// book, as deriveCharges counted them. Blocked and fallback-priced calls are
// counted apart; the keys read every call, refused ones included, because a
// refusal for identity is itself the evidence of a stolen key.
type SpendSignals struct {
	Day                                  string
	Calls, BaselineCalls                 int64
	BaselineDays                         int
	TokensPerCall, BaselineTokensPerCall int64
	BlockedCalls, IdentityFindings       int64
	FallbackCalls                        int64
	AgentsAboveBaseline                  []AgentSignal
	NewAgents                            []AgentSignal
	PriceMoves                           []PriceMove
	NewModels                            []string
	KeysFromNewSource                    []KeySource
	NewKeys                              []string
}

// sigGroup is one aggregated row: the day or the baseline, per agent, model,
// key and door, apart by whether the call was blocked or fallback-priced.
type sigGroup struct {
	onDay, keyKnown, blocked, fallback bool
	agent, model, key, door, firstDay  string
	calls, identity, in, out, micros   int64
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
	// Aggregated in SQL: a day of a million calls is a few hundred groups.
	q, err := db.Query(`SELECT day = ?, agent, model, key_id IS NOT NULL, COALESCE(key_id,''),
			COALESCE(door,'`+connectors.DoorMain+`'), blocked,
			CASE WHEN `+connectors.FallbackPricedSQL+` THEN 1 ELSE 0 END,
			`+connectors.CallsSQL+`, SUM(COALESCE(identity_reason,'') <> '' AND `+connectors.CallSQL+`), SUM(tokens_in), SUM(tokens_out),
			SUM(billed_microusd), MIN(day)
		FROM ai_calls WHERE day BETWEEN ? AND ? AND COALESCE(team,'')=?
		AND trim(COALESCE(provider,''))||' API'=?
		GROUP BY 1, 2, 3, 4, 5, 6, 7, 8`, an.Day, from, an.Day, an.Team, an.Service)
	if err != nil {
		return s, false, fmt.Errorf("reading the gateway's calls for the anomaly: %w", tooLarge(err))
	}
	var groups []sigGroup
	var size adder
	var whole int64 // the size of every figure read, so no sum of them below can wrap
	for q.Next() {
		var g sigGroup
		var onDay, keyKnown, blocked, fallback int
		if err := q.Scan(&onDay, &g.agent, &g.model, &keyKnown, &g.key, &g.door, &blocked, &fallback,
			&g.calls, &g.identity, &g.in, &g.out, &g.micros, &g.firstDay); err != nil {
			q.Close()
			return s, false, err
		}
		g.onDay, g.keyKnown, g.blocked, g.fallback = onDay != 0, keyKnown != 0, blocked != 0, fallback != 0
		for _, v := range []int64{g.calls, g.identity, g.in, g.out, g.micros} {
			size.size(&whole, v)
		}
		groups = append(groups, g)
	}
	q.Close()
	if err := q.Err(); err != nil {
		return s, false, tooLarge(err)
	}
	if size.over {
		return s, false, ErrTooLarge
	}

	type tally struct{ calls, micros, in, out int64 }
	add := func(m map[string]*tally, k string, g sigGroup) {
		t, ok := m[k]
		if !ok {
			t = &tally{}
			m[k] = t
		}
		t.calls += g.calls
		t.micros += g.micros
		t.in += g.in
		t.out += g.out
	}
	agentsDay, agentsBase := map[string]*tally{}, map[string]*tally{}
	priceDay, priceBase := map[string]*tally{}, map[string]*tally{}
	agentFirst := map[string]string{}
	modelsDay, modelsBase := map[string]bool{}, map[string]bool{}
	type src struct{ key, agent, door string }
	keyAgents, keyDoors := map[string]map[string]bool{}, map[string]map[string]bool{}
	keySrcBase := map[src]bool{}
	agentsKeyless := map[string]bool{}
	type use struct{ calls, blocked int64 }
	keySrcDay := map[src]*use{}
	keyDayAgents := map[string][]string{}
	var tokDay, tokBase int64
	seenDay := false
	for _, g := range groups {
		if g.onDay {
			seenDay = true
			s.IdentityFindings += g.identity
		}
		// The keys read every call: a refused call on a known key from a new
		// source is the stolen key's own evidence. The baseline learns a
		// source only from calls the gateway let through.
		if g.keyKnown && g.key != "" {
			if g.onDay {
				k := src{g.key, g.agent, g.door}
				u := keySrcDay[k]
				if u == nil {
					u = &use{}
					keySrcDay[k] = u
					keyDayAgents[g.key] = append(keyDayAgents[g.key], g.agent)
				}
				u.calls += g.calls
				if g.blocked {
					u.blocked += g.calls
				}
			} else if !g.blocked {
				keySrcBase[src{g.key, g.agent, g.door}] = true
				if keyAgents[g.key] == nil {
					keyAgents[g.key], keyDoors[g.key] = map[string]bool{}, map[string]bool{}
				}
				keyAgents[g.key][g.agent] = true
				keyDoors[g.key][g.door] = true
			}
		}
		if !g.keyKnown && !g.onDay {
			agentsKeyless[g.agent] = true
		}
		switch {
		case g.blocked:
			if g.onDay {
				s.BlockedCalls += g.calls
			}
			continue
		case g.onDay:
			modelsDay[g.model] = true
		default:
			modelsBase[g.model] = true
		}
		if g.fallback {
			if g.onDay {
				s.FallbackCalls += g.calls
			}
			continue
		}
		if g.onDay {
			s.Calls += g.calls
			tokDay += g.in + g.out
			add(agentsDay, g.agent, g)
			add(priceDay, g.model, g)
			continue
		}
		s.BaselineCalls += g.calls
		tokBase += g.in + g.out
		add(agentsBase, g.agent, g)
		add(priceBase, g.model, g)
		if f, ok := agentFirst[g.agent]; !ok || g.firstDay < f {
			agentFirst[g.agent] = g.firstDay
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
			s.NewAgents = append(s.NewAgents, AgentSignal{Agent: agent, Calls: d.calls, SpendMicros: d.micros})
			continue
		}
		active := SignalBaselineDays
		if f, err := time.Parse("2006-01-02", agentFirst[agent]); err == nil {
			if n := int(day.Sub(f).Hours() / 24); n >= 1 && n < active {
				active = n
			}
		}
		if d.calls >= RunawayMinCalls && d.calls*int64(active) >= RunawayFactor*b.calls {
			s.AgentsAboveBaseline = append(s.AgentsAboveBaseline, AgentSignal{Agent: agent, Calls: d.calls,
				BaselineCalls: b.calls, SpendMicros: d.micros, BaselineSpendMicros: b.micros, ActiveDays: active})
		}
	}
	bySpend := func(l []AgentSignal) {
		sort.Slice(l, func(i, j int) bool {
			if l[i].SpendMicros != l[j].SpendMicros {
				return l[i].SpendMicros > l[j].SpendMicros
			}
			return l[i].Agent < l[j].Agent
		})
	}
	bySpend(s.AgentsAboveBaseline)
	bySpend(s.NewAgents)

	for model, d := range priceDay {
		b, ok := priceBase[model]
		if !ok || d.in+d.out == 0 || b.in+b.out == 0 {
			continue
		}
		shareDay := basisPoints(d.out, d.in+d.out)
		shareBase := basisPoints(b.out, b.in+b.out)
		if shareDay-shareBase > OutputShareBP || shareBase-shareDay > OutputShareBP {
			continue
		}
		now, okNow := perMillion(d.micros, d.in+d.out)
		base, okBase := perMillion(b.micros, b.in+b.out)
		if !okNow || !okBase {
			continue
		}
		if base == 0 {
			if now > 0 {
				s.PriceMoves = append(s.PriceMoves, PriceMove{Model: model, MicrosPerM: now, FromZero: true})
			}
			continue
		}
		change := basisPoints(now-base, base)
		if change >= PriceMoveBP || change <= -PriceMoveBP {
			s.PriceMoves = append(s.PriceMoves, PriceMove{Model: model, MicrosPerM: now,
				BaselineMicrosPerM: base, ChangeBP: change})
		}
	}
	sort.Slice(s.PriceMoves, func(i, j int) bool { return s.PriceMoves[i].Model < s.PriceMoves[j].Model })
	for model := range modelsDay {
		if !modelsBase[model] {
			s.NewModels = append(s.NewModels, model)
		}
	}
	sort.Strings(s.NewModels)

	// A known key is used from a new source when it comes through a door it
	// never came through, or from an agent it was never used by while it was
	// one agent's key. A key two or more agents already shared is a crew key
	// (invariant 109: the whole crew reaches the gateway on one), and a new
	// agent on it through a known door is a hire, not a theft.
	newKeys := map[string]bool{}
	for k, u := range keySrcDay {
		agents, known := keyAgents[k.key]
		if !known {
			newKeys[k.key] = true
			continue
		}
		if keySrcBase[k] {
			continue
		}
		if !keyDoors[k.key][k.door] || (!agents[k.agent] && len(agents) == 1) {
			s.KeysFromNewSource = append(s.KeysFromNewSource, KeySource{Key: k.key, Agent: k.agent, Door: k.door,
				Calls: u.calls, Blocked: u.blocked})
		}
	}
	// A key with no history is new only when its agents' baselines carried
	// keys: an agent whose baseline came from an export written before
	// x_key_id had a key nobody recorded, and it is not new.
	for k := range newKeys {
		keyless := false
		for _, a := range keyDayAgents[k] {
			keyless = keyless || agentsKeyless[a]
		}
		if !keyless {
			s.NewKeys = append(s.NewKeys, k)
		}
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

// perMillion is micros per million tokens, refused rather than wrapped when
// the product would not fit in 64 bits.
func perMillion(micros, tokens int64) (int64, bool) {
	if tokens <= 0 || micros < 0 {
		return 0, false
	}
	if micros > math.MaxInt64/1_000_000 {
		return 0, false
	}
	return micros * 1_000_000 / tokens, true
}

// basisPoints is part of whole in hundredths of a percent, cut toward zero.
// The product is held in 128 bits, so a large part never wraps; a figure past
// 64 bits reads as the largest one. whole is positive.
func basisPoints(part, whole int64) int64 {
	size := uint64(part)
	if part < 0 {
		size = -size
	}
	hi, lo := bits.Mul64(size, 10_000)
	bp := uint64(math.MaxInt64)
	if hi < uint64(whole) {
		q, _ := bits.Div64(hi, lo, uint64(whole))
		bp = min(q, bp)
	}
	if part < 0 {
		return -int64(bp)
	}
	return int64(bp)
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
// packet under -prompt-data aggregates). Bounded: at most SignalListMax price
// moves are given, the rest counted.
func (s SpendSignals) Summary() string {
	avg := 0.0
	if s.BaselineDays > 0 {
		avg = float64(s.BaselineCalls) / float64(s.BaselineDays)
	}
	var newCalls int64
	for _, a := range s.NewAgents {
		newCalls += a.Calls
	}
	newText := fmt.Sprintf("%d %s new on the day", len(s.NewAgents), plural(len(s.NewAgents), "agent", "agents"))
	if len(s.NewAgents) > 0 {
		newText += fmt.Sprintf(" (%d %s)", newCalls, plural(int(newCalls), "call", "calls"))
	}
	parts := []string{
		fmt.Sprintf("%d calls against %.1f a day over the %d days before", s.Calls, avg, s.BaselineDays),
		fmt.Sprintf("%d %s far above its own baseline (%dx its average day or more)", len(s.AgentsAboveBaseline),
			plural(len(s.AgentsAboveBaseline), "agent", "agents"), RunawayFactor),
		newText,
	}
	var moves []string
	for i, p := range s.PriceMoves {
		if i == SignalListMax {
			moves = append(moves, fmt.Sprintf("and %d more", len(s.PriceMoves)-SignalListMax))
			break
		}
		if p.FromZero {
			moves = append(moves, "from nothing")
			continue
		}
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
		fmt.Sprintf("%d %s priced at the gateway's fallback rate, apart", s.FallbackCalls, plural(int(s.FallbackCalls), "call", "calls")),
		fmt.Sprintf("%d %s used from a new source", s.keysFromNewSource(), plural(s.keysFromNewSource(), "key", "keys")),
		fmt.Sprintf("%d %s new on the day", len(s.NewKeys), plural(len(s.NewKeys), "key", "keys")),
		fmt.Sprintf("%d %s with an identity finding", s.IdentityFindings, plural(int(s.IdentityFindings), "call", "calls")),
	)
	return "AI desk signals from the gateway's calls: " + strings.Join(parts, "; ") + "."
}
