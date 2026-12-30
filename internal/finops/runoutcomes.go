package finops

// The month's runs reduced to outcomes, and what a successful one costs
// (invariant 121). An agent tags calls (x_outcome); what succeeds or fails is
// the run. TokenFuse (crates/core/src/outcomes.rs) and verdryx (costper.py)
// reduce a trace the same way, and testdata/parity holds the three together.

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/money"
)

// OutcomeKind says what a row of the outcome table stands for. It is kept
// apart from the label because the label is whatever a file carried: an agent
// may tag a run "(untagged)", and that run has an outcome.
type OutcomeKind int

const (
	Labelled  OutcomeKind = iota // runs that ended with one outcome
	Ambiguous                    // runs whose last outcome cannot be told
	Untagged                     // runs that never set one
	NoRun                        // calls that name no run
	Folded                       // outcomes past the ones a page lists, added up (Table)
)

// OutcomeRow is one line of the month's outcome table, in the shape of
// `tokenfuse outcomes`.
type OutcomeRow struct {
	Kind    OutcomeKind
	Label   string // the outcome, when Kind is Labelled
	Success bool
	Runs    int
	Calls   int // refused ones included, a charge with no call of its own not
	Blocked int
	Cost    money.Micros
	// Estimate is what the gateway priced at its fallback rate, kept out of
	// Cost (invariant 103).
	Estimate money.Micros
}

// HasMean is false with no run, and where all the row spent is an estimate.
// Mean is what one of its runs cost.
func (r OutcomeRow) HasMean() bool { return r.Runs > 0 && (r.Cost > 0 || r.Estimate == 0) }

func (r OutcomeRow) Mean() money.Micros {
	if r.Runs == 0 {
		return 0
	}
	return r.Cost / money.Micros(r.Runs)
}

// CostPerRun is what one successful run cost, as its two numerators over one
// denominator. Known is the money of runs with an outcome, successful and
// failed alike: the attempts that failed are part of what a success cost. All
// adds the money nobody labelled.
//
// Money no outcome explains may be anything, so neither figure is a bound on
// what a full labelling would say: an unlabelled run that did succeed would
// grow the denominator and lower both.
type CostPerRun struct {
	Successful, Failed, Untagged, Ambiguous int
	NoRunCalls                              int
	Known, All                              money.Micros
	// Estimate is what the gateway priced at its fallback rate. It is in neither
	// numerator (invariant 103) while its runs are in the denominator, so a
	// figure with one is too low and says so.
	Estimate money.Micros
}

// HasVal is false with no successful run, where there is nothing to divide by,
// and with nothing but estimates, where there is no cost to divide: the reader
// is told that instead of a number.
func (c CostPerRun) HasVal() bool { return c.Successful > 0 && !c.onlyEstimates() }

func (c CostPerRun) onlyEstimates() bool { return c.All == 0 && c.Estimate > 0 }

func (c CostPerRun) Low() money.Micros  { return c.per(c.Known) }
func (c CostPerRun) High() money.Micros { return c.per(c.All) }

// per is the only division. It drops the part below a micro-unit, which keeps
// Micros.String the only rounding: rounded here too, 1.2349996 would read 1.24.
func (c CostPerRun) per(m money.Micros) money.Micros {
	if c.Successful == 0 {
		return 0
	}
	return m / money.Micros(c.Successful)
}

// Closed is true when every run has one outcome, no money lies outside the runs
// and none was left out as an estimate. Two equal figures are not enough: a
// refused run with no outcome cost nothing and still has none.
func (c CostPerRun) Closed() bool { return c.explained() && c.Estimate == 0 }

func (c CostPerRun) explained() bool {
	return c.Untagged == 0 && c.Ambiguous == 0 && c.NoRunCalls == 0 && c.Known == c.All
}

// Range is the two ends as a person reads them; low is "" when they are the
// same amount. Two amounts that round to the same cents are written in full,
// because "1.29 to 1.29" reads as a mistake.
func (c CostPerRun) Range() (low, high string) {
	l, h := c.Low(), c.High()
	switch {
	case l == h:
		return "", h.String()
	case l.String() == h.String():
		return l.Exact(), h.Exact()
	}
	return l.String(), h.String()
}

