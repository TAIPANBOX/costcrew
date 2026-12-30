// Package deliver is what tools/run and tools/bench both send to a model:
// the TASK PACKET (the figures) and the prompt built around it, plus the
// single HTTP call that turns a prompt into a deliverable.
//
// It exists because Go refuses to import a "package main": tools/bench
// cannot call tools/run's unexported packet()/prompt(), and the two must
// build the IDENTICAL packet and prompt a live run would, or a bench that
// scores against them proves nothing about production. So this is the
// factoring B7-SPEC.md section 3 asks for when it says "factor the call and
// the parse out of it rather than copying them": Packet and Prompt moved
// here from tools/run/packet.go and tools/run/live.go (plus
// tools/run/mandate.go's jobDescriptionBlock, Prompt's own dependency), and
// tools/run keeps a one-line wrapper at each old call site so every existing
// caller and test is untouched. Call() -- the half that spends money -- did
// NOT move: it is entangled with tools/run's TokenFuse gateway headers
// (gatewayHeaders, gateway_test.go's 294 lines), which is a console-specific
// concern the bench has no flag for at all. Moving it would have risked that
// production path for a bench code path this agent is barred from ever
// running (B7-SPEC.md's own hard rule: -live is refused in every run this
// agent makes). tools/bench has its own small, separately-tested live caller
// instead; see tools/bench/live.go for why that is the honest trade-off.
package deliver

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/anomaly"
	"github.com/TAIPANBOX/costcrew/internal/crew"
	"github.com/TAIPANBOX/costcrew/internal/estate"
	"github.com/TAIPANBOX/costcrew/internal/finops"
	"github.com/TAIPANBOX/costcrew/internal/money"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// packetMaxBytes bounds the packet the same way every other fixed block in
// this prompt is bounded: a number somebody can check the actual output
// against, not a hope. 12 KiB is generous for the sections below (each is a
// handful of lines) and small next to the output cap this run already
// reserves at the model's per-token price.
const packetMaxBytes = 12 * 1024

const noFiguresSentence = "\nYou have not been given figures for this task.\n"

const truncatedNote = "\n... (cut: the packet is bounded at 12 KiB)\n"

// Packet builds the TASK PACKET, or the one sentence that stands in for it
// when an analyst holds no figures-read. Every section below is
// independently omitted when it has nothing to say, and the whole block is
// omitted (an empty string) when nothing came back at all -- additive,
// never misleading, the same rule jobDescriptionBlock already holds for a
// name no role family matches.
//
// hideDriver is B7-SPEC.md section 2's bench mode: true omits the anomaly's
// own driver: line and the whole "Drivers on this service and desk" section,
// so a bench scoring an analyst's named cause against the known driver label
// never hands that label to the analyst first. Every production caller
// passes false, which is the only value tools/run ever used before this
// flag existed and reproduces packet() byte for byte on a task with no
// driver at all.
func Packet(db *sql.DB, t crew.Task, a crew.Analyst, hideDriver bool) string {
	return PacketAt(db, t, a, hideDriver, time.Now())
}

// PacketAt is Packet with the clock given by the caller. Only the renewals
// section depends on today, so a test that needs it pins now to the day its
// fixture falls inside the window instead of the day the suite happens to run.
func PacketAt(db *sql.DB, t crew.Task, a crew.Analyst, hideDriver bool, now time.Time) string {
	rights := crew.RightsFor(a.Skills, a.State)
	if !HasString(rights, "figures-read") {
		return noFiguresSentence
	}

	var sections []string

	if t.Anomaly != "" {
		if an, err := anomaly.Get(db, t.Anomaly); err == nil {
			sections = append(sections, AnomalySection(an, hideDriver))
			if s := seriesSection(db, an); s != "" {
				sections = append(sections, s)
			}
			if !hideDriver {
				if s := driversSection(db, an, t.Desk); s != "" {
					sections = append(sections, s)
				}
			}
			if s := teamMonthSection(db, an); s != "" {
				sections = append(sections, s)
			}
			if s := lastExplanationSection(db, an); s != "" {
				sections = append(sections, s)
			}
			if s := spendSignalsSection(db, an); s != "" {
				sections = append(sections, s)
			}
			// Invariant 76. Never in a bench's hiding packet: the hint was
			// asked with the change registry in its state, so it can carry
			// the very driver the bench hides.
			if !hideDriver {
				if s := hintSection(db, an); s != "" {
					sections = append(sections, s)
				}
			}
		}
	}
	// "decision-framing" only, not "exec-reporting": exec-reporter carries
	// both (internal/world/world.go), and exec-reporting is ALSO the
	// desk reporters' own skill (reporter-aws and the rest), which is what
	// reportingSection just above already answers to. Gating executiveSection
	// on the skill the desk reporters do NOT have is what keeps the two
	// sections apart -- one desk's month against four estate-wide numbers
	// are different questions, and "management" (exec-reporter's own desk in
	// t.Desk) owns no team's spend for reportingSection to report on anyway.
	if HasString(a.Skills, "decision-framing") {
		if s := executiveSection(db); s != "" {
			sections = append(sections, s)
		}
	}
	// C5-SPEC.md: the optimizer families' own skill. Gated the same way as
	// every section above, by the skill that earns it (world.go seeds
	// optimizer-aws/gcp/azure/onprem with "rightsizing-analysis"), not by
	// role family name, so a re-briefed analyst gains or loses the section
	// exactly when its skills say so.
	if HasString(a.Skills, "rightsizing-analysis") {
		if s := recommendationsSection(db, t.Desk); s != "" {
			sections = append(sections, s)
		}
	}
	if HasString(a.Skills, "licence-reconciliation", "renewal-calendar",
		"renewal-negotiation-prep", "vendor-benchmarking") {
		if s := renewalsSection(db, now.UTC().Format("2006-01-02")); s != "" {
			sections = append(sections, s)
		}
	}
	if HasString(a.Skills, "commitment-modelling", "waterline-tracking") {
		if s := commitmentsSection(db); s != "" {
			sections = append(sections, s)
		}
	}

	// C9-SPEC.md section 2: "the three figures per source with the
	// thresholds and which is crossed." Never scoped to the task's own
	// desk (t.Desk is "management" for this role, seeded org-wide): the
	// mission is the whole estate, "freshness per source ... tag coverage
	// per desk" (roles.yaml's own reads line), so every desk is shown
	// regardless of which one the analyst happens to sit on.
	if HasString(a.Skills, "data-quality-checks", "tag-coverage") {
		if s := dataQualitySection(db); s != "" {
			sections = append(sections, s)
		}
	}

	if HasString(a.Skills, "exec-reporting", "showback-narration", "variance-commentary") {
		if s := reportingSection(db, t.Desk); s != "" {
			sections = append(sections, s)
		}
	}
	if HasString(a.Skills, "forecasting-commentary", "capacity-estimation", "forecast-accuracy") {
		if s := forecastingSection(db, t.Desk); s != "" {
			sections = append(sections, s)
		}
	}
	// C7-SPEC.md section 2: the AI desk's own two sections, gated by the
	// skills only ai-spend and unit-econ-ai hold (world.go's roster), the
	// same convention every skill-gated section above already follows.
	// Neither takes a desk argument: ai_calls has no desk column at all --
	// it IS the AI desk's own table, by construction, the way charges.source
	// is what makes every section above this one desk-general.
	if HasString(a.Skills, "ai-spend-analysis", "token-economics", "model-routing-review") {
		if s := aiSpendSection(db); s != "" {
			sections = append(sections, s)
		}
	}
	if HasString(a.Skills, "unit-economics", "cost-per-outcome") {
		if s := unitEconomicsSection(db); s != "" {
			sections = append(sections, s)
		}
	}
	// partnerBudgetSection (PARTNER-BUDGET-RECOMMENDATIONS-SPEC.md, CLAUDE.md
	// invariant 46): a provider's own budget recommendation, cited beside the
	// team's real one. Placed here, among aiSpendSection/renewalsSection/
	// commitmentsSection (the spec's own words for where this belongs) and
	// before closePackSection, which reserves the slot immediately before
	// memory for itself (its own comment below) -- see partnerBudgetSection's
	// own comment for why "stakeholder-briefing" is the right skill to gate
	// it on.
	if HasString(a.Skills, "stakeholder-briefing") {
		if s := partnerBudgetSection(db, t.Desk); s != "" {
			sections = append(sections, s)
		}
	}
	// closePackSection is C2-SPEC.md section 2's own section, appended here
	// -- after the anomaly-related sections above, before memory below --
	// deliberately: "yields before memory, after the anomaly" is that spec's
	// own words for this exact position, and BoundBytes below trims from the
	// END of the joined sections, so a section's place in this list IS its
	// place in line to be cut.
	if s := closePackSection(db, a, t); s != "" {
		sections = append(sections, s)
	}

	// ownHistorySection is MEMORY (B8-SPEC.md section 2) and is appended
	// LAST, deliberately, and this is the one place that order is decided:
	// BoundBytes below trims from the END of the joined sections, so
	// whatever is appended last is what yields first once the 12 KiB cap is
	// reached. Every section above -- the anomaly, the series, the drivers,
	// the team's month, the last posted explanation, reporting, forecasting
	// -- is never trimmed to make room for memory, because memory is the
	// only thing ever appended after them. Skipped ENTIRELY when hideDriver
	// is true: a past posted deliverable's own option can name the very
	// driver a bench run is hiding (a recurring cause explained before is
	// exactly the case memory exists for), so memory of past answers on the
	// same desk is itself an answer key.
	if !hideDriver {
		if s := ownHistorySection(db, a, t.Desk); s != "" {
			sections = append(sections, s)
		}
	}

	if len(sections) == 0 {
		return ""
	}
	// The policy (promptdata.go). Every section above has already left out
	// what its mode does not send (free text, rows); what is left is masked
	// here, ONCE, over the whole body and BEFORE the cap, so the 12 KiB bound
	// is a bound on what is sent and a token longer than the name it replaced
	// cannot push the packet past it. A mode that is not full also says, at
	// the top where the cap cannot cut it, what it is not sending.
	pol := ActivePolicy()
	joined := strings.Join(sections, "\n")
	note := ""
	if !pol.Full() {
		joined = pol.maskStore(db, joined, []string{a.Name})
		if pol.Aggregates() {
			// Added after the mask: it is this console's own sentence, and a
			// word in it that is somebody's team name must not be garbled.
			note = aggregatesNote + "\n\n"
		}
	}
	body := "\nTASK PACKET\n" + note + joined
	return BoundBytes(body, packetMaxBytes)
}

