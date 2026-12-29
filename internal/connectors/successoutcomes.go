package connectors

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// SuccessOutcomesInput is the connector input that names which outcomes an
// agent sets count as a success (invariant 121). Every other outcome is a run
// that did not succeed. It is read when a page is rendered, never at import,
// so changing it changes every month the same way.
const SuccessOutcomesInput = "success_outcomes"

// DefaultSuccessOutcome is what counts as a success until the setting says
// otherwise: the default verdryx uses.
const DefaultSuccessOutcome = "case_resolved"

// ErrSuccessOutcomes is a saved setting this console cannot use. A figure that
// depends on it says so, and does not fall back to the default.
var ErrSuccessOutcomes = errors.New("the outcomes that count as a success are not usable")

// SuccessOutcomes is the setting as saved, or the default. It only reads, so
// it answers on a store opened read-only and on one with no connection saved.
func SuccessOutcomes(db *sql.DB) ([]string, error) {
	var has int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='connections'`).Scan(&has); err != nil {
		return nil, err
	}
	cfg := map[string]string{}
	if has > 0 {
		var raw string
		err := db.QueryRow(`SELECT COALESCE(config,'') FROM connections WHERE id='tokenfuse-focus'`).Scan(&raw)
		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}
		for _, line := range strings.Split(raw, "\n") {
			if k, v, ok := strings.Cut(line, "="); ok {
				cfg[k] = v
			}
		}
	}
	out, err := settingList(cfg, SuccessOutcomesInput, []string{DefaultSuccessOutcome})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSuccessOutcomes, err)
	}
	return out, nil
}