// Shown is the figure as one string.
func (c CostPerRun) Shown() string {
	low, high := c.Range()
	return shownRange(low, high)
}

func shownRange(low, high string) string {
	if low == "" {
		return high
	}
	return low + " to " + high
}

func (c *CostPerRun) count(kind OutcomeKind, success bool) {
	switch {
	case kind == Ambiguous:
		c.Ambiguous++
	case kind == Untagged:
		c.Untagged++
	case success:
		c.Successful++
	default:
		c.Failed++
	}
}

// AgentOutcomes is one agent's part: its own money, over the successful runs it
// made a call in. A run two agents worked in counts once for each, and once
// for the month.
type AgentOutcomes struct {
	Agent string
	CostPerRun
	Shared int // of its runs, how many another agent made a call in too
	spent  bool
}

// RunOutcomes is one month's runs reduced to outcomes.
type RunOutcomes struct {
	CostPerRun
	Success []string // the outcomes that count as a success
	Rows    []OutcomeRow
	Agents  []AgentOutcomes // by name
	// AgentsSpent is how many agents spent this month, and AgentsNone how many
	// of them worked in no run that ended with an outcome.
	AgentsSpent, AgentsNone int
	Crossed                 int // runs that have rows in another month too
	ChargeOnly              int // runs whose call is not in this month, only a charge
	Shared                  int // runs more than one agent made a call in
	// ends is how many runs ended with an outcome in a call of each team and
	// model: the actions on /ai. It is there also when the figure is refused.
	ends map[unitKey]runEnds
}

type unitKey struct{ team, model string }

type runEnds struct{ runs, estimated int }

// ErrTooLarge is amounts that do not fit in 64 bits together
// (invariant 99).
var ErrTooLarge = errors.New("the amounts are too large to add up in 64 bits")

// OutcomesRefusal is why Outcomes gave no figure, for a reader, when the reason
// is the data or the setting; "" for a store that failed.
func OutcomesRefusal(err error) string {
	if errors.Is(err, ErrTooLarge) || errors.Is(err, connectors.ErrSuccessOutcomes) {
		return err.Error()
	}
	return ""
}