// BoundBytes caps s at max bytes, never splitting a UTF-8 rune, and says so
// when it cut something: a truncated figure with no note reads as a whole
// one.
func BoundBytes(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := max - len(truncatedNote)
	if cut < 0 {
		cut = 0
	}
	for cut > 0 && !isRuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + truncatedNote
}

func isRuneStart(b byte) bool { return b&0xC0 != 0x80 }

func HasString(list []string, want ...string) bool {
	for _, w := range want {
		for _, s := range list {
			if s == w {
				return true
			}
		}
	}
	return false
}

// -------------------------------------------------------------- the anomaly

func AnomalySection(an anomaly.Anomaly, hideDriver bool) string {
	pol := ActivePolicy()
	var b strings.Builder
	b.WriteString("The anomaly\n")
	fmt.Fprintf(&b, "source:    %s\n", an.Source)
	if an.Team != "" {
		fmt.Fprintf(&b, "team:      %s\n", an.Team)
	}
	// Aggregates send "the amount, baseline, z and day but no service": a
	// service is a row of the ledger, not a total.
	if !pol.Aggregates() {
		fmt.Fprintf(&b, "service:   %s\n", an.Service)
	}
	fmt.Fprintf(&b, "day:       %s\n", an.Day)
	fmt.Fprintf(&b, "direction: %s\n", an.Direction)
	fmt.Fprintf(&b, "amount:    %s\n", an.Amount)
	fmt.Fprintf(&b, "baseline:  %s\n", an.Baseline)
	fmt.Fprintf(&b, "excess:    %s\n", an.Excess)
	fmt.Fprintf(&b, "z:         %.2f\n", an.Z)
	if an.Rule != "" {
		fmt.Fprintf(&b, "rule:      %s\n", an.Rule)
	}
	// A driver's label is text somebody typed ("Migration to Datadog, led by
	// Priya"): withheld under masked, not sent under aggregates.
	if an.Driver != "" && !hideDriver && !pol.Aggregates() {
		if pol.Full() {
			fmt.Fprintf(&b, "driver:    %s\n", an.Driver)
		} else {
			fmt.Fprintf(&b, "driver:    %s\n", WithheldLabel)
		}
	}
	if an.CausedBy != "" && !pol.Aggregates() {
		fmt.Fprintf(&b, "caused by: %s (%s)\n", an.CausedBy, an.CausedByKind)
	}
	return b.String()
}

// hintSection is typryx's typed hint for the anomaly, when one was ever
// recorded (invariant 76), written as what it is: a suggestion from a
// classifier the analyst may disagree with, which decided nothing. Empty on a
// store with no hint, and on one that never had the hint columns, so a
// console without -typryx-url sends exactly the packet it sent before
// (invariant 77).
//
// Under -prompt-data (invariant 70): aggregates sends no cause for an
// anomaly, and a hint is a cause, so the section is not sent; masked sends
// it without the model's name, which is a name the store's list of names to
// mask does not hold, and the rest is masked with the packet.
func hintSection(db *sql.DB, an anomaly.Anomaly) string {
	pol := ActivePolicy()
	if pol.Aggregates() {
		return ""
	}
	h, ok, err := anomaly.HintOf(db, an.ID)
	if err != nil || !ok {
		return ""
	}
	if !pol.Full() {
		h.Model = ""
	}
	var b strings.Builder
	b.WriteString("A typed hint (a suggestion, not a finding)\n")
	if h.Answered() {
		fmt.Fprintf(&b, "typryx suggests: %s, probability %.2f\n", h.Class, h.Probability)
	} else {
		fmt.Fprintf(&b, "typryx gave no hint: %s\n", h.Reason)
	}
	fmt.Fprintf(&b, "source: %s", h.Source())
	if h.Model != "" {
		fmt.Fprintf(&b, ", model %s", h.Model)
	}
	b.WriteString("\n")
	if h.Answered() {
		b.WriteString("It saw only the fields its template names, never the series, " +
			"the team or the owner. You may disagree with it, and if you do, say why. " +
			"Nothing was decided because of it.\n")
	}
	return b.String()
}

// -------------------------------------------------------------- the series

// seriesSection prints the 28 days before an.Day and the 7 after, marking
// each day's weekday and flagging the ones that share the anomaly's own
// weekday: detect.Find judges "a Sunday against Sundays" (internal/detect's
// own header), so that is the "day type" a reader needs to see repeated.
func seriesSection(db *sql.DB, an anomaly.Anomaly) string {
	days, vals, err := estate.SeriesDays(db, estate.SeriesKey{
		Source: an.Source, Team: an.Team, Service: an.Service})
	if err != nil || len(days) == 0 {
		return ""
	}
	idx := -1
	for i, d := range days {
		if d == an.Day {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ""
	}
	from := idx - 28
	if from < 0 {
		from = 0
	}
	to := idx + 7
	if to > len(days)-1 {
		to = len(days) - 1
	}
	anWeekday := weekdayOf(an.Day)

	// Aggregates send the series as sums, not as the days.
	if ActivePolicy().Aggregates() {
		return seriesSums(an, days, vals, from, idx, to)
	}

	var b strings.Builder
	b.WriteString("The series (28 days before, 7 after; * marks the same " +
		"weekday as the anomaly; -> marks the anomaly's own day)\n")
	for i := from; i <= to; i++ {
		wd := weekdayOf(days[i])
		mark := " "
		if wd == anWeekday {
			mark = "*"
		}
		arrow := ""
		if days[i] == an.Day {
			arrow = " ->"
		}
		fmt.Fprintf(&b, "%s %s%s  %s%s\n", days[i], wd, mark, vals[i], arrow)
	}
	return b.String()
}

// seriesSums is the series under aggregates: the sum of the days before the
// anomaly, the anomaly's own day, and the sum of the days after, which is
// what "series sums" means -- the same money, none of the days.
func seriesSums(an anomaly.Anomaly, days []string, vals []money.Cents, from, idx, to int) string {
	var before, after money.Cents
	for i := from; i < idx; i++ {
		before += vals[i]
	}
	for i := idx + 1; i <= to; i++ {
		after += vals[i]
	}
	var b strings.Builder
	b.WriteString("The series, summed (the days before the anomaly, its own day, the days after)\n")
	fmt.Fprintf(&b, "%d days before: %s\n", idx-from, before)
	fmt.Fprintf(&b, "%s (the anomaly's own day): %s\n", an.Day, vals[idx])
	fmt.Fprintf(&b, "%d days after: %s\n", to-idx, after)
	return b.String()
}

func weekdayOf(day string) string {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return "???"
	}
	return t.Weekday().String()[:3]
}

