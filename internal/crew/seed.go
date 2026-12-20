package crew

import (
	"database/sql"
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/money"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// Seed fills the board with the work a crew this size would have done.
//
// A console that opens on an empty board teaches nobody anything: the states
// that matter are the unhappy ones, and they only exist in a history. So the
// fixture carries blocked work, returned work, work over its guard, and an
// analyst on probation whose first-pass rate is genuinely poor rather than
// asserted.
//
// Deterministic by construction: every choice comes from a hash of the thing
// being decided, never from a sequential generator, so the board is identical
// on every machine and does not depend on iteration order.
func Seed(db *sql.DB, anomalies []AnomalySeed) (sprints, tasks, artifacts int, err error) {
	if _, err := db.Exec(Schema); err != nil {
		return 0, 0, 0, err
	}
	// The column goes on beside the table that needs it, rather than in the
	// binary's startup, because the artifacts table has more than one caller:
	// the console seeds it, the test harness seeds it, and tools/run writes
	// into it. A migration that only main.go performs is a migration half the
	// callers do not have.
	if err := EnsureArtifactProvenance(db); err != nil {
		return 0, 0, 0, err
	}
	if err := EnsureLiveSpendLedger(db); err != nil {
		return 0, 0, 0, err
	}
	// Same reasoning, same place: OwnerOfAnomaly reads teams.owner on every
	// call, and a caller that forgot the migration would rather have it here
	// than fail every anomaly page with "no such table: teams".
	if err := EnsureTeamOwner(db); err != nil {
		return 0, 0, 0, err
	}
	var have int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sprints`).Scan(&have); err != nil {
		return 0, 0, 0, err
	}
	if have > 0 {
		return 0, 0, 0, nil
	}

	tx, err := db.Begin()
	if err != nil {
		return 0, 0, 0, err
	}
	defer tx.Rollback()

	weeks := isoWeeks(world.FirstDay, world.LastDay)
	// Twenty sprints is a season of work: enough for a rate to mean something
	// and few enough that the board is still readable.
	if len(weeks) > 20 {
		weeks = weeks[len(weeks)-20:]
	}

	taskID, artID := 0, 0
	for i, wk := range weeks {
		state := "closed"
		switch {
		case i == len(weeks)-1:
			state = "active"
		case i == len(weeks)-2:
			state = "closed"
		}
		res, err := tx.Exec(`INSERT INTO sprints(label, start, finish, state, goal) VALUES (?,?,?,?,?)`,
			wk.label, wk.start, wk.end, state, sprintGoal(wk.label))
		if err != nil {
			return 0, 0, 0, err
		}
		sid64, _ := res.LastInsertId()
		sid := int(sid64)
		sprints++

		for _, t := range plannedWork(wk, sid, state) {
			taskID++
			if _, err := tx.Exec(`INSERT INTO tasks
				(id, sprint, title, goal, assignee, desk, state, reason,
				 budget_cents, spent_cents, anomaly, created, updated, owner)
				VALUES (?,?,?,?,?,?,?,?,?,?,NULL,?,?,?)`,
				taskID, sid, t.Title, t.Goal, t.Assignee, t.Desk, string(t.State),
				nullIf(t.Reason), int64(t.Budget), int64(t.Spent),
				wk.start, wk.end, ownerAt(tx, t.Assignee)); err != nil {
				return 0, 0, 0, err
			}
			tasks++
			if a, ok := deliverableFor(t, taskID, wk); ok {
				artID++
				if _, err := tx.Exec(`INSERT INTO artifacts
					(id, task, author, title, body, state, reason, created, stamped, stamper)
					VALUES (?,?,?,?,?,?,?,?,?,?)`,
					artID, taskID, a.Author, a.Title, a.Body, string(a.State),
					nullIf(a.Reason), wk.end, nullIf(a.Stamped), nullIf(a.Stamper)); err != nil {
					return 0, 0, 0, err
				}
				artifacts++
			}
		}
	}

	// Every anomaly the estate produced gets its investigation opened in the
	// current sprint, which is what joins the two planes in both directions.
	var current int
	if err := tx.QueryRow(`SELECT id FROM sprints WHERE state='active' LIMIT 1`).Scan(&current); err != nil {
		current = sprints
	}
	for _, an := range anomalies {
		taskID++
		assignee, state := triageFor(an), Active
		if pick(an.ID, 3) == 0 && assignee != "ai-spend-watch" {
			assignee, state = "", Queued
		}
		if _, err := tx.Exec(`INSERT INTO tasks
			(id, sprint, title, goal, assignee, desk, state, reason,
			 budget_cents, spent_cents, anomaly, created, updated, owner)
			VALUES (?,?,?,?,?,?,?,NULL,?,?,?,?,?,?)`,
			taskID, current,
			fmt.Sprintf("Explain the %s move on %s", an.Service, an.Day),
			fmt.Sprintf("%s %s of baseline on the %s desk. Say what happened, "+
				"whether it recurs, and what it would take to stop it.",
				an.Excess.String(), directionWord(an.Direction), an.Source),
			nullIf(assignee), an.Source, string(state),
			int64(money.Cents(15_00)), int64(triageCost(an.ID)),
			an.ID, an.Day, an.Day, ownerAt(tx, assignee)); err != nil {
			return 0, 0, 0, err
		}
		tasks++
	}

	return sprints, tasks, artifacts, tx.Commit()
}

// AnomalySeed is the little this package needs to know about an anomaly, so
// it does not depend on the package that owns them.
type AnomalySeed struct {
	ID        string
	Source    string
	Service   string
	Day       string
	Direction string
	Excess    money.Cents
}

func directionWord(d string) string {
	if d == "down" {
		return "below"
	}
	return "above"
}

func triageFor(a AnomalySeed) string {
	// A finding the estate planted under its own name is worked by the
	// analyst that estate names for it (meridian: ai-spend-watch).
	for _, e := range world.Planted {
		if e.AnomalyID != "" && e.AnomalyID == a.ID {
			return "ai-spend-watch"
		}
	}
	switch a.Source {
	case "aws", "gcp", "azure":
		return "triage-" + a.Source
	case "ai":
		return "triage-ai"
	case "saas":
		return "saas-manager"
	}
	return "investigator-onprem"
}

func triageCost(id string) money.Cents {
	// Cents, so a triage that cost 42 cents reads as 0.42 and not as free.
	return money.Cents(20 + pick(id, 260))
}

// pick is a deterministic small integer derived from a string.
func pick(s string, n int) int {
	h := fnv.New64a()
	h.Write([]byte(s))
	return int(h.Sum64() % uint64(n))
}

type week struct{ label, start, end string }

func isoWeeks(from, to string) []week {
	f, err := time.Parse("2006-01-02", from)
	if err != nil {
		return nil
	}
	t, err := time.Parse("2006-01-02", to)
	if err != nil {
		return nil
	}
	// Walk to the first Monday so a sprint is a working week rather than an
	// arbitrary seven days.
	for f.Weekday() != time.Monday {
		f = f.AddDate(0, 0, 1)
	}
	var out []week
	for d := f; !d.After(t); d = d.AddDate(0, 0, 7) {
		y, w := d.ISOWeek()
		out = append(out, week{
			label: fmt.Sprintf("%d-W%02d", y, w),
			start: d.Format("2006-01-02"),
			end:   d.AddDate(0, 0, 6).Format("2006-01-02"),
		})
	}
	return out
}

func sprintGoal(label string) string {
	goals := []string{
		"Close the month: variance commentary on every desk that moved.",
		"Commitment coverage: what expires, what to renew, what to let lapse.",
		"Allocation: get untagged spend under a rule rather than under a heading.",
		"Unit economics for the AI desk: cost per outcome, not cost per token.",
		"Rightsizing pass on the two largest desks, evidence attached.",
		"Chargeback close, with a true-up somebody can read.",
	}
	return goals[pick(label, len(goals))]
}

// workFor is the piece of work this analyst's first skill produces.
//
// Derived from the crew rather than written out, because a hard-coded list of
// nine titles gave nine analysts a history and left the other thirty-one with
// an empty card. An agent that never appears on the board cannot be judged,
// which is the one thing a console like this exists to let somebody do.
func workFor(a world.Agent) (title, goal string) {
	skill := ""
	if len(a.Skills) > 0 {
		skill = a.Skills[0]
	}
	where := a.Desk
	if where == "management" {
		where = "the estate"
	}
	switch skill {
	case "variance-commentary":
		return "Variance commentary, " + a.Desk,
			"Explain every team's month-on-month move above 5 percent, and say which were decisions."
	case "rightsizing-analysis":
		return "Rightsizing candidates, " + a.Desk,
			"Proven at p95 over 14 days, with the rule printed beside the finding."
	case "exec-reporting":
		return "Desk report, " + a.Desk,
			"One page a stakeholder can act on, every number tied to its source."
	case "capacity-estimation":
		return "Capacity outlook, " + a.Desk,
			"What " + where + " needs next quarter, and how far the last such answer was out."
	case "anomaly-triage":
		return "Triage the week's findings, " + a.Desk,
			"Every new finding read within the day, with a named cause or a plain 'none established'."
	case "stakeholder-briefing":
		return "Team briefings, " + a.Desk,
			"Carry the teams' questions in and the answers back, in their own terms."
	case "ai-spend-analysis":
		return "AI spend review",
			"Tokens and GPU hours beside cost; price separated from volume."
	case "unit-economics":
		return "Unit economics review",
			"Cost per outcome, so a rising bill can be told from a rising workload."
	case "licence-reconciliation":
		return "SaaS seats against issued",
			"Money sitting in licences nobody signed into this quarter."
	case "renewal-negotiation-prep":
		return "Renewal preparation",
			"Every renewal inside 90 days, with usage evidence and a benchmark attached."
	case "allocation-rules":
		return "Allocation coverage",
			"How much cost still has no team, and which rule would give it one."
	case "commitment-modelling":
		return "Commitment waterline",
			"Utilisation against the 80 percent line, and what expires inside 90 days."
	case "forecasting-commentary":
		return "Forecast freeze",
			"Freeze the month's forecast and record the accuracy of the last one."
	case "kpi-benchmarking":
		return "KPI review",
			"Which KPIs can be reported this period, and which refuse and why."
	case "policy-review":
		return "Governance evidence",
			"Assemble the evidence that the estate's rules held, and name where they did not."
	case "data-quality-checks":
		return "Data quality sweep",
			"Every reported figure traced back to a charge, or the report stopped."
	case "vendor-benchmarking":
		return "Peer comparison",
			"Compare this estate against its peers on the few measures where it is fair."
	case "sustainability-reporting":
		return "Energy and carbon",
			"Report alongside cost, using the providers' own published factors."
	case "sprint-planning":
		return "Plan the crew's week",
			"Route each open question to the desk that owns it, with a guard on each."
	case "depreciation-modelling":
		return "Depreciation review, onprem",
			"What the estate still carries on the books against what it still runs."
	}
	if skill == "" {
		return a.Role, "Standing work for " + where + "."
	}
	return strings.ToUpper(skill[:1]) + strings.ReplaceAll(skill[1:], "-", " ") + ", " + where,
		"Standing work for " + where + ", from this analyst's brief."
}

// plannedWork is what the crew does in a week.
//
// Everybody who is on the rota can be given work; who actually is comes from a
// hash of the week and the name, so the board is the same on every machine and
// an analyst has a rhythm rather than a straight line.
func plannedWork(wk week, sprint int, sprintState string) []Task {
	var out []Task
	for _, a := range world.Crew {
		// Off the rota means off the board. A suspended analyst with work in
		// this week's sprint would contradict the reason on its own card.
		if a.State == world.Suspended {
			continue
		}
		key := wk.label + "|" + a.Name
		// Roughly two weeks in five. Onboarding is slower to start, and the
		// supervisor plans every week it is asked to.
		threshold := 4
		switch a.State {
		case world.Onboarding:
			threshold = 2
		case world.Restricted:
			threshold = 3
		}
		if a.Name == "supervisor" {
			threshold = 7
		}
		if pick(key, 10) >= threshold {
			continue
		}
		title, goal := workFor(a)
		skill := ""
		if len(a.Skills) > 0 {
			skill = a.Skills[0]
		}
		t := Task{
			Sprint: sprint, Title: title + " (" + wk.label + ")",
			Goal: goal, Assignee: a.Name, Desk: a.Desk,
			Budget: money.Cents(1500 + pick(key, 1500)),
		}
		t.Spent = money.Cents(pick(key+"spend", int(t.Budget)+400))

		switch {
		case sprintState == "active":
			// The open sprint is a working week: mostly in flight.
			switch pick(key+"state", 10) {
			case 0:
				t.State, t.Reason = Blocked, blockedReason(skill, key)
			case 1:
				t.State = Queued
			case 2:
				t.State = Done
			default:
				t.State = Active
			}
		default:
			switch pick(key+"state", 12) {
			case 0:
				t.State, t.Reason = Returned, returnedReason(skill, key)
			case 1:
				t.State, t.Reason = Blocked, blockedReason(skill, key)
			default:
				t.State = Posted
			}
		}
		// An analyst on probation genuinely has work coming back, rather than
		// a poor rate asserted on a card.
		if a.State == world.Probation && pick(key+"probation", 3) == 0 {
			t.State, t.Reason = Returned, returnedReason(skill, key)
		}
		out = append(out, t)
	}
	return out
}

// A reason has to fit the work it is on.
//
// These were picked at random from one pool, so "Plan the crew's week" was
// blocked because a tagging feed was stale, and "Renewal preparation" came
// back because "the saving is stated as saved" when it proposes no saving.
// Prose that contradicts the row it sits on is the same fault as a number
// taken from nowhere, and it is more obvious: a reader notices it first and
// then stops believing the figures too.
//
// Keyed on what the work IS, from the analyst's first skill.

var blockedByKind = map[string][]string{
	"data": {
		"Tagging feed from the azure desk has been stale since the 9th; the numbers would be wrong.",
		"Waiting on the platform team to confirm which account owns the untagged EC2.",
		"Cost Explorer call is metered and has not been approved for this month yet.",
	},
	"commitment": {
		"The commitment inventory export has not landed; nothing to reconcile against.",
		"The provider's utilisation report is two days behind, and a waterline from stale data is worse than none.",
	},
	"licence": {
		"Waiting on the vendor for a seat-level usage export; the invoice alone cannot say who signed in.",
		"The renewal quote has not arrived, so there is nothing to benchmark against.",
	},
	"people": {
		"The team it reports to has nobody available this week; a briefing nobody attends is not a briefing.",
		"Waiting on the finance systems team to confirm the cost centre before anything goes out in their name.",
	},
	"planning": {
		"Half the desk is on the incident, so a plan made now would be re-made on Monday.",
		"Waiting on the budget for the next quarter before committing anybody to a guard.",
	},
	"": {
		"Waiting on the platform team to confirm which account owns the untagged EC2.",
		"Blocked behind a question with the vendor that has been open for four days.",
	},
}

var returnedByKind = map[string][]string{
	"finding": {
		"Ranked by z-score rather than by money. Re-rank and resubmit.",
		"Says 'significant increase' without saying how much or against what.",
		"Two figures have no provenance id, so nobody can check them.",
	},
	"saving": {
		"The saving is stated as saved. It is found until somebody acts on it.",
		"The recommendation has no owner and no date, so it cannot be actioned.",
		"No coverage window given, so nobody can tell whether it was measured over a quiet week.",
	},
	"report": {
		"Opens with the method. Open with what it cost them and what to do about it.",
		"Three numbers with no source. A stakeholder cannot check a figure they cannot trace.",
		"Written for the FinOps team rather than for the team paying the bill.",
	},
	"forecast": {
		"No basis stated, so the number cannot be argued with or scored later.",
		"The error on the last one is not mentioned. A forecast with no track record is a guess.",
	},
	"": {
		"Two figures have no provenance id, so nobody can check them.",
		"Says 'significant increase' without saying how much or against what.",
	},
}

// workKind maps a skill onto the kind of reason that can be true about it.
func workKind(skill string) (blocked, returned string) {
	switch skill {
	case "variance-commentary", "anomaly-triage", "driver-classification",
		"data-quality-checks", "tag-coverage", "ai-spend-analysis":
		return "data", "finding"
	case "rightsizing-analysis", "depreciation-modelling", "capacity-estimation":
		return "data", "saving"
	case "commitment-modelling", "waterline-tracking":
		return "commitment", "saving"
	case "licence-reconciliation", "renewal-negotiation-prep", "renewal-calendar":
		return "licence", "saving"
	case "exec-reporting", "showback-narration", "unit-economics", "cost-per-outcome":
		return "people", "report"
	case "stakeholder-briefing", "policy-review", "evidence-assembly":
		return "people", "report"
	case "forecasting-commentary", "forecast-accuracy":
		return "data", "forecast"
	case "sprint-planning", "routing", "escalation":
		return "planning", "report"
	}
	return "", ""
}

func blockedReason(skill, key string) string {
	b, _ := workKind(skill)
	pool := blockedByKind[b]
	return pool[pick(key, len(pool))]
}

func returnedReason(skill, key string) string {
	_, rk := workKind(skill)
	pool := returnedByKind[rk]
	return pool[pick(key, len(pool))]
}

// deliverableFor writes the analyst's output, when there is one.
func deliverableFor(t Task, taskID int, wk week) (Artifact, bool) {
	switch t.State {
	case Queued, Blocked:
		return Artifact{}, false
	}
	key := fmt.Sprintf("%s|%d", wk.label, taskID)
	a := Artifact{
		Task: taskID, Author: t.Assignee,
		Title:   strings.TrimSuffix(t.Title, " ("+wk.label+")"),
		Body:    body(t, wk, key),
		Created: wk.end,
	}
	switch t.State {
	case Posted:
		a.State, a.Stamped, a.Stamper = PostedDraft, wk.end, "operator"
	case Returned:
		a.State, a.Reason = ReturnedDraft, t.Reason
	default:
		a.State = Draft
	}
	return a, true
}

func body(t Task, wk week, key string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## %s\n\n", strings.TrimSuffix(t.Title, " ("+wk.label+")"))
	fmt.Fprintf(&b, "%s\n\n", t.Goal)
	fmt.Fprintf(&b, "**What moved.** The %s desk finished the week at %s against a "+
		"plan of %s. The move is concentrated in two teams rather than spread, "+
		"which is why this is one finding and not four.\n\n",
		t.Desk, money.Cents(80_000+pick(key, 40_000)).String(),
		money.Cents(85_000+pick(key+"p", 30_000)).String())
	fmt.Fprintf(&b, "**What it would take.** The change is reversible inside a sprint "+
		"and needs one owner on the platform side. Estimated at %s a month, "+
		"found rather than saved: nothing moves until somebody acts.\n\n",
		money.Cents(20_000+pick(key+"s", 60_000)).String())
	b.WriteString("**What I could not establish.** Two of the largest line items " +
		"carry no team tag, so the split between them is an assumption and is " +
		"marked as one in the table.\n")
	return b.String()
}