// Outcomes reduces the month's rows of ai_calls. A run belongs to every month
// its rows are in, with that month's part, as on /ai/runs (invariant 101).
func Outcomes(db *sql.DB, month string) (RunOutcomes, error) {
	var o RunOutcomes
	if has, err := aiCallsTableExists(db); err != nil || !has {
		return o, err
	}
	runs, over, err := reduceRuns(db, month)
	if err != nil {
		return o, err
	}
	o.ends = map[unitKey]runEnds{}
	for id, r := range runs {
		// A charge alone is counted where its call was (CostPerRun).
		if id == "" || r.calls == 0 {
			continue
		}
		if kind, _, by := r.outcome(); kind == Labelled {
			e := o.ends[unitKey{by.team, by.model}]
			e.runs++
			if r.estimate > 0 {
				e.estimated++
			}
			o.ends[unitKey{by.team, by.model}] = e
		}
	}
	if o.Success, err = connectors.SuccessOutcomes(db); err != nil {
		return o, err
	}
	success := map[string]bool{}
	for _, s := range o.Success {
		success[s] = true
	}
	type rowKey struct {
		kind  OutcomeKind
		label string
	}
	table := map[rowKey]*OutcomeRow{}
	agents := map[string]*AgentOutcomes{}
	labelled := map[string]bool{}
	sum := adder{over: over}
	var size int64 // of every amount, so that Table can add up any of its rows
	for id, r := range runs {
		k := rowKey{kind: NoRun}
		if id != "" {
			k.kind, k.label, _ = r.outcome()
		}
		good := k.kind == Labelled && success[k.label]
		t := table[k]
		if t == nil {
			t = &OutcomeRow{Kind: k.kind, Label: k.label, Success: good}
			table[k] = t
		}
		sum.size(&size, int64(r.cost))
		sum.size(&size, int64(r.estimate))
		t.Calls += r.calls
		t.Blocked += r.blocked
		sum.to(&t.Cost, r.cost)
		sum.to(&t.Estimate, r.estimate)
		sum.to(&o.All, r.cost)
		sum.to(&o.Estimate, r.estimate)
		if k.kind == Labelled {
			sum.to(&o.Known, r.cost)
		}
		workers := 0
		for _, p := range r.agents {
			if p.calls > 0 {
				workers++
			}
		}
		switch {
		case k.kind == NoRun:
			o.NoRunCalls += r.calls
		case r.calls == 0:
			// A charge settled after its call's month closed. The run, and its
			// outcome, are counted in the month of the call.
			o.ChargeOnly++
		default:
			t.Runs++
			o.count(k.kind, good)
			if workers > 1 {
				o.Shared++
			}
		}
		for name, p := range r.agents {
			a := agents[name]
			if a == nil {
				a = &AgentOutcomes{Agent: name}
				agents[name] = a
			}
			a.spent = a.spent || p.spent
			sum.to(&a.All, p.cost)
			sum.to(&a.Estimate, p.estimate)
			if k.kind == Labelled {
				sum.to(&a.Known, p.cost)
			}
			switch {
			case k.kind == NoRun:
				a.NoRunCalls += p.calls
			case p.calls > 0:
				a.count(k.kind, good)
				labelled[name] = labelled[name] || k.kind == Labelled
				if workers > 1 {
					a.Shared++
				}
			}
		}
	}
	if sum.over {
		return RunOutcomes{Success: o.Success, ends: o.ends}, ErrTooLarge
	}
	for _, t := range table {
		o.Rows = append(o.Rows, *t)
	}
	sort.Slice(o.Rows, func(i, j int) bool {
		if o.Rows[i].Kind != o.Rows[j].Kind {
			return o.Rows[i].Kind < o.Rows[j].Kind
		}
		return o.Rows[i].Label < o.Rows[j].Label
	})
	for name, a := range agents {
		o.Agents = append(o.Agents, *a)
		if a.spent {
			o.AgentsSpent++
			if !labelled[name] {
				o.AgentsNone++
			}
		}
	}
	sort.Slice(o.Agents, func(i, j int) bool { return o.Agents[i].Agent < o.Agents[j].Agent })

	// The month's runs once each, so a long run is looked up once and not once
	// per row of it.
	err = db.QueryRow(`SELECT COUNT(*) FROM (SELECT DISTINCT run_id FROM ai_calls WHERE day LIKE ?1 AND run_id<>'') r
		WHERE EXISTS (SELECT 1 FROM ai_calls c WHERE c.run_id=r.run_id AND c.day NOT LIKE ?1)`, month+"%").Scan(&o.Crossed)
	return o, err
}

// adder adds money and remembers whether anything did not fit.
type adder struct{ over bool }

func (a *adder) to(t *money.Micros, m money.Micros) {
	sum, ok := t.Plus(m)
	if !ok {
		a.over = true
		return
	}
	*t = sum
}

// count adds a count and remembers whether it did not fit.
func (a *adder) count(to *int64, v int64) {
	sum := money.Micros(*to)
	a.to(&sum, money.Micros(v))
	*to = int64(sum)
}

// size adds how large v is, whatever its sign. While the sizes of all that is
// added fit in 64 bits, so does the sum of any part of it.
func (a *adder) size(to *int64, v int64) {
	if v == math.MinInt64 {
		a.over = true
		return
	}
	a.count(to, max(v, -v))
}

// addTo adds into an estimate's figure, which begins unknown.
func (a *adder) addTo(to **int64, v int64) {
	if *to == nil {
		*to = new(int64)
	}
	a.count(*to, v)
}

// ------------------------------------------------------------- one run