// ------------------------------------------------------------- the drivers

// driversSectionWindowDays and driversSectionCap are B8-SPEC.md section 2's
// own numbers: the window that was 90 days is now 180 ("last six months"),
// and the list -- unbounded before -- is now capped, newest first, with a
// final "and N more" line when it is cut. Named constants because
// gates-have-teeth.sh's "keep 90 days" mutant case names this exact line.
const (
	driversSectionWindowDays = 180
	driversSectionCap        = 24
)

// driversSection lists registry rows on the anomaly's own service and desk,
// covering the six months ending on the anomaly's day: a row counts when its
// range reaches into that window and it started on or before the anomaly.
func driversSection(db *sql.DB, an anomaly.Anomaly, desk string) string {
	pol := ActivePolicy()
	if pol.Aggregates() {
		return "" // a driver is a row, and its label is typed text
	}
	all, err := estate.Drivers(db)
	if err != nil || len(all) == 0 {
		return ""
	}
	since := dayBefore(an.Day, driversSectionWindowDays)
	matches := func(d world.Driver) bool {
		if d.Source != desk {
			return false
		}
		if d.Scope != "*" && d.Scope != an.Service {
			return false
		}
		return d.End >= since && d.Start <= an.Day
	}

	total := 0
	for _, d := range all {
		if matches(d) {
			total++
		}
	}
	if total == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString("Drivers on this service and desk, last six months\n")
	shown := 0
	// estate.Drivers orders oldest first (date_start, label ASC), for the
	// drivers page's own sake; reversed here, rather than at the shared
	// reader, so this section alone reads newest first.
	for i := len(all) - 1; i >= 0 && shown < driversSectionCap; i-- {
		d := all[i]
		if !matches(d) {
			continue
		}
		label := d.Label
		if !pol.Full() {
			label = WithheldLabel
		}
		fmt.Fprintf(&b, "%s to %s  %s (%s)\n", d.Start, d.End, label, d.Kind)
		shown++
	}
	if total > shown {
		fmt.Fprintf(&b, "and %d more\n", total-shown)
	}
	return b.String()
}

func dayBefore(day string, n int) string {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return day
	}
	return t.AddDate(0, 0, -n).Format("2006-01-02")
}

// --------------------------------------------------------- the team's month

func teamMonthSection(db *sql.DB, an anomaly.Anomaly) string {
	if an.Team == "" {
		return ""
	}
	rows, err := finops.BudgetsFor(db, an.Source, an.Day[:7])
	if err != nil {
		return ""
	}
	for _, r := range rows {
		if r.Team != an.Team {
			continue
		}
		var b strings.Builder
		fmt.Fprintf(&b, "The team's month (%s, %s)\n", an.Team, an.Day[:7])
		fmt.Fprintf(&b, "budget:   %s\n", r.Budget)
		fmt.Fprintf(&b, "spend:    %s\n", r.Actual)
		fmt.Fprintf(&b, "variance: %s\n", r.Variance)
		return b.String()
	}
	return ""
}

// ------------------------------------------------- the last posted explanation

// lastExplanationSection finds the most recent POSTED artifact on a task
// that came from an anomaly on the same service, whichever anomaly it was:
// a written, human-approved answer for the same service is useful context
// regardless of which specific incident produced it.
func lastExplanationSection(db *sql.DB, an anomaly.Anomaly) string {
	pol := ActivePolicy()
	if pol.Aggregates() {
		return "" // a past deliverable is typed text about one service
	}
	var body, created, author string
	err := db.QueryRow(`
		SELECT ar.body, COALESCE(ar.stamped, ar.created, ''), COALESCE(ar.author,'')
		FROM artifacts ar
		JOIN tasks t ON t.id = ar.task
		JOIN anomalies an2 ON an2.id = t.anomaly
		WHERE an2.service = ? AND ar.state = 'posted'
		ORDER BY ar.stamped DESC, ar.id DESC LIMIT 1`, an.Service).
		Scan(&body, &created, &author)
	if err != nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("The last posted explanation on this service\n")
	fmt.Fprintf(&b, "by %s, %s\n", author, created)
	if pol.Full() {
		b.WriteString(trimBytes(body, 600))
	} else {
		b.WriteString(WithheldFreeText)
	}
	b.WriteString("\n")
	return b.String()
}

func trimBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && !isRuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

// --------------------------------------------------- the analyst's own history

// A person on this job remembers two things between tasks: what they said
// last time, and what happened to it. `@decided 2026-09-02`, the ask this
// section serves: analysts that take over, more fully, the work people in
// these roles do -- B8-SPEC.md section 1.

// ownHistorySection is the last three artifacts THIS analyst posted on THIS
// desk, newest first, each with the task title, the date it was posted, the
// first 240 bytes of the body, and the fate of every option it ended in.
// Empty when the analyst has never posted here: the section is absent, not a
// header over nothing, the same rule every other section in this file
// already holds.
func ownHistorySection(db *sql.DB, a crew.Analyst, desk string) string {
	if a.Name == "" || desk == "" {
		return ""
	}
	pol := ActivePolicy()
	if pol.Aggregates() {
		return "" // past deliverables and the fate of each option are rows of typed text
	}
	rows, err := db.Query(`
		SELECT ar.id, t.title, COALESCE(ar.stamped, ar.created, ''), ar.body
		FROM artifacts ar
		JOIN tasks t ON t.id = ar.task
		WHERE ar.author = ? AND ar.state = 'posted' AND t.desk = ?
		ORDER BY ar.stamped DESC, ar.id DESC
		LIMIT 3`, a.Name, desk)
	if err != nil {
		return ""
	}
	defer rows.Close()

	type ownArtifact struct {
		id    int
		title string
		when  string
		body  string
	}
	var got []ownArtifact
	for rows.Next() {
		var r ownArtifact
		if err := rows.Scan(&r.id, &r.title, &r.when, &r.body); err != nil {
			return ""
		}
		got = append(got, r)
	}
	if err := rows.Err(); err != nil || len(got) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString("What you posted on this desk before, and what happened to it\n")
	for _, r := range got {
		fmt.Fprintf(&b, "\n%s, posted %s\n", r.title, r.when)
		if pol.Full() {
			b.WriteString(trimBytes(r.body, 240))
		} else {
			b.WriteString(WithheldFreeText)
		}
		b.WriteString("\n")
		opts, err := crew.Options(db, r.id)
		if err != nil {
			continue
		}
		for _, o := range opts {
			if pol.Full() {
				fmt.Fprintf(&b, "  - %s: %s (%s)\n", o.Class, trimBytes(o.Summary, 80), fateOf(db, o))
			} else {
				fmt.Fprintf(&b, "  - %s: %s (%s)\n", o.Class, WithheldLabel, fateOfWithheld(db, o))
			}
		}
	}
	return b.String()
}

// fateOfWithheld is fateOf for a restricting mode: who decided and what they
// decided stay (the person is masked afterwards, like every name), the reason
// they typed does not.
func fateOfWithheld(db *sql.DB, o crew.Option) string {
	switch o.State {
	case crew.OptionApplied:
		return "applied by " + o.DecidedBy
	case crew.OptionRefused:
		return "refused by " + o.DecidedBy + ": " + WithheldLabel
	case crew.OptionNotChosen:
		return "not chosen (" + WithheldLabel + ")"
	case crew.OptionCarried:
		return "still waiting on " + waitingOwner(db, o.Artifact)
	default:
		return "open"
	}
}

// fateOf is one option's fate in words: what a person on this job would
// remember happened to what it proposed last time. The four fates
// artifact_options.state and decided_by can carry, plus "open" for one
// nobody has looked at yet.
func fateOf(db *sql.DB, o crew.Option) string {
	switch o.State {
	case crew.OptionApplied:
		return "applied by " + o.DecidedBy
	case crew.OptionRefused:
		return "refused by " + o.DecidedBy + ": " + trimBytes(o.Reason, 80)
	case crew.OptionNotChosen:
		return "not chosen (" + o.Reason + ")"
	case crew.OptionCarried:
		return "still waiting on " + waitingOwner(db, o.Artifact)
	default:
		return "open"
	}
}

