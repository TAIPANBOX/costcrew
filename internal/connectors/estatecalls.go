package connectors

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"

	"github.com/TAIPANBOX/costcrew/internal/world"
)

// EstateCallsSource is the file identity a seeded gateway export is kept
// under in ai_calls: a name, hashed the way an imported file's bytes are, so
// the row keys have the shape every reader of the table expects and can
// never collide with a real file's.
const EstateCallsSource = "seeded gateway export, meridian estate"

// SharedPlatformProvenance marks the AI desk's shared platform line on the
// days the seeded export covers: it is a cost the platform invoice carries,
// beside the gateway's own rows, not a generated guess beside real ones.
const SharedPlatformProvenance = "platform-invoice"

// SeedEstateCalls writes an estate's gateway export (world.GatewayCalls)
// into ai_calls and derives the open month's AI ledger from it, the same
// way an import of the gateway's FOCUS export does: the generated AI rows
// for those days are replaced by rows derived from the calls, so the AI
// pages, the run grain and the ledger are one record. It runs once, on a
// store whose ai_calls is empty; a store that has imported or seeded calls
// already is left alone, and so is a store with nothing to seed.
//
// The derived ledger is the generated one to the cent per team and
// provider (world.GatewayCalls holds that, and its test measures it), so
// nothing the detector found in the generated estate moves.
func SeedEstateCalls(db *sql.DB, calls []world.Call) (int, error) {
	if len(calls) == 0 {
		return 0, nil
	}
	if err := EnsureFocusSchema(db); err != nil {
		return 0, err
	}
	var have int
	if err := db.QueryRow(`SELECT COUNT(*) FROM ai_calls`).Scan(&have); err != nil {
		return 0, err
	}
	if have > 0 {
		return 0, nil
	}
	sum := sha256.Sum256([]byte(EstateCallsSource))
	sha := hex.EncodeToString(sum[:])

	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	ins, err := tx.Prepare(`INSERT INTO ai_calls
		(file_sha256, row_no, ts, day, team, agent, run_id, parent_run_id,
		 provider, model, tokens_in, tokens_out, billed_microusd, blocked, basis,
		 outcome, tool_calls, invoice_id, key_id, block_reason, identity_reason, door, price_basis,
		 pii_findings)
		VALUES (?,?,?,?,?,?,?,NULL,?,?,?,?,?,?,?,NULL,?,NULL,'',?,'',NULL,?,'')`)
	if err != nil {
		return 0, err
	}
	defer ins.Close()
	days := map[string]bool{}
	for i, c := range calls {
		basis, price, blocked := "settled", PriceBook, 0
		if c.Blocked {
			basis, price, blocked = "blocked", "", 1
		}
		if _, err := ins.Exec(sha, i+1, c.TS, c.Day, nullIfEmpty(c.Team), c.Agent, nullIfEmpty(c.RunID),
			c.Provider, c.Model, c.TokensIn, c.TokensOut, c.Micros, blocked, basis,
			c.ToolCalls, c.BlockReason, price); err != nil {
			return 0, fmt.Errorf("seeding gateway call %d: %w", i+1, err)
		}
		days[c.Day] = true
	}
	for _, d := range sortedDays(days) {
		if _, err := tx.Exec(`DELETE FROM charges WHERE source='ai' AND unit='tokens'
			AND provenance IS NULL AND day=?`, d); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(`UPDATE charges SET provenance=? WHERE source='ai' AND team IS NULL
			AND provenance IS NULL AND day=?`, SharedPlatformProvenance, d); err != nil {
			return 0, err
		}
	}
	if err := deriveCharges(tx, days); err != nil {
		return 0, err
	}
	if err := deriveAttribution(tx, days); err != nil {
		return 0, err
	}
	return len(calls), tx.Commit()
}