// numbering is a set of a run's rows whose order one counter gives. Each
// gateway door counts a run's steps for itself (invariant 102), and a row from
// an export before the step column has only its instant. Steps of two
// numberings are not comparable, so each finds its own last outcome and the
// clock decides between those. Comparing row by row, "by step if both have
// one, else by time", would not be an order at all: three rows can each be
// later than the next.
type numbering struct {
	door    string
	stepped bool
}

// lastOutcome is the latest labelled row seen so far in one numbering.
type lastOutcome struct {
	step        int64 // 0 throughout when the numbering has none
	at          time.Time
	label       string
	team, model string // of the call that set it
	unclear     bool   // another row at the same place says something else
}

// after is 1 when l is later than m, 0 at the same place, -1 when earlier.
func (l lastOutcome) after(m lastOutcome) int {
	if l.step != m.step {
		if l.step > m.step {
			return 1
		}
		return -1
	}
	return l.at.Compare(m.at)
}

// merge is m and l at the same place: one outcome, or an unclear one. The
// smaller of two equals is kept, so the order rows are read in never shows.
func (l lastOutcome) merge(m lastOutcome) lastOutcome {
	l.unclear = l.unclear || m.unclear || l.label != m.label
	if m.label < l.label || (m.label == l.label && (m.team < l.team || (m.team == l.team && m.model < l.model))) {
		l.label, l.team, l.model = m.label, m.team, m.model
	}
	return l
}

type agentPart struct {
	calls          int
	cost, estimate money.Micros
	spent          bool
}

type runPart struct {
	last           map[numbering]lastOutcome
	agents         map[string]*agentPart
	calls, blocked int
	cost, estimate money.Micros
}

func (r *runPart) offer(n numbering, l lastOutcome) {
	have, ok := r.last[n]
	if ok {
		switch l.after(have) {
		case -1:
			return
		case 0:
			l = have.merge(l)
		}
	}
	r.last[n] = l
}

// outcome is how the run ended, and the row that said so.
func (r *runPart) outcome() (OutcomeKind, string, lastOutcome) {
	var end lastOutcome
	found := false
	for _, l := range r.last {
		l.step = 0 // of another numbering: only the instant compares
		switch {
		case !found || l.after(end) > 0:
			end, found = l, true
		case l.after(end) == 0:
			end = end.merge(l)
		}
	}
	switch {
	case !found:
		return Untagged, "", end
	case end.unclear:
		return Ambiguous, "", end
	}
	return Labelled, end.label, end
}

// reduceRuns reads the month's rows once, in whatever order the store returns
// them, and keeps one entry per run; "" holds the rows that name none. over is
// true when an amount did not fit: how the runs ended is still right then.
func reduceRuns(db *sql.DB, month string) (runs map[string]*runPart, over bool, err error) {
	rows, err := db.Query(`SELECT COALESCE(run_id,''), COALESCE(door,'`+connectors.DoorMain+`'), step, ts,
			COALESCE(outcome,''), agent, COALESCE(team,''), model, billed_microusd, blocked,
			CASE WHEN `+connectors.FallbackPricedSQL+` THEN 1 ELSE 0 END, `+connectors.CallSQL+`
		FROM ai_calls WHERE day LIKE ?`, month+"%")
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	runs = map[string]*runPart{}
	sum := adder{}
	for rows.Next() {
		var run, door, ts, label, agent, team, model string
		var step sql.NullInt64
		var billed money.Micros
		var blocked, fallback, isCall bool
		if err := rows.Scan(&run, &door, &step, &ts, &label, &agent, &team, &model, &billed, &blocked, &fallback, &isCall); err != nil {
			return nil, false, err
		}
		r := runs[run]
		if r == nil {
			r = &runPart{last: map[numbering]lastOutcome{}, agents: map[string]*agentPart{}}
			runs[run] = r
		}
		a := r.agents[agent]
		if a == nil {
			a = &agentPart{}
			r.agents[agent] = a
		}
		if isCall {
			r.calls++
			a.calls++
		}
		switch {
		case blocked:
			r.blocked++
		case fallback:
			sum.to(&r.estimate, billed)
			sum.to(&a.estimate, billed)
			a.spent = a.spent || isCall
		default:
			sum.to(&r.cost, billed)
			sum.to(&a.cost, billed)
			a.spent = a.spent || isCall || billed != 0
		}
		if label != "" && run != "" {
			// Read as an instant and not as text: 09:00:00Z sorts after
			// 09:00:00.500Z, and one instant has as many spellings as zones.
			at, err := time.Parse(time.RFC3339, ts)
			if err != nil {
				return nil, false, fmt.Errorf("the instant %q of a call of run %q: %w", ts, run, err)
			}
			r.offer(numbering{door, step.Valid}, lastOutcome{step: step.Int64, at: at, label: label, team: team, model: model})
		}
	}
	return runs, sum.over, rows.Err()
}

