package finops

// An agent's runs by the model they used (invariant 122): how many succeeded
// and what a successful one cost, over runs that used that model and no other.
// Runs, their outcomes and what counts as a success are invariant 121's, read
// by the same reduction.

import (
	"database/sql"
	"sort"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
)

// MinRunsPerModel is the fewest labelled runs an agent and a model are compared
// over: under it a share moves too much with each run to be read.
const MinRunsPerModel = 30

// ModelOutcomeRow is one agent's labelled runs on one model. Its CostPerRun
// holds the money of those runs alone, so both ends are one.
type ModelOutcomeRow struct {
	Agent, Model string
	CostPerRun
}

// Runs is how many of the runs ended with an outcome.
func (r ModelOutcomeRow) Runs() int { return r.Successful + r.Failed }

// Enough is whether the runs are many enough to show a figure over.
func (r ModelOutcomeRow) Enough() bool { return r.Runs() >= MinRunsPerModel }

// SuccessShare is the successful runs among the labelled ones, rounded down.
func (r ModelOutcomeRow) SuccessShare() string {
	if r.Runs() == 0 {
		return ""
	}
	return percent(int64(r.Successful), int64(r.Runs())) + "%"
}

// OutcomesByModel is the month's labelled runs by agent and model, by name. A
// run that called two models, in this month or another, is in no row: nothing
// says which of them its outcome belongs to. A call the gateway refused counts,
// as it does for the "model switch" mark on the same page.
func OutcomesByModel(db *sql.DB, month string) ([]ModelOutcomeRow, error) {
	if has, err := aiCallsTableExists(db); err != nil || !has {
		return nil, err
	}
	runs, over, err := reduceRuns(db, month)
	if err != nil {
		return nil, err
	}
	only, err := oneModelRuns(db, month)
	if err != nil {
		return nil, err
	}
	success, err := connectors.SuccessOutcomes(db)
	if err != nil {
		return nil, err
	}
	good := map[string]bool{}
	for _, s := range success {
		good[s] = true
	}
	table := map[[2]string]*ModelOutcomeRow{}
	sum := adder{over: over}
	for id, r := range runs {
		model, single := only[id]
		kind, label, _ := r.outcome()
		if !single || kind != Labelled {
			continue
		}
		for agent, p := range r.agents {
			if p.calls == 0 {
				continue // a charge alone: the run is counted where its calls were
			}
			t := table[[2]string{agent, model}]
			if t == nil {
				t = &ModelOutcomeRow{Agent: agent, Model: model}
				table[[2]string{agent, model}] = t
			}
			t.count(Labelled, good[label])
			sum.to(&t.Known, p.cost)
			sum.to(&t.All, p.cost)
			sum.to(&t.Estimate, p.estimate)
		}
	}
	if sum.over {
		return nil, ErrTooLarge
	}
	out := make([]ModelOutcomeRow, 0, len(table))
	for _, t := range table {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Agent != out[j].Agent {
			return out[i].Agent < out[j].Agent
		}
		return out[i].Model < out[j].Model
	})
	return out, nil
}

// oneModelRuns is the model of each of the month's runs that used one model
// over all of its rows, in any month. A run that used more is absent.
func oneModelRuns(db *sql.DB, month string) (map[string]string, error) {
	rows, err := db.Query(`SELECT run_id, MIN(model) FROM ai_calls
		WHERE run_id IN (SELECT run_id FROM ai_calls WHERE day LIKE ? AND run_id<>'')
		GROUP BY run_id HAVING MIN(model)=MAX(model)`, month+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var run, model string
		if err := rows.Scan(&run, &model); err != nil {
			return nil, err
		}
		out[run] = model
	}
	return out, rows.Err()
}

// modelRowsUnderShown is how many rows with too few runs the page lists by
// name: a file can name any number of agents and models.
const modelRowsUnderShown = 50

// ModelTable is the rows a page lists, and how many more with too few runs it
// only counts.
func ModelTable(rows []ModelOutcomeRow) (listed []ModelOutcomeRow, more int) {
	under := 0
	for _, r := range rows {
		if !r.Enough() {
			under++
			if under > modelRowsUnderShown {
				more++
				continue
			}
		}
		listed = append(listed, r)
	}
	return listed, more
}
