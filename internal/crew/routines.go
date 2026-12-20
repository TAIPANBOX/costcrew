package crew

import (
	"database/sql"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/money"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

// SeedRoutines puts an estate's recurring FinOps routines on the board: in
// every sprint, one task per routine that ran that week, charged at the
// routine's cost per run times the runs that week. Closed sprints carry
// them posted; the active sprint carries the latest run done, with its
// finding as a deliverable waiting for a stamp. Only an estate with
// routines (meridian) has any; it runs once, and a board that already has
// them is left alone.
func SeedRoutines(db *sql.DB) (int, error) {
	p := world.Current()
	if p == nil || len(p.Routines) == 0 {
		return 0, nil
	}
	var have int
	if err := db.QueryRow(`SELECT COUNT(*) FROM tasks WHERE goal LIKE 'Routine:%'`).Scan(&have); err != nil {
		return 0, err
	}
	if have > 0 {
		return 0, nil
	}
	rows, err := db.Query(`SELECT id, start, finish, state FROM sprints ORDER BY start`)
	if err != nil {
		return 0, err
	}
	type sprint struct {
		id                   int
		start, finish, state string
	}
	var sprints []sprint
	for rows.Next() {
		var s sprint
		if err := rows.Scan(&s.id, &s.start, &s.finish, &s.state); err != nil {
			rows.Close()
			return 0, err
		}
		sprints = append(sprints, s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	var next int
	if err := db.QueryRow(`SELECT COALESCE(MAX(id),0) FROM tasks`).Scan(&next); err != nil {
		return 0, err
	}
	var nextArt int
	if err := db.QueryRow(`SELECT COALESCE(MAX(id),0) FROM artifacts`).Scan(&nextArt); err != nil {
		return 0, err
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	n := 0
	for _, s := range sprints {
		for _, r := range p.Routines {
			runs := runsIn(r, s.start, s.finish, p.AsOf)
			if runs == 0 {
				continue
			}
			who := r.Agent[strings.LastIndex(r.Agent, "/")+1:]
			spent := money.Cents(math.Round(r.CostPerRun * 100 * float64(runs)))
			state, finding := Posted, ""
			if s.state == "active" {
				state, finding = Done, r.Findings
			}
			next++
			goal := fmt.Sprintf("Routine: %s, %s. %d run(s) this sprint at %s a run.",
				r.Task, r.Cadence, runs, money.Cents(math.Round(r.CostPerRun*100)))
			if finding != "" {
				goal += " Last run " + r.LastRun + ": " + finding + "."
			}
			if _, err := tx.Exec(`INSERT INTO tasks
				(id, sprint, title, goal, assignee, desk, state, reason,
				 budget_cents, spent_cents, anomaly, created, updated, owner)
				VALUES (?,?,?,?,?,?,?,NULL,?,?,NULL,?,?,?)`,
				next, s.id, r.Task, goal, who, deskOf(tx, who), string(state),
				int64(spent*3/2), int64(spent), s.start, s.finish, ownerAt(tx, who)); err != nil {
				return n, err
			}
			n++
			if finding != "" {
				nextArt++
				if _, err := tx.Exec(`INSERT INTO artifacts
					(id, task, author, title, body, state, reason, created, stamped, stamper)
					VALUES (?,?,?,?,?,?,NULL,?,NULL,NULL)`,
					nextArt, next, who, r.Task, finding+".", string(Draft), s.finish); err != nil {
					return n, err
				}
			}
		}
	}
	return n, tx.Commit()
}

func deskOf(tx *sql.Tx, agent string) string {
	var d string
	_ = tx.QueryRow(`SELECT COALESCE(desk,'management') FROM analysts WHERE name=?`, agent).Scan(&d)
	if d == "" {
		return "management"
	}
	return d
}

// runsIn is how many times a routine ran between two days, by its cadence:
// daily every day, weekly or on Mondays once a week, monthly on its own day
// of the month (the day of its last run). Never past the estate's day.
func runsIn(r Routine, from, to, asOf string) int {
	f, err1 := time.Parse("2006-01-02", from)
	t, err2 := time.Parse("2006-01-02", to)
	last, err3 := time.Parse("2006-01-02", asOf)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0
	}
	if t.After(last) {
		t = last
	}
	lastRun, _ := time.Parse(time.RFC3339, r.LastRun)
	c := strings.ToLower(r.Cadence)
	n := 0
	for d := f; !d.After(t); d = d.AddDate(0, 0, 1) {
		switch {
		case strings.HasPrefix(c, "daily"):
			n++
		case strings.HasPrefix(c, "monday"), c == "weekly":
			if d.Weekday() == lastRun.Weekday() {
				n++
			}
		default: // monthly, working day 2
			if d.Day() == lastRun.Day() {
				n++
			}
		}
	}
	return n
}

// Routine is world.Routine, named here for runsIn's signature.
type Routine = world.Routine