// ------------------------------------------------------------- in words

// PerRunUnit is the unit of a figure counted by runs. A figure from a business
// outcome feed has another, and two figures of different units are never
// compared (Executive).
const PerRunUnit = "USD per successful run"

// Rule says what the figure is made of.
func (c CostPerRun) Rule() string {
	if c.Failed == 0 {
		return fmt.Sprintf("Counted by runs: %d ended with an outcome, all of them a success, and this is what one cost.", c.Successful)
	}
	return fmt.Sprintf("Counted by runs: %d ended with an outcome and %d of them succeeded. The figure is what all %d cost, the failed ones "+
		"included, divided by %d.", c.Successful+c.Failed, c.Successful, c.Successful+c.Failed, c.Successful)
}

// unlabelled is what has no outcome, in words, leaving out what there is none of.
func (c CostPerRun) unlabelled() string {
	var out []string
	add := func(n int, one, many string) {
		if n > 0 {
			out = append(out, fmt.Sprintf("%d %s", n, plural(n, one, many)))
		}
	}
	add(c.Untagged, "run set no outcome", "runs set no outcome")
	add(c.Ambiguous, "run set two outcomes at one instant", "runs set two outcomes at one instant")
	add(c.NoRunCalls, "call names no run", "calls name no run")
	return strings.Join(out, ", ")
}

// Counts is the runs behind a figure, in words.
func (c CostPerRun) Counts() string {
	s := fmt.Sprintf("%d succeeded, %d did not", c.Successful, c.Failed)
	if u := c.unlabelled(); u != "" {
		s += ", " + u
	}
	return s
}

// Gap says why the range is open and what the figure leaves out, or "" when it
// is closed.
func (c CostPerRun) Gap() string {
	return strings.TrimSpace(c.openRange() + " " + c.LeftOut())
}

func (c CostPerRun) openRange() string {
	if c.explained() {
		return ""
	}
	why := c.unlabelled()
	if why == "" {
		why = "some charges belong to no run with an outcome"
	}
	cost := c.All - c.Known
	switch {
	case cost == 0 && c.Estimate > 0:
		return "The range is open: " + why + ". That adds no spend, so both ends are the same."
	case cost == 0:
		return "The range is open: " + why + ". That cost nothing, so both ends are the same."
	}
	return fmt.Sprintf("The range is open: %s. That cost %s: the lower figure leaves it out and the upper one adds it. "+
		"If any of it was in fact a success, both would be lower.", why, inFull(cost))
}

// LeftOut names the money the figure does not hold, or "" when it holds all.
func (c CostPerRun) LeftOut() string { return leftOut(c.Estimate) }

// leftOut is said beside any figure that counts something whose money is only
// an estimate.
func leftOut(estimate money.Micros) string {
	if estimate == 0 {
		return ""
	}
	return inFull(estimate) + " more was priced at the gateway's fallback rate. That is an estimate and not a bill, so it is left out, " +
		"and what it was spent on is counted without that money: the figure is too low."
}

// inFull is an amount in a sentence about it: one that four decimals would
// show as nothing is written whole.
func inFull(m money.Micros) string {
	if m > 0 && m < 50 {
		return m.Exact()
	}
	return m.String()
}