// waitingOwner is who a carried option is waiting on: tasks.owner of the
// task the option's OWN deliverable answers (crew.TaskOwner via
// crew.TaskOfArtifact), the same lookup finops.ownerOfOption already uses
// for the same question from the supervisor's own side. decision_requests
// is keyed by the DECISION REQUEST's own artifact -- the supervisor's
// deliverable, crew.WriteDecisionRequest -- never by the artifact whose
// option was carried, so it is not what this reads.
func waitingOwner(db *sql.DB, artifactID int) string {
	taskID, err := crew.TaskOfArtifact(db, artifactID)
	if err != nil {
		return "unclaimed"
	}
	owner, err := crew.TaskOwner(db, taskID)
	if err != nil || owner == "" {
		return "unclaimed"
	}
	return owner
}

// ---------------------------------------------------------- data quality

// dataQualitySection is the data-quality role's own packet: C9-SPEC.md
// section 2. finops.DataQuality's own refusal (a threshold row roles.yaml
// does not carry, section 4's hostile case) is shown rather than hidden --
// "refuse to measure, say so" is what the analyst's own report is FOR, and
// a packet that silently omitted the section on that error would be the
// analyst reporting nothing wrong when the roles data itself is broken.
func dataQualitySection(db *sql.DB) string {
	today := time.Now().UTC().Format("2006-01-02")
	findings, err := finops.DataQuality(db, today)
	if err != nil {
		return fmt.Sprintf("\nData quality\ncannot measure: %v\n", err)
	}
	if len(findings) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Data quality (freshness, tag coverage, unallocated share; %s)\n", today)
	for _, f := range findings {
		fresh := fmt.Sprintf("%d day(s)", f.FreshnessDays)
		if !f.HasCharge {
			fresh = "no charge on record"
		}
		fmt.Fprintf(&b, "%-8s freshness %-18s (T.stale %d)  untagged %5.1f%%  unallocated %5.1f%%  (T.untagged %d%%)",
			f.Source, fresh, f.StaleThreshold, f.UntaggedPct, f.UnallocatedPct, f.UntaggedThresholdPct)
		if f.Crossed {
			fmt.Fprintf(&b, "  CROSSED: %s", f.Reason)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// ------------------------------------------------------ reporting and forecasting

// reportingSection is the desk's month for a skill whose job is to narrate
// it: totals, the practice's own allocation coverage, the top five movers
// on this desk, and how many anomalies are still open here. Shaped from
// desk() in internal/web/drill.go, the page the same data already renders
// for a person.
func reportingSection(db *sql.DB, desk string) string {
	if desk == "" {
		return ""
	}
	period, err := finops.OpenPeriod(db)
	if err != nil || period == "" {
		return ""
	}
	alloc, err := finops.Allocate(db, period)
	if err != nil {
		return ""
	}
	var total money.Cents
	var movers []finops.TeamCost
	for _, tc := range alloc.Teams {
		if tc.Source != desk {
			continue
		}
		total += tc.Loaded()
		movers = append(movers, tc)
	}
	openAnoms, _ := anomaly.List(db, anomaly.Filter{State: anomaly.Open, Source: desk})

	var b strings.Builder
	fmt.Fprintf(&b, "The desk's month (%s, %s)\n", desk, period)
	fmt.Fprintf(&b, "total:               %s\n", total)
	fmt.Fprintf(&b, "allocation coverage: %.1f%% (practice-wide)\n", alloc.Coverage)
	fmt.Fprintf(&b, "open anomalies:      %d\n", len(openAnoms))
	if len(movers) > 0 {
		b.WriteString("top movers:\n")
		for i, tc := range movers {
			if i >= 5 {
				break
			}
			fmt.Fprintf(&b, "  %-20s %s\n", tc.Team, tc.Loaded())
		}
	}
	return b.String()
}

// driversAppliedMarker is where finops.ProjectWithDrivers starts listing the
// drivers it applied inside its basis sentence. TestTheForecastBasisIsCutWhereItStartsNamingDrivers
// holds it against that function's real output.
const driversAppliedMarker = "; drivers applied: "

// forecastingSection is the driver-aware run-rate projection for the desk
// and the basis it was built from, plus the most recently frozen forecast
// and, once its own period has closed, the miss against what happened.
// C3-SPEC.md sections 1 and 2.
func forecastingSection(db *sql.DB, desk string) string {
	if desk == "" {
		return ""
	}
	pol := ActivePolicy()
	period, err := finops.OpenPeriod(db)
	if err != nil || period == "" {
		return ""
	}
	// A desk with nothing landed yet this period reads as ok=false, the
	// same graceful "nothing to project" this section has always allowed:
	// ProjectWithDrivers errors on a desk with no data at all, where the
	// old map-lookup here simply found no key. Only that ONE desk-scoped
	// question is folded into ok; every other failure (the store itself
	// being unavailable) would already have shown up in OpenPeriod above.
	amt, basis, lines, projErr := finops.ProjectWithDrivers(db, desk, period)
	ok := projErr == nil

	// "last" is the most recently frozen period, shown whether or not it
	// has closed yet (the normal case: the OPEN month is frozen too, the
	// same "including the open one" shape history.go's own seeding uses).
	// "scored" is the most recent CLOSED, graded one, tracked separately:
	// once the open month has its own fresh, unscored freeze, it is always
	// the highest period, and reusing ONE variable for both questions made
	// the miss of a genuinely closed month disappear the moment the open
	// month was frozen too -- found running the packet against the real
	// seeded estate (this PR's own report), not by any test that existed
	// before TestForecastingSectionShowsTheMissOfAClosedPeriodEvenWhenTheOpenOneIsAlsoFrozen.
	frozen, ferr := finops.Forecasts(db, period)
	var last, scored finops.Forecast
	haveLast, haveScored := false, false
	if ferr == nil {
		for _, f := range frozen {
			if f.Source != desk {
				continue
			}
			if !haveLast || f.Period > last.Period {
				last, haveLast = f, true
			}
			if f.HasAct && (!haveScored || f.Period > scored.Period) {
				scored, haveScored = f, true
			}
		}
	}
	if !ok && !haveLast {
		return ""
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Forecasting (%s, %s)\n", desk, period)
	if ok {
		fmt.Fprintf(&b, "run-rate projection: %s\n", amt)
		// The basis sentence ends in "; drivers applied: " and every driver's
		// own label, which is typed text. The lines below carry the rest of
		// it (kind, window, effect) with the label withheld.
		if !pol.Full() {
			if i := strings.Index(basis, driversAppliedMarker); i >= 0 {
				basis = basis[:i]
			}
		}
		fmt.Fprintf(&b, "basis: %s\n", basis)
		if len(lines) > 0 && !pol.Aggregates() {
			b.WriteString("drivers applied:\n")
			for _, l := range lines {
				label := l.Label
				if !pol.Full() {
					label = WithheldLabel
				}
				fmt.Fprintf(&b, "  %s (%s, %s to %s): %s\n", label, l.Kind, l.Start, l.End, l.Effect)
			}
		}
	}
	if haveLast {
		fmt.Fprintf(&b, "last frozen forecast: %s for %s", last.Forecast, last.Period)
		if last.HasAct {
			fmt.Fprintf(&b, ", graded %s (%.1f%% error)\n", last.Grade, last.ErrorPct)
		} else {
			b.WriteString(", not yet scored\n")
		}
	}
	if haveScored {
		// The next month explains the miss, C3-SPEC.md section 1: the
		// frozen figure against what happened, and whichever registered
		// drivers the frozen basis never named -- a driver added to the
		// registry only after the freeze, naming in hindsight what the
		// gap turned out to be.
		diff := scored.Actual - scored.Forecast
		fmt.Fprintf(&b, "miss (%s): frozen %s, actual %s, difference %s\n",
			scored.Period, scored.Forecast, scored.Actual, diff)
		if missed, merr := finops.Missed(db, desk, scored.Period, scored.Basis); merr == nil && len(missed) > 0 && !pol.Aggregates() {
			b.WriteString("missed drivers:\n")
			for _, d := range missed {
				label := d.Label
				if !pol.Full() {
					label = WithheldLabel
				}
				fmt.Fprintf(&b, "  %s (%s, %s to %s)\n", label, d.Kind, d.Start, d.End)
			}
		}
	}
	return b.String()
}

// ------------------------------------------------------------- the AI desk

// aiSpendSectionCap is C7-SPEC.md section 2's own number: top ten by cost,
// then "and N more" -- driversSection's own convention (driversSectionCap),
// reused here rather than invented anew.
const aiSpendSectionCap = 10

// aiSpendSection is ai-spend's own packet: this month's ai_calls grouped by
// agent (ResourceId) and by model, the blocked count named as the guard's
// saving rather than folded into cost (a blocked call always settles at
// zero -- the reader refuses any row that says otherwise), and the
// estimated share of x_cost_basis. Omitted entirely -- not a header over
// nothing, the convention every section in this file already holds --
// until real AI spend has landed on the desk.
func aiSpendSection(db *sql.DB) string {
	month, ok, err := finops.LatestRealAIMonth(db)
	if err != nil || !ok {
		return ""
	}
	byAgent, err := finops.AIByAgent(db, month)
	if err != nil || len(byAgent) == 0 {
		return ""
	}
	byModel, err := finops.AIByModel(db, month)
	if err != nil {
		return ""
	}
	settled, estimated, blockedBasis, err := finops.BasisCounts(db, month)
	if err != nil {
		return ""
	}
	byReason, err := finops.BlockedByReason(db, month)
	if err != nil {
		return ""
	}
	warn, err := finops.IdentityWarnings(db, month)
	if errors.Is(err, finops.ErrTooLarge) {
		return fmt.Sprintf("The AI desk's month (%s)\n  refused, %s\n", month, err)
	}
	if err != nil {
		return ""
	}
	basis, err := finops.PriceBases(db, month)
	if errors.Is(err, finops.ErrTooLarge) {
		return fmt.Sprintf("The AI desk's month (%s)\n  refused, %s\n", month, err)
	} else if err != nil {
		return ""
	}
	pii, err := finops.PIIFindings(db, month)
	if err != nil {
		return ""
	}

	var calls, blockedCalls int
	var total money.Micros
	for _, r := range byAgent {
		calls += r.Calls
		blockedCalls += r.BlockedCalls
		sum, ok := total.Plus(r.Cost)
		if !ok {
			// Each price basis fits and the desk's total does not (invariant 99).
			return fmt.Sprintf("The AI desk's month (%s)\n  refused, %s\n", month, finops.ErrTooLarge)
		}
		total = sum
	}

	var b strings.Builder
	fmt.Fprintf(&b, "The AI desk's month (%s)\n", month)
	fmt.Fprintf(&b, "total: %s, %d calls, %d blocked (the guard's saving, never a cost: a "+
		"blocked call always settles at zero)\n", total, calls, blockedCalls)
	if n := settled + estimated; n > 0 {
		fmt.Fprintf(&b, "basis: %d settled, %d estimated (%.0f%% of the non-blocked calls), "+
			"%d blocked\n", settled, estimated, float64(estimated)/float64(n)*100, blockedBasis)
	}
	// Invariant 90: the gateway's own reason for each block, a desk-wide
	// count, so it stays under aggregates. identity_mismatch is the one an
	// analyst must not read as an agent's overspend: the call was refused
	// for carrying another agent's id, and it is filed under the credential.
	if len(byReason) > 0 {
		parts := make([]string, 0, len(byReason))
		for _, r := range byReason {
			parts = append(parts, fmt.Sprintf("%d %s", r.Calls, r.Label()))
		}
		fmt.Fprintf(&b, "blocked by the gateway's reason: %s\n", strings.Join(parts, ", "))
		for _, r := range byReason {
			if r.Known && r.Reason == finops.IdentityMismatch {
				b.WriteString("identity_mismatch: the call carried an agent id that did not belong to " +
					"the credential that sent it; it was never forwarded, cost nothing, and is filed " +
					"under the credential (key:...), not the agent it claimed\n")
			}
		}
	}

	// Invariant 100: a call forwarded under identity warn mode is real spend
	// filed under an agent id nobody proved, and an analyst who reads it as
	// that agent's overspend blames the wrong agent. A desk-wide count, so it
	// stays under aggregates; the findings are the identity check's own
	// closed vocabulary, never a name.
	if warn.Calls > 0 {
		var reasons []string
		for _, g := range warn.ByTeam {
			for _, r := range g.Reasons {
				reasons = append(reasons, r.Reason)
			}
		}
		sort.Strings(reasons)
		reasons = slices.Compact(reasons)
		fmt.Fprintf(&b, "forwarded under identity warn mode: %d calls, %s (%s); the gateway's identity "+
			"check failed on each, it let them through anyway, and their spend is counted under the "+
			"agent id each claimed, which nobody proved\n", warn.Calls, warn.Cost, strings.Join(reasons, ", "))
	}

	// Invariant 103: a call the gateway priced off its book carries the
	// gateway's estimate, not a bill; the total above leaves it out, and the
	// analyst is told how much was left out, desk-wide, so it never reads the
	// gap as a saving or the estimate as spend.
	if basis.FallbackCalls > 0 || basis.FallbackCost > 0 {
		fmt.Fprintf(&b, "priced at the gateway's fallback rate (its price book had no price for the "+
			"model): %d calls, %s, an estimate and not a bill, left out of the total above\n",
			basis.FallbackCalls, basis.FallbackCost)
	}

	// Invariant 119: a guardrail's charge is money in the total above and no
	// call in the count beside it, so an analyst dividing one by the other is
	// told what else the total holds.
	if basis.Charges > 0 {
		fmt.Fprintf(&b, "charges with no call of their own (a guardrail's): %d, %s, spend inside the total "+
			"above and not calls\n", basis.Charges, basis.ChargesCost)
	}

	// Invariant 103: personal data the gateway's scanner found and let through,
	// as kinds and counts only, desk-wide, so it stays under aggregates.
	if pii.Calls > 0 {
		fmt.Fprintf(&b, "personal data the gateway's scanner found and let through: %d calls; %s "+
			"(kinds and counts only, never the values)\n", pii.Calls, finops.KindsText(pii.Kinds))
	}

	// Aggregates stop at the desk's totals: per agent and per model are rows.
	if ActivePolicy().Aggregates() {
		return b.String()
	}

	b.WriteString("\nBy agent, top ten by cost\n")
	shown := 0
	for _, r := range byAgent {
		if shown >= aiSpendSectionCap {
			break
		}
		note := ""
		if r.BlockedCalls > 0 {
			note = " (" + r.BlockedText() + ")"
		}
		if r.Credential {
			note += " [a credential, not an agent]"
		}
		if r.WarnedCalls > 0 {
			note += fmt.Sprintf(" [%d forwarded under identity warn, %s: the agent id is claimed, not proved]",
				r.WarnedCalls, r.WarnedCost)
		}
		if r.FallbackCalls > 0 || r.FallbackCost > 0 {
			note += fmt.Sprintf(" [+%s fallback-priced over %d calls, an estimate left out of the cost]",
				r.FallbackCost, r.FallbackCalls)
		}
		fmt.Fprintf(&b, "  %-56s %8s  %d calls, %d blocked%s\n", r.Agent, r.Cost, r.Calls, r.BlockedCalls, note)
		shown++
	}
	if len(byAgent) > shown {
		fmt.Fprintf(&b, "and %d more\n", len(byAgent)-shown)
	}

	b.WriteString("\nBy model, top ten by cost\n")
	shown = 0
	for _, r := range byModel {
		if shown >= aiSpendSectionCap {
			break
		}
		note := ""
		if r.FallbackCalls > 0 || r.FallbackCost > 0 {
			note = fmt.Sprintf(" [+%s fallback-priced, an estimate left out of the cost]", r.FallbackCost)
		}
		fmt.Fprintf(&b, "  %-24s %8s  %d calls, %d blocked%s\n", r.Model, r.Cost, r.Calls, r.BlockedCalls, note)
		shown++
	}
	if len(byModel) > shown {
		fmt.Fprintf(&b, "and %d more\n", len(byModel)-shown)
	}

	return b.String()
}

// unitEconomicsSection is unit-econ-ai's own packet: what one successful run
// cost each agent (invariant 121), and one sentence naming every agent that spent and set no outcome. The
// outcomes themselves are text from a file and are not in it. Omitted until
// real AI spend has landed, as aiSpendSection above.
func unitEconomicsSection(db *sql.DB) string {
	if ActivePolicy().Aggregates() {
		return "" // cost per outcome is read per agent: a row for each
	}
	month, ok, err := finops.LatestRealAIMonth(db)
	if err != nil || !ok {
		return ""
	}
	byAgent, err := finops.AIByAgent(db, month)
	if err != nil || len(byAgent) == 0 {
		return ""
	}
	o, err := finops.Outcomes(db, month)
	if err != nil {
		if why := finops.OutcomesRefusal(err); why != "" {
			return fmt.Sprintf("Unit economics, cost per outcome (%s)\n  refused, %s\n", month, why)
		}
		return ""
	}
	counts, err := finops.OutcomeCountsByAgent(db, month)
	if err != nil {
		return ""
	}
	parts := map[string]finops.AgentOutcomes{}
	for _, a := range o.Agents {
		parts[a.Agent] = a
	}

	var lines, noOutcome []string
	for _, r := range byAgent {
		if !r.Spent() {
			continue // nothing spent; not a gap, nothing to divide either
		}
		a := parts[r.Agent]
		tail := a.Counts() + "; " + r.Cost.String() + " total"
		if counts[r.Agent] == 0 && a.Successful+a.Failed+a.Ambiguous == 0 {
			noOutcome = append(noOutcome, r.Agent)
			continue
		}
		figure := "no successful run"
		if a.HasVal() {
			figure = a.Shown() + " per successful run"
		} else if a.Successful > 0 {
			figure = "no figure"
		}
		if out := a.LeftOut(); out != "" {
			tail += "; " + strings.TrimSuffix(out, ".")
		}
		lines = append(lines, fmt.Sprintf("  %-56s %s (%s)\n", r.Agent, figure, tail))
	}
	if len(lines) == 0 && len(noOutcome) == 0 {
		return ""
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Unit economics, cost per outcome (%s)\n", month)
	if len(lines) == 0 {
		b.WriteString("  no agent's calls this month carry an outcome\n")
	} else {
		b.WriteString("Counted by runs: an agent's whole cost of the runs that ended with an outcome, failed ones " +
			"included, over the ones that succeeded. A range adds what it spent with no outcome.\n")
	}
	for _, l := range lines {
		b.WriteString(l)
	}
	if o.Shared > 0 {
		fmt.Fprintf(&b, "runs more than one agent worked in: %d; each such run is counted for every one of them, "+
			"with that agent's own cost\n", o.Shared)
	}
	if len(noOutcome) > 0 {
		fmt.Fprintf(&b, "cost with no outcome header, said rather than invented, for: %s\n",
			strings.Join(noOutcome, ", "))
	}
	return b.String()
}

// ------------------------------------------------------------ the close pack

// C2-SPEC.md: a chargeback analyst's last three days of the month.
// `@decided 2026-09-02`, the ask this section serves: the crew is to take
// over, more fully, the work people in these roles do -- and a chargeback
// analyst's own words for the job are "reconcile, allocate, freeze, send the
// statements, answer the arguments."

// periodInTitle finds a YYYY-MM period inside a task's own title -- the
// same shape finops.Months and finops.Allocate already use as a period key.
// The chargeback-analyst family's single roles.yaml cadence line, "weekly,
// and the close pack monthly", covers two different kinds of task on the
// SAME analyst, and only the title tells this packet builder which one it
// is looking at: a period-naming title is the close pack, anything else is
// the family's own ordinary weekly work.
var periodInTitle = regexp.MustCompile(`\d{4}-\d{2}`)

// closePackSection is the chargeback-analyst family's own packet section
// (C2-SPEC.md section 2): allocation by method and team, coverage,
// unallocated cost with the rule ids that produced it, the true-up since
// the last close, and the invoice reconciliation once charges.invoice_id
// carries anything for the period -- one sentence saying it does not,
// otherwise. Empty, additively, when the role is not chargeback-analyst or
// the title names no period, the same rule every other section in this
// file already holds for a condition that does not apply.
func closePackSection(db *sql.DB, a crew.Analyst, t crew.Task) string {
	role, ok := crew.RoleForDesk(a.Name, a.Desk)
	if !ok || role.Family != "chargeback-analyst" {
		return ""
	}
	period := periodInTitle.FindString(t.Title)
	if period == "" {
		return ""
	}

	alloc, err := finops.Allocate(db, period)
	if err != nil {
		return ""
	}
	rules, err := finops.Rules(db)
	if err != nil {
		return ""
	}

	var b strings.Builder
	fmt.Fprintf(&b, "The close pack, %s\n", period)

	b.WriteString("\nAllocation rules in effect (method by desk and category)\n")
	for _, r := range rules {
		fmt.Fprintf(&b, "rule %d: %s / %s -> %s\n", r.ID, r.Source, r.Category, finops.MethodNote(r.Method))
	}

	b.WriteString("\nBy team: direct, allocated, loaded\n")
	for _, tc := range alloc.Teams {
		fmt.Fprintf(&b, "%s / %s: %s direct, %s allocated, %s loaded\n",
			tc.Source, tc.Team, tc.Direct, tc.Allocated, tc.Loaded())
	}
	fmt.Fprintf(&b, "coverage: %.1f%%\n", alloc.Coverage)

	fmt.Fprintf(&b, "\nUnallocated: %s\n", alloc.Unallocated)
	if pots, perr := finops.UnallocatedPots(db, period); perr == nil {
		for _, p := range pots {
			ruleName := "no rule"
			if p.RuleID != 0 {
				ruleName = fmt.Sprintf("rule %d", p.RuleID)
			}
			fmt.Fprintf(&b, "%s / %s: %s, %s (%s)\n", p.Source, p.Category, p.Amount, ruleName, p.Reason)
		}
	}

	// Customer units (costcrew#74): the units the AI gateway reports spend
	// for, and which of them a person has given a business unit. A proposal
	// for one is an allocation.rule option with a unit target; only an
	// owner's stamp applies it. Absent on an estate with no units.
	if units, uerr := finops.Units(db, period); uerr == nil && len(units) > 0 {
		b.WriteString("\nCustomer units (spend the AI gateway labelled by unit)\n")
		for _, u := range units {
			if u.Ruled {
				fmt.Fprintf(&b, "unit %s: %s loaded, charged back under %s\n", u.Unit, u.Loaded(), u.BusinessUnit)
			} else {
				fmt.Fprintf(&b, "unit %s: %s loaded, no unit rule yet\n", u.Unit, u.Loaded())
			}
		}
		b.WriteString("To propose a rule for a unit with none, end the deliverable with an " +
			"allocation.rule option whose target is " +
			`{"unit": "<the unit exactly as listed above>", "business_unit": "<what it is charged back under>"}` +
			"; only the owner's stamp applies it.\n")
	}

	b.WriteString("\nTrue-up since the last close\n")
	if trueUp, _, terr := finops.TrueUpFor(db, period); terr == nil {
		switch {
		case len(trueUp) > 0:
			for _, tu := range trueUp {
				fmt.Fprintf(&b, "%s / %s: %s then, %s now (%s)\n",
					tu.Source, tu.Team, tu.Frozen, tu.Now, tu.Delta)
			}
		default:
			if frozen, ferr := finops.FrozenPeriod(db, period); ferr == nil && frozen.Closed {
				b.WriteString("nothing has moved since the close.\n")
			} else {
				b.WriteString("no previous close to true up against.\n")
			}
		}
	}

	// Invoices are rows with an id each: not sent under aggregates.
	if ActivePolicy().Aggregates() {
		return b.String()
	}
	b.WriteString("\nInvoice reconciliation\n")
	if invoices, uncovered, has, ierr := finops.InvoiceReconciliation(db, period); ierr == nil {
		if !has {
			b.WriteString("no invoice column is loaded.\n")
		} else {
			for _, inv := range invoices {
				fmt.Fprintf(&b, "invoice %s: %s\n", inv.InvoiceID, inv.Amount)
			}
			if uncovered != 0 {
				fmt.Fprintf(&b, "not tied to any invoice: %s\n", uncovered)
			}
		}
	}

	return b.String()
}

// -------------------------------------------------------- the executive pack

// executiveSection is C8-SPEC.md section 2's own words: the four KPI
// figures with last period's value and the delta, and the last three
// posted explanations on the desks whose spend moved most, so the pack's
// "why" comes from what a desk actually posted rather than from a
// template. Empty when the estate has no charges at all, the same
// "additive, never misleading" rule every other section here holds.
func executiveSection(db *sql.DB) string {
	figs, period, previous, err := finops.Executive(db)
	if err != nil || len(figs) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "The executive pack (%s)\n", period)
	for _, f := range figs {
		b.WriteString(executiveFigureLine(f))
	}
	// The explanations are past deliverables, typed text (withheld under
	// masked, not sent under aggregates; movedDesksSection says which).
	if s := movedDesksSection(db, period, previous); s != "" {
		b.WriteString("\n")
		b.WriteString(s)
	}
	return b.String()
}

// executiveFigureLine is one KPI's own line. The Blocked check comes FIRST
// and returns on its own: C8-SPEC.md section 4, "a refused KPI appears as
// refused in the packet, not as zero", and gates-have-teeth.sh's "show a
// refused KPI as zero" case plants exactly this guard's removal, which
// falls through to the value branches below and prints f.Numeric's own Go
// zero value -- a real 0.0, not an absence, which is what makes the mutant
// catchable at all.
func executiveFigureLine(f finops.ExecutiveFigure) string {
	// The verdict ends every line, in the words of /kpis.
	verdict := fmt.Sprintf(" [target %s, %s]\n", f.Target, f.Verdict())
	if f.Blocked != "" {
		return fmt.Sprintf("%s: refused, %s", f.Name, f.Blocked) + verdict
	}
	if !f.HasVal {
		return "" // neither a value nor a refusal: nothing here to say, never invented
	}
	note := ""
	if f.Open {
		note = "  " + f.Note + "\n"
	}
	switch {
	case !f.HasPeriod:
		return fmt.Sprintf("%s: %s (no previous period)", f.Name, f.ShownUnit()) + verdict + note
	case !f.PrevHasVal:
		reason := f.PrevBlocked
		if reason == "" {
			reason = "no cost in that period"
		}
		return fmt.Sprintf("%s: %s (previous period: refused, %s)", f.Name, f.ShownUnit(), reason) + verdict + note
	case !f.HasDelta:
		return fmt.Sprintf("%s: %s (was %s; no change stated: %s)", f.Name, f.ShownUnit(), f.Prev(), f.NoDelta) + verdict + note
	}
	delta := fmt.Sprintf("%+.2f", f.Delta) // a one-cent move is a real change
	if strings.HasPrefix(f.Unit, "%") {
		delta = fmt.Sprintf("%+.1f", f.Delta)
	}
	return fmt.Sprintf("%s: %s (was %s, %s)", f.Name, f.ShownUnit(), f.Prev(), delta) + verdict + note
}

// movedDesksSection is the last three posted explanations -- any analyst's,
// any task's -- on the desk or desks whose total spend moved most between
// previous and period, ranked by the SIZE of the move either way (the
// overview page's own movers(), internal/web/pages.go, already reads "what
// changed" the same way, not "what went up"). Filled desk by desk, newest
// explanation first, stopping at three: a desk that moved the most but has
// nothing posted on it yet (the boundary C8-SPEC.md section 4 names)
// contributes nothing, and the next desk in the ranking fills the rest,
// which is why this reads "desks" and not "the desk".
func movedDesksSection(db *sql.DB, period, previous string) string {
	pol := ActivePolicy()
	if pol.Aggregates() {
		return ""
	}
	if previous == "" {
		return "" // nothing to compare a move against yet: the estate's first period
	}
	now, err := estate.Totals(db, period)
	if err != nil {
		return ""
	}
	was, err := estate.Totals(db, previous)
	if err != nil {
		return ""
	}

	type moved struct {
		desk  string
		delta money.Cents
	}
	var moves []moved
	for _, d := range world.Desks {
		delta := now[d.Name] - was[d.Name]
		if delta == 0 {
			continue
		}
		moves = append(moves, moved{d.Name, delta})
	}
	if len(moves) == 0 {
		return ""
	}
	// world.Desks is a fixed order, not a ranked one: sorted here, and
	// stably, so two desks tied on the size of their move keep world.Desks's
	// own order rather than whatever order the loop above happened to visit
	// them in -- the same nondeterminism invariant 7 (CLAUDE.md) already
	// guards every other ranked list in this console against.
	sort.SliceStable(moves, func(i, j int) bool {
		return moves[i].delta.Abs() > moves[j].delta.Abs()
	})

	var b strings.Builder
	shown := 0
	for _, m := range moves {
		if shown >= 3 {
			break
		}
		rows, err := lastPostedOnDesk(db, m.desk, 3-shown)
		if err != nil || len(rows) == 0 {
			continue
		}
		if shown == 0 {
			b.WriteString("The last posted explanations on the desks whose spend moved most\n")
		}
		for _, r := range rows {
			fmt.Fprintf(&b, "\n%s, %s, %s\n", r.title, r.desk, r.when)
			if pol.Full() {
				b.WriteString(trimBytes(r.body, 200))
			} else {
				b.WriteString(WithheldFreeText)
			}
			b.WriteString("\n")
		}
		shown += len(rows)
	}
	return b.String()
}

type postedRow struct {
	title, desk, when, body string
}

// lastPostedOnDesk is the last n posted deliverables on desk, any analyst,
// newest first -- the same notion of "posted explanation" this file already
// holds in lastExplanationSection and ownHistorySection, just not scoped to
// one service (lastExplanationSection) or one author (ownHistorySection):
// the executive pack cares about what the DESK posted, not who posted it.
func lastPostedOnDesk(db *sql.DB, desk string, n int) ([]postedRow, error) {
	if n <= 0 {
		return nil, nil
	}
	rows, err := db.Query(`SELECT t.title, COALESCE(ar.stamped, ar.created, ''), ar.body
		FROM artifacts ar JOIN tasks t ON t.id = ar.task
		WHERE t.desk = ? AND ar.state = 'posted'
		ORDER BY ar.stamped DESC, ar.id DESC LIMIT ?`, desk, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []postedRow
	for rows.Next() {
		var r postedRow
		if err := rows.Scan(&r.title, &r.when, &r.body); err != nil {
			return nil, err
		}
		r.desk = desk
		out = append(out, r)
	}
	return out, rows.Err()
}

// --------------------------------------------------------- the SaaS renewals

// renewalsSectionWindowDays is the calendar's own horizon. roles.yaml's
// saas-portfolio-manager family names it in its own words, under owes: "the
// renewal calendar ninety days out."
const renewalsSectionWindowDays = 90

// renewalsSection is the SaaS desk's calendar for the two roles that read it
// (roles.yaml families saas-portfolio-manager and renewals-analyst): every
// licence the saas-seats connector has imported (internal/finops.Licences)
// that renews within the next ninety days of today, each with its own
// notice deadline, issued versus active seats, the waste sitting in idle
// ones, and the honest word that no benchmark is connected -- never a
// figure with no source behind it, C6-SPEC.md section 2's own words.
//
// `@decided 2026-09-02`, the boundary this section is written around without
// crossing: an agent does not negotiate with a vendor on its own -- what
// follows is background FOR the pack a person takes into that conversation
// (roles.yaml's recommendation.renewal), never the conversation itself, and
// nothing here proposes dropping a seat or a term; that is the model's own
// job, working from these facts, inside its own job description.
//
// Empty when nothing has been imported: a generated licence never reaches
// the licences table (world.Licences stays in memory, seeded nowhere near
// the store), so a fresh install omits this section entirely, the same
// additive rule every section in this file already holds.
func renewalsSection(db *sql.DB, today string) string {
	if ActivePolicy().Aggregates() {
		return "" // a renewal is a vendor and a product: a row each
	}
	rows, err := finops.RenewalsWithin(db, renewalsSectionWindowDays, today)
	if err != nil || len(rows) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "The SaaS renewal calendar, next %d days from %s\n",
		renewalsSectionWindowDays, today)
	for _, l := range rows {
		fmt.Fprintf(&b, "\n%s / %s\n", l.Vendor, l.Product)
		fmt.Fprintf(&b, "  renews:          %s, a %d-month term\n", l.Renews, l.TermMonths)
		deadline := l.NoticeDeadline()
		fmt.Fprintf(&b, "  notice deadline: %s%s\n", deadline, noticeStatus(deadline, today))
		fmt.Fprintf(&b, "  issued/active:   %d/%d over %d days (idle %d)\n",
			l.Issued, l.Active30, l.ActiveWindowDays, l.Idle())
		fmt.Fprintf(&b, "  waste:           %s a month\n", l.Waste())
		// No benchmark connector exists in this practice today -- the same
		// honest gap roles.yaml's benchmarking-analyst family names for the
		// estate's own KPIs ("no fair comparison exists" otherwise). Never a
		// number invented to fill this line.
		b.WriteString("  benchmark:       no benchmark\n")
	}
	return b.String()
}

// noticeStatus flags a deadline that has already gone by. "" for an unset
// deadline (an imported row with no valid Renews, which the reader that
// writes this table already refuses, so this is unreached in practice) and
// for one still ahead.
func noticeStatus(deadline, today string) string {
	if deadline == "" || deadline >= today {
		return ""
	}
	return " (already passed)"
}

// ------------------------------------------------------------ commitments

// commitmentsCandidateCap is C4-SPEC.md section 2's own words, "top ten
// candidates with 'and N more'": the break-even list is bounded the same
// shape driversSection already bounds an unbounded registry, so a store
// holding many real commitments cannot itself grow the packet past a
// reasonable size.
const commitmentsCandidateCap = 10

// commitmentsSection is real coverage, utilisation, the expiry calendar and
// break-even for the commitment analyst (C4-SPEC.md), reading only what a
// connector has actually written to the store's own commitments table.
// Absent entirely -- not a header over nothing, the rule every other
// section in this file already holds -- until finops.HasRealCommitments is
// true: the generated waterline (world.Commitments) is not this analyst's
// evidence, and a packet that quoted it would be handing the model figures
// nobody measured.
func commitmentsSection(db *sql.DB) string {
	real, err := finops.HasRealCommitments(db)
	if err != nil || !real {
		return ""
	}
	period, err := finops.OpenPeriod(db)
	if err != nil || period == "" {
		return ""
	}
	cov, err := finops.Coverage(db, period)
	if err != nil || len(cov) == 0 {
		return ""
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Commitments (%s)\n", period)
	b.WriteString("coverage: committed spend over eligible spend, per desk\n")
	for _, c := range cov {
		if c.OK {
			fmt.Fprintf(&b, "  %-8s %5.1f%%  (%s committed of %s eligible)\n",
				c.Source, c.Pct, c.CommittedCents, c.EligibleCents)
		} else {
			fmt.Fprintf(&b, "  %-8s refused: no eligible spend to be a percentage of "+
				"(%s committed)\n", c.Source, c.CommittedCents)
		}
	}

	// Coverage is per desk, a total. Utilisation, the calendar and break-even
	// are per commitment: rows, each with an id. Aggregates stop here.
	if ActivePolicy().Aggregates() {
		return b.String()
	}

	if util, uerr := finops.CommitmentUtilisation(db, period); uerr == nil && len(util) > 0 {
		b.WriteString("\nutilisation: used over committed, per commitment\n")
		for _, u := range util {
			if u.OK {
				fmt.Fprintf(&b, "  %-16s %6.1f%%  (%s a month, expires %s)\n",
					u.ID, u.Pct, u.MonthlyCents, u.End)
			} else {
				fmt.Fprintf(&b, "  %-16s refused: this commitment costs nothing a month\n", u.ID)
			}
		}
	}

	if asOf, aerr := finops.AsOfDay(db); aerr == nil && asOf != "" {
		if exp, eerr := finops.ExpiringCommitments(db, 90, asOf); eerr == nil && len(exp) > 0 {
			fmt.Fprintf(&b, "\nExpiring in the next 90 days (as of %s)\n", asOf)
			for _, e := range exp {
				fmt.Fprintf(&b, "  %-16s %s, %s desk, expires %s\n", e.ID, e.Kind, e.Source, e.End)
			}
		}
	}

	if be, berr := finops.BreakEvens(db, period); berr == nil && len(be) > 0 {
		b.WriteString("\nBuy or wait: each candidate's own price against the on-demand run rate " +
			"it would cover, largest saving first\n")
		shown := 0
		for _, r := range be {
			if shown >= commitmentsCandidateCap {
				break
			}
			if r.OK {
				fmt.Fprintf(&b, "  %-16s buy: %s a month saved, %d month(s) to break even "+
					"(%s committed vs %s on-demand)\n",
					r.ID, r.MonthlySavingCents, r.Months, r.MonthlyCents, r.OnDemandCents)
			} else {
				fmt.Fprintf(&b, "  %-16s wait: on-demand (%s) does not exceed the committed "+
					"price (%s); never breaks even\n", r.ID, r.OnDemandCents, r.MonthlyCents)
			}
			shown++
		}
		if len(be) > shown {
			fmt.Fprintf(&b, "and %d more\n", len(be)-shown)
		}
	}

	return b.String()
}

// ------------------------------------------------- the gateway's signals

// spendSignalsSection is the gateway's own evidence for an AI-desk anomaly
// (invariant 116): what the calls behind the day did differently from the 28
// days before, so the analyst can tell a runaway agent from a change of price,
// a misconfiguration and a key used from a new source. Empty for any other
// desk, and for a day the gateway recorded nothing on.
//
// Under -prompt-data aggregates it is the counts alone (Summary), which name
// no agent, key, model, team or door; under masked the packet's own mask
// covers the names, as for every other section.
func spendSignalsSection(db *sql.DB, an anomaly.Anomaly) string {
	s, ok, err := finops.SignalsFor(db, an)
	if errors.Is(err, finops.ErrTooLarge) {
		return fmt.Sprintf("The gateway's signals for this anomaly (its calls on %s)\n  refused, %s\n", an.Day, err)
	}
	if err != nil || !ok {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "The gateway's signals for this anomaly (its calls on %s against the %d days before)\n",
		s.Day, s.BaselineDays)
	b.WriteString(s.Summary() + "\n")
	if !ActivePolicy().Aggregates() {
		max := finops.SignalListMax
		more := func(n int) {
			if n > max {
				fmt.Fprintf(&b, "  and %d more\n", n-max)
			}
		}
		if len(s.AgentsAboveBaseline) > 0 {
			fmt.Fprintf(&b, "agents far above their own baseline (%dx their average day or more, %d calls at least):\n",
				finops.RunawayFactor, finops.RunawayMinCalls)
			for i, a := range s.AgentsAboveBaseline {
				if i == max {
					break
				}
				fmt.Fprintf(&b, "  - %s: %d calls against %.1f a day over the %d days it existed, spend %s against %s over them\n",
					a.Agent, a.Calls, float64(a.BaselineCalls)/float64(a.ActiveDays), a.ActiveDays,
					money.Micros(a.SpendMicros), money.Micros(a.BaselineSpendMicros))
			}
			more(len(s.AgentsAboveBaseline))
		}
		if len(s.NewAgents) > 0 {
			b.WriteString("agents new on the day:\n")
			for i, a := range s.NewAgents {
				if i == max {
					break
				}
				fmt.Fprintf(&b, "  - %s: %d calls, spend %s\n", a.Agent, a.Calls, money.Micros(a.SpendMicros))
			}
			more(len(s.NewAgents))
		}
		for i, p := range s.PriceMoves {
			if i == max {
				more(len(s.PriceMoves))
				break
			}
			if p.FromZero {
				fmt.Fprintf(&b, "unit price of %s: %s USD per million tokens against nothing in the baseline\n",
					p.Model, money.Micros(p.MicrosPerM))
				continue
			}
			fmt.Fprintf(&b, "unit price of %s: %s USD per million tokens against %s (%+.1f%%), at the same output share\n", p.Model,
				money.Micros(p.MicrosPerM), money.Micros(p.BaselineMicrosPerM), float64(p.ChangeBP)/100)
		}
		if len(s.NewModels) > 0 {
			fmt.Fprintf(&b, "models new on the day: %s\n", joinBounded(s.NewModels, max))
		}
		for i, k := range s.KeysFromNewSource {
			if i == max {
				more(len(s.KeysFromNewSource))
				break
			}
			fmt.Fprintf(&b, "key %s used by %s through the %s door, %d calls (%d refused): never from that agent and door in the baseline\n",
				k.Key, k.Agent, k.Door, k.Calls, k.Blocked)
		}
		if len(s.NewKeys) > 0 {
			fmt.Fprintf(&b, "keys new on the day: %s\n", joinBounded(s.NewKeys, max))
		}
	}
	b.WriteString("How to read them: runaway_agent is an agent far above its own baseline at an unchanged price, " +
		"or an agent new on the day with a large number of calls; " +
		"price_change is flat volume at another unit price at the same output share; misconfiguration is a new model, far more tokens per " +
		"call, or calls the gateway refused; a known key used from a new source, with identity findings beside " +
		"it, is a credential used by someone it was not issued to. They are evidence, not a finding.\n")
	return b.String()
}

// joinBounded joins at most max names and counts the rest.
func joinBounded(names []string, max int) string {
	if len(names) <= max {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:max], ", ") + fmt.Sprintf(" and %d more", len(names)-max)
}