// NoFigure says why there is nothing to divide by, or "" when there is. With
// no successful run it still names what the fallback price left out of every
// cost (invariant 103).
func (o RunOutcomes) NoFigure() string {
	why := o.noFigure()
	if why == "" || o.Successful > 0 || o.Estimate == 0 {
		return why // with successes the reason names the amount itself
	}
	return why + " " + inFull(o.Estimate) + " was priced at the gateway's fallback rate. That is an estimate and not a bill, " +
		"so it is in no cost here."
}

func (o RunOutcomes) noFigure() string {
	if o.HasVal() {
		return ""
	}
	if o.Successful > 0 {
		return fmt.Sprintf("%d %s succeeded this month and every amount of the month, %s together, was priced at the gateway's "+
			"fallback rate. That is an estimate and not a bill, so there is no cost to divide.",
			o.Successful, plural(o.Successful, "run", "runs"), inFull(o.Estimate))
	}
	if o.Failed > 0 {
		return fmt.Sprintf("%d %s ended with an outcome this month and none of them with one that counts as a success, "+
			"so there is nothing to divide by. Which outcomes count is set on the TokenFuse FOCUS export connector.",
			o.Failed, plural(o.Failed, "run", "runs"))
	}
	s := fmt.Sprintf("no run on the AI desk this month ended with one outcome (x_outcome); "+
		"%d of %d agents that spent this month have none. A cost per outcome derived from a "+
		"cost with nothing counted is not a unit economic, it is the same number wearing a "+
		"denominator.", o.AgentsNone, o.AgentsSpent)
	if u := o.unlabelled(); u != "" {
		s += " What there is: " + u + "."
	}
	return s
}

// outcomeRowsShown is how many outcomes the table lists by name.
const outcomeRowsShown = 50

// Table is Rows for a page: a file can carry any number of outcomes, so the
// ones past the limit are added up in one row. Successful outcomes come first
// and the rows that are not an outcome are always there.
func (o RunOutcomes) Table() []OutcomeRow {
	var out, failed, tail []OutcomeRow
	for _, r := range o.Rows {
		switch {
		case r.Kind != Labelled:
			tail = append(tail, r)
		case r.Success:
			out = append(out, r)
		default:
			failed = append(failed, r)
		}
	}
	if room := max(outcomeRowsShown-len(out), 0); len(failed) > room {
		rest := OutcomeRow{Kind: Folded, Label: fmt.Sprintf("%d more outcomes, none a success", len(failed)-room)}
		for _, r := range failed[room:] {
			rest.Runs += r.Runs
			rest.Calls += r.Calls
			rest.Blocked += r.Blocked
			rest.Cost += r.Cost
			rest.Estimate += r.Estimate
		}
		failed = append(failed[:room:room], rest)
	}
	return append(append(out, failed...), tail...)
}

const outcomeLabelRunes = 80

// Name is the row's name as a page prints it. An outcome is text from a file:
// characters that do not print are replaced and a long one is cut.
func (r OutcomeRow) Name() string {
	switch r.Kind {
	case Ambiguous:
		return "(ambiguous)"
	case Untagged:
		return "(untagged)"
	case NoRun:
		return "(no run id)"
	case Folded:
		return r.Label
	}
	var b strings.Builder
	n := 0
	for _, c := range r.Label {
		if n == outcomeLabelRunes {
			b.WriteString("…")
			break
		}
		if !unicode.IsPrint(c) {
			c = unicode.ReplacementChar
		}
		b.WriteRune(c)
		n++
	}
	return b.String()
}

// Meaning is what the row's runs did, in a few words.
func (r OutcomeRow) Meaning() string {
	switch r.Kind {
	case Ambiguous:
		return "two different outcomes at one instant, and no step to order them"
	case Untagged:
		return "never set an outcome"
	case NoRun:
		return "calls, and charges, that name no run"
	}
	if r.Success {
		return "counts as a success"
	}
	return "does not count as a success"
}
