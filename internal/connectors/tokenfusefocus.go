package connectors

// The tokenfuse-focus reader: a folder of FOCUS 1.2-style CSV files as
// `tokenfuse focus-export` writes them, with the gateway's own extension
// columns (an agent id and a run id on every row) that let this console
// attribute AI spend to an agent rather than only a team.
//
// This is the first reader the registry has ever held, so it is also the
// shape the cloud FOCUS readers (AWS, Azure, GCP) will reuse: stream the
// file, never hold the whole thing in memory, refuse a bad row by name
// rather than a bad file by silence, and never mix a generated estate with
// real money without being told to.

import (
	"compress/gzip"
	"crypto/sha256"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/estate"
	"github.com/TAIPANBOX/costcrew/internal/money"
	"github.com/TAIPANBOX/costcrew/internal/plainname"
)

// ------------------------------------------------------------------ schema

// focusSchema is the additive part of section 3 this package owns.
// charges.provenance belongs to internal/estate, which defines charges; this
// table is specific to what a FOCUS-shaped reader needs to keep, and no
// other package reads it today.
//
// billed_microusd, not billed_cents: an LLM call routinely costs a few
// tenths of a cent (this fixture's own haiku calls are $0.0035 each), and a
// PER-CALL column in cents rounds every one of them to zero before they ever
// have a chance to add up -- ten of them are three and a half cents, not
// nothing. Micro-dollars (1e-6, the unit TokenFuse's own trace already uses)
// keep each call's own amount exact; charges.billed_cents, the daily total,
// is still cents, rounded once from the SUM of a day's micros in
// deriveCharges, never per call. See money.Micros for the type and why the
// rounding lives there and nowhere else.
const focusSchema = `
CREATE TABLE IF NOT EXISTS ai_calls(
  file_sha256 TEXT NOT NULL, row_no INTEGER NOT NULL,
  ts TEXT NOT NULL, day TEXT NOT NULL,
  team TEXT, agent TEXT NOT NULL, run_id TEXT, parent_run_id TEXT,
  provider TEXT, model TEXT NOT NULL,
  tokens_in INTEGER NOT NULL, tokens_out INTEGER NOT NULL,
  billed_microusd INTEGER NOT NULL,
  blocked INTEGER NOT NULL, basis TEXT NOT NULL,
  outcome TEXT, tool_calls INTEGER,
  invoice_id TEXT,          -- NULL unless the file's own header carried InvoiceId (C2-SPEC.md section 2)
  PRIMARY KEY (file_sha256, row_no));
CREATE INDEX IF NOT EXISTS ai_calls_day ON ai_calls(day, team, model);
CREATE INDEX IF NOT EXISTS ai_calls_agent ON ai_calls(agent, day);
`

// CommitmentSchema is the FOCUS 1.2 CommitmentDiscount* columns and
// ChargeCategory=Purchase rows kept when a file carries them (C4-SPEC.md
// section 2): one row per CommitmentDiscountId, upserted, never one row per
// day -- a re-import of the same commitment's later Purchase rows converges
// on that commitment's current state rather than duplicating it.
//
// Exported so internal/finops (coverage, utilisation, the expiry calendar,
// break-even) can ensure the table exists before it queries it, the same
// defensive db.Exec(Schema) pattern connectors.go's own Load/Save/Test
// already use for the connections table, without pulling in this whole
// package's Reader machinery.
//
// source is always "ai" today: this reader is TokenFuse's own FOCUS export,
// and every charges row it derives is source='ai' too (deriveCharges,
// below). The cloud FOCUS readers (cloudfocus.go, costcrew#98) do not write
// this table: a Purchase row there is money on the bill, not coverage. date_end
// is read from the row's own ChargePeriodEnd -- not required, not read
// anywhere else in this file today -- rather than a seventh CommitmentDiscount*
// column FOCUS 1.2 does not define: a Purchase row's own charge period is a
// reasonable stand-in for the commitment's active window when one row
// covers a commitment's whole term, and a later row for the same id simply
// moves date_end forward on upsert. @claude 2026-09-03.
const CommitmentSchema = `
CREATE TABLE IF NOT EXISTS commitments(
  id TEXT NOT NULL PRIMARY KEY,
  kind TEXT NOT NULL,
  status TEXT NOT NULL,
  quantity REAL NOT NULL,
  unit TEXT,
  source TEXT NOT NULL,
  date_start TEXT NOT NULL,
  date_end TEXT NOT NULL,
  monthly_cents INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS commitments_source ON commitments(source);
`

// EnsureFocusSchema is invariant 11's discipline applied to this reader:
// every startup step is a migration and every one runs on every start, so a
// store from before this step gets the provenance column and ai_calls table
// without anybody asking for it, and running it again changes nothing.
//
// Called from cmd/costcrew/main.go on every start, unconditionally, not only
// when this connector is imported: the AI page and the KPI library have to
// read charges.provenance and ai_calls on every render, whether or not
// anybody has ever pointed this reader at a folder, and a query against a
// column or table that does not exist yet fails rather than reading as
// "nothing here". It also runs from the reader itself, so a test store that
// only ever calls Import or Test still gets it.
//
// estate.SeedSchema runs first so a bare store (nothing has called
// estate.Seed yet, which is every test store in this package) has a charges
// table to alter in the first place; on an installation where Seed already
// ran, CREATE TABLE IF NOT EXISTS repeats harmlessly.
func EnsureFocusSchema(db *sql.DB) error {
	if _, err := db.Exec(estate.SeedSchema); err != nil {
		return fmt.Errorf("ensuring the estate schema exists: %w", err)
	}
	if err := estate.EnsureDriverColumns(db); err != nil {
		return fmt.Errorf("ensuring the drivers columns: %w", err)
	}
	if _, err := db.Exec(`ALTER TABLE charges ADD COLUMN provenance TEXT`); err != nil &&
		!strings.Contains(err.Error(), "duplicate column name") {
		return fmt.Errorf("adding charges.provenance: %w", err)
	}
	// C2-SPEC.md section 2's own column. Both charges and ai_calls carry it
	// as an ALTER here, the same "add to the source schema AND keep an idempotent
	// ALTER for an installation that predates it" convention charges.provenance
	// above already holds: estate.SeedSchema's own charges CREATE TABLE gained
	// invoice_id for every store built from scratch after this change, and this
	// is what retrofits a store built before it.
	if _, err := db.Exec(`ALTER TABLE charges ADD COLUMN invoice_id TEXT`); err != nil &&
		!strings.Contains(err.Error(), "duplicate column name") {
		return fmt.Errorf("adding charges.invoice_id: %w", err)
	}
	if _, err := db.Exec(focusSchema); err != nil {
		return fmt.Errorf("creating ai_calls: %w", err)
	}
	if _, err := db.Exec(`ALTER TABLE ai_calls ADD COLUMN invoice_id TEXT`); err != nil &&
		!strings.Contains(err.Error(), "duplicate column name") {
		return fmt.Errorf("adding ai_calls.invoice_id: %w", err)
	}
	// TokenFuse 1.7.0's two appended columns (its invariant 81). NULL on a
	// row whose file's header did not carry the column, "" or the value on a
	// row whose did: that difference is how a row says which export wrote it,
	// and the supersede rule below and the /ai page's note read it.
	// TokenFuse 1.8.0 appended a third, x_identity_reason (its invariant 87),
	// stored the same way: NULL when the file's header did not carry it.
	// door is which configured folder a row was read from (invariant 102):
	// NULL for a row imported before the column, read as the main folder's.
	// price_basis is TokenFuse's x_price_basis (invariant 103): which price a
	// call was settled at, the price book's or the gateway's fallback rate.
	// pii_findings is its x_pii_findings, the kinds and counts of personal
	// data the gateway's scanner found and let through, never the values.
	for _, c := range []string{"key_id", "block_reason", "identity_reason", "door", "price_basis", "pii_findings"} {
		if _, err := db.Exec(`ALTER TABLE ai_calls ADD COLUMN ` + c + ` TEXT`); err != nil &&
			!strings.Contains(err.Error(), "duplicate column name") {
			return fmt.Errorf("adding ai_calls.%s: %w", c, err)
		}
	}
	// Invariant 119. The step, the cache and reasoning counts and TokenFuse
	// 1.38.0's six columns, each NULL when the export did not carry it or left
	// the cell empty: unknown, never zero. The two words keep the older
	// columns' rule instead, "" for a header that has the column and a cell
	// that is empty. The *_est counts are the gateway's estimate from
	// characters and are never added to tokens_in. The five *_microusd are a
	// call's money by token kind, which only the gateway's --spec 1.5 file
	// carries (invariant 120) and no page reads yet. They mirror the counts:
	// cache_write_microusd is every cache write, as cache_write_tokens is, and
	// cache_write_1h_microusd is the one-hour part of it. So a call's money is
	// in + cache_read + cache_write + out, and the hour is never a fifth term.
	for _, c := range []string{"step INTEGER", "cache_read_tokens INTEGER", "cache_write_tokens INTEGER",
		"cache_write_1h_tokens INTEGER", "reasoning_tokens INTEGER", "reasoning_basis TEXT",
		"cost_only INTEGER", "price_mode TEXT", "tool_result_tokens_est INTEGER",
		"tool_result_new_tokens_est INTEGER", "tool_result_count INTEGER", "in_microusd INTEGER",
		"cache_read_microusd INTEGER", "cache_write_microusd INTEGER",
		"cache_write_1h_microusd INTEGER", "out_microusd INTEGER",
		// Invariant 120: x_cost_source, NULL on every row of a default export.
		"cost_source TEXT"} {
		if _, err := db.Exec(`ALTER TABLE ai_calls ADD COLUMN ` + c); err != nil &&
			!strings.Contains(err.Error(), "duplicate column name") {
			return fmt.Errorf("adding ai_calls.%s: %w", c, err)
		}
	}
	// Here and not in focusSchema: on a store from before this step the
	// columns it is over exist only from the line above.
	if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS ai_calls_run ON ai_calls(run_id, step)`); err != nil {
		return fmt.Errorf("indexing ai_calls by run and step: %w", err)
	}
	// call_key is one call's identity across two exports of the same trace,
	// computed by SQLite from the row itself so there is one formula, never a
	// Go copy and a SQL copy that can drift (see callKeySQL).
	if _, err := db.Exec(`ALTER TABLE ai_calls ADD COLUMN call_key TEXT GENERATED ALWAYS AS (` +
		callKeySQL + `) VIRTUAL`); err != nil &&
		!strings.Contains(err.Error(), "duplicate column name") {
		return fmt.Errorf("adding ai_calls.call_key: %w", err)
	}
	if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS ai_calls_call_key ON ai_calls(call_key)`); err != nil {
		return fmt.Errorf("indexing ai_calls.call_key: %w", err)
	}
	if _, err := db.Exec(CommitmentSchema); err != nil {
		return fmt.Errorf("creating commitments: %w", err)
	}
	return ensureCloudFocusSchema(db)
}

// callKeySQL is the identity of one call that two exports of the same trace
// agree on: the run, the instant the gateway settled it, the model, both token
// counts, the amount and whether it was blocked. ai_calls is keyed by the
// file's hash and row number, so before this a second export of the same calls
// (a new file, a new hash) was a second copy of every one of them.
//
// The agent is deliberately NOT in it. TokenFuse 1.7.0 moved exactly that
// field: a call refused for identity was exported under the agent id it
// claimed (its victim) and is now exported under key:<key_id>. With the agent
// in the identity, the old row and the new row would be two calls and the
// victim would keep its refusals for ever. Two genuinely different calls with
// every one of these equal (same run, same millisecond, same model, same
// tokens, same amount) inside ONE export stay two rows, because rows are only
// ever superseded by another file's rows, never by their own file's.
const callKeySQL = `COALESCE(run_id,'') || '|' || ts || '|' || model || '|' || tokens_in || '|' || ` +
	`tokens_out || '|' || billed_microusd || '|' || blocked`

// ---------------------------------------------------------------- catalogue

// requiredFocusColumns must all be present, by name, order irrelevant. A
// file missing one is refused whole; nothing from it is written.
var requiredFocusColumns = []string{
	"BilledCost", "BillingCurrency", "ChargePeriodStart", "ProviderName",
	"ServiceName", "ResourceId", "SubAccountId", "x_agent_id", "x_run_id",
	"x_model", "x_tokens_in", "x_tokens_out", "x_blocked", "x_cost_basis",
}

// generatedTables is what reading internal/history and cmd/costcrew/main.go
// found seeded from the generated world, minus what stays: the roster,
// accounts and connections are somebody's own work (an agent a person hired,
// a connector's own saved settings) and a switch to real money must not
// erase them. charges is handled separately, scoped to its generated rows
// only (provenance IS NULL), because after this step it can also hold real
// ones this reader wrote, and those must survive.
var generatedTables = []string{
	"drivers", "attribution", "anomalies", "tasks", "artifacts",
	"sprints", "forecasts", "chargeback",
}

const replaceGeneratedRefusal = "this store still holds the generated estate (rows in charges " +
	"with no provenance). -replace-generated removes it FIRST, in one transaction: the " +
	"generated charges, drivers, attribution, and the seeded anomalies, tasks, artifacts, " +
	"sprints, forecasts and chargeback rows. The roster, accounts and connections are not " +
	"touched. Pass it once, when real data is ready to replace the fixture"

// tokenFuseFocusReader is registered in the readers map literal in
// connectors.go under "tokenfuse-focus".
func tokenFuseFocusReader(db *sql.DB, cfg map[string]string, opt ImportOptions) (string, error) {
	sum, err := readTokenFuseFocus(db, cfg, opt)
	if err != nil {
		return "", err
	}
	return sum.Sentence(opt.DryRun), nil
}

// TokenFuseLoad is what LoadTokenFuseFocus read, as numbers: the figures the
// tokenfuse-focus connector's own sentence states, for a caller that has to
// decide on them rather than print them.
type TokenFuseLoad struct {
	// Sentence is the connector's own sentence, word for word.
	Sentence  string
	FilesRead int
	// Calls is the rows ai_calls holds for the files read, a call that sat in
	// two exports counted once (invariant 89), and a charge with no call of
	// its own (invariant 119) a row like any other.
	Calls int
	// RefusedRows is every row refused, counted whole; FilesNotRead every
	// file refused whole and every entry passed over as a link or not a
	// regular file.
	RefusedRows  int
	FilesNotRead int
	// Unfiled is the gateway's refusals that name no agent and no key, which
	// are not imported (errUnfiledRefusal).
	Unfiled    int
	Superseded int
	// CommitmentRows is ChargeCategory=Purchase rows, which go to commitments
	// and never to ai_calls.
	CommitmentRows int
}

// LoadTokenFuseFocus reads a folder of TokenFuse FOCUS exports into db with
// the tokenfuse-focus connector's own reader, exactly as Import does: the same
// columns, the same refusals, the same bounds, the same supersede of a call
// exported twice, the same exact micros. It exists for costcrew-cloudability,
// which builds a Cloudability drop from what this reader keeps and must not
// carry a second parser of the same export beside it. db is the caller's own
// store; the generated-estate refusal applies to it as to any other.
func LoadTokenFuseFocus(db *sql.DB, dir string) (TokenFuseLoad, error) {
	sum, err := readTokenFuseFocus(db, map[string]string{"path": dir}, ImportOptions{})
	if err != nil {
		return TokenFuseLoad{}, err
	}
	unfiled := 0
	for _, n := range sum.Unfiled {
		unfiled += n
	}
	return TokenFuseLoad{
		Sentence:  sum.Sentence(false),
		FilesRead: sum.FilesRead, Calls: sum.RowsAccepted,
		RefusedRows: sum.RefusedRows, FilesNotRead: len(sum.FileRefusals),
		Unfiled: unfiled, Superseded: sum.Superseded, CommitmentRows: sum.CommitmentRows,
	}, nil
}

// readTokenFuseFocus is the reader itself, returning its summary rather than
// its sentence so LoadTokenFuseFocus can hand the figures on.
func readTokenFuseFocus(db *sql.DB, cfg map[string]string, opt ImportOptions) (*focusSummary, error) {
	if err := EnsureFocusSchema(db); err != nil {
		return nil, err
	}
	path := strings.TrimSpace(cfg["path"])
	if path == "" {
		return nil, fmt.Errorf("no folder is configured; set the path and save before importing")
	}
	files, skipped, err := gatewayFolder(path)
	if err != nil {
		return nil, err
	}
	var emptyFolders []string
	if len(files) == 0 {
		emptyFolders = append(emptyFolders, path)
	}
	// A second gateway door (invariant 102): the OpenAI-wire gateway writes
	// its own trace and its own export, and the export does not say which door
	// a call came through, so the folder it was read from does.
	doorOf := map[string]string{}
	for _, f := range files {
		doorOf[f] = DoorMain
	}
	twoDoors := false
	// Each further door is its own gateway with its own folder (invariants 102
	// and 115). A folder read as two doors would name every call twice, so
	// every pair of configured folders is compared, the main one included.
	seen := []struct{ label, dir string }{{"main", path}}
	configured := map[string]bool{}
	for _, d := range extraDoors {
		dir := strings.TrimSpace(cfg[d.input])
		if dir == "" {
			continue
		}
		for _, s := range seen {
			if sameFolder(s.dir, dir) {
				return nil, fmt.Errorf("the %s door's folder is the %s folder (%s); each door "+
					"writes its own export, and one folder read as both would name every call twice", d.label, s.label, dir)
			}
		}
		seen = append(seen, struct{ label, dir string }{d.label, dir})
		configured[d.door] = true
		more, moreSkipped, err := gatewayFolder(dir)
		if err != nil {
			return nil, fmt.Errorf("the %s door's folder: %w", d.label, err)
		}
		if len(more) == 0 {
			emptyFolders = append(emptyFolders, dir)
		}
		for _, f := range more {
			doorOf[f] = d.door
		}
		files = append(files, more...)
		skipped = append(skipped, moreSkipped...)
		twoDoors = true
	}

	// Nothing to read anywhere: say so and stop, before the generated-estate
	// refusal, which would otherwise blame the estate for an empty folder.
	if len(files) == 0 {
		sum := newFocusSummary()
		sum.EmptyFolders = emptyFolders
		for _, name := range skipped {
			sum.FileRefusals = append(sum.FileRefusals, skippedNote(name))
		}
		return sum, nil
	}

	// Refusal 1: a generated estate is not mixed with real money. Checked
	// before anything is read, and before the transaction that would do the
	// wiping is even opened, so Test (DryRun) never has to care about it -
	// it never writes regardless.
	var wipe bool
	if !opt.DryRun {
		mixed, err := hasGeneratedCharges(db)
		if err != nil {
			return nil, err
		}
		if mixed && !opt.ReplaceGenerated {
			return nil, errors.New(replaceGeneratedRefusal)
		}
		wipe = mixed
	}

	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	// Rolled back unless explicitly committed below. For DryRun this is the
	// second guarantee, beside DryRun itself, that nothing it does can
	// persist: even a bug that tried to write would be undone here.
	defer tx.Rollback()

	var ins *sql.Stmt
	if !opt.DryRun {
		ins, err = tx.Prepare(`INSERT INTO ai_calls
			(file_sha256, row_no, ts, day, team, agent, run_id, parent_run_id,
			 provider, model, tokens_in, tokens_out, billed_microusd, blocked, basis,
			 outcome, tool_calls, invoice_id, key_id, block_reason, identity_reason, door, price_basis,
			 pii_findings, step, cache_read_tokens, cache_write_tokens, cache_write_1h_tokens,
			 reasoning_tokens, reasoning_basis, cost_only, price_mode, tool_result_tokens_est,
			 tool_result_new_tokens_est, tool_result_count, in_microusd, cache_read_microusd,
			 cache_write_microusd, cache_write_1h_microusd, out_microusd, cost_source)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
			ON CONFLICT(file_sha256, row_no) DO UPDATE SET
			  ts=excluded.ts, day=excluded.day, team=excluded.team, agent=excluded.agent,
			  run_id=excluded.run_id, parent_run_id=excluded.parent_run_id,
			  provider=excluded.provider, model=excluded.model,
			  tokens_in=excluded.tokens_in, tokens_out=excluded.tokens_out,
			  billed_microusd=excluded.billed_microusd, blocked=excluded.blocked, basis=excluded.basis,
			  outcome=excluded.outcome, tool_calls=excluded.tool_calls, invoice_id=excluded.invoice_id,
			  key_id=excluded.key_id, block_reason=excluded.block_reason,
			  identity_reason=excluded.identity_reason, door=excluded.door,
			  price_basis=excluded.price_basis, pii_findings=excluded.pii_findings,
			  step=excluded.step, cache_read_tokens=excluded.cache_read_tokens,
			  cache_write_tokens=excluded.cache_write_tokens,
			  cache_write_1h_tokens=excluded.cache_write_1h_tokens,
			  reasoning_tokens=excluded.reasoning_tokens, reasoning_basis=excluded.reasoning_basis,
			  cost_only=excluded.cost_only, price_mode=excluded.price_mode,
			  tool_result_tokens_est=excluded.tool_result_tokens_est,
			  tool_result_new_tokens_est=excluded.tool_result_new_tokens_est,
			  tool_result_count=excluded.tool_result_count,
			  in_microusd=excluded.in_microusd, cache_read_microusd=excluded.cache_read_microusd,
			  cache_write_microusd=excluded.cache_write_microusd,
			  cache_write_1h_microusd=excluded.cache_write_1h_microusd,
			  out_microusd=excluded.out_microusd, cost_source=excluded.cost_source`)
		if err != nil {
			return nil, err
		}
		defer ins.Close()
	}

	var cins *sql.Stmt
	if !opt.DryRun {
		cins, err = tx.Prepare(`INSERT INTO commitments
			(id, kind, status, quantity, unit, source, date_start, date_end, monthly_cents)
			VALUES (?,?,?,?,?,?,?,?,?)
			ON CONFLICT(id) DO UPDATE SET
			  kind=excluded.kind, status=excluded.status, quantity=excluded.quantity,
			  unit=excluded.unit, source=excluded.source, date_start=excluded.date_start,
			  date_end=excluded.date_end, monthly_cents=excluded.monthly_cents`)
		if err != nil {
			return nil, err
		}
		defer cins.Close()
	}

	sum := newFocusSummary()
	sum.twoDoors = twoDoors
	sum.configured = configured
	sum.EmptyFolders = emptyFolders
	for _, name := range skipped {
		sum.FileRefusals = append(sum.FileRefusals, skippedNote(name))
	}
	daysTouched := map[string]bool{}
	var processed []string // the hashes of the files this import kept
	supersededCalls := map[string]bool{}
	for i, f := range files {
		// A SAVEPOINT per file, not just a Go-level skip: without it, a file
		// that fails PART WAY through (a truncated gzip after one good row)
		// would leave that row's already-executed INSERT sitting in the
		// transaction even though the file is reported as refused. "the
		// good one is imported, the bad one named" means a named file
		// contributes NOTHING, not "whatever it got through before it
		// broke." Buffering the file's rows in Go instead, to decide after
		// the fact, would reintroduce exactly the whole-file-in-memory
		// problem the streaming read exists to avoid.
		sp := fmt.Sprintf("focus_file_%d", i)
		if !opt.DryRun {
			if _, err := tx.Exec("SAVEPOINT " + sp); err != nil {
				return nil, err
			}
		}
		local, ferr := processFocusFile(f, doorOf[f], sum.refused, ins, cins)
		if ferr != nil {
			sum.FileRefusals = append(sum.FileRefusals,
				fmt.Sprintf("%s: %v", filepath.Base(f), ferr))
			if !opt.DryRun {
				if _, err := tx.Exec("ROLLBACK TO " + sp); err != nil {
					return nil, err
				}
			}
			continue
		}
		sum.FilesRead++
		sum.merge(local)
		for d := range local.Days {
			daysTouched[d] = true
		}
		if !opt.DryRun {
			keys, days, err := supersede(tx, local.sha, local.generation, local.door)
			if err != nil {
				return nil, fmt.Errorf("%s: replacing an earlier export of the same calls: %w",
					filepath.Base(f), err)
			}
			for _, k := range keys {
				supersededCalls[k] = true
			}
			for _, d := range days {
				daysTouched[d] = true
			}
			processed = append(processed, local.sha)
			if _, err := tx.Exec("RELEASE " + sp); err != nil {
				return nil, err
			}
		}
	}
	sum.Superseded = len(supersededCalls)
	if sum.Superseded > 0 {
		// A charge that sat in two exports is kept once like a call, and the
		// sentence counts calls. Asked of the copies kept: the older copy may
		// come from an export that could not say it was a charge.
		charges, err := chargeKeys(tx, processed)
		if err != nil {
			return nil, err
		}
		for _, k := range charges {
			if supersededCalls[k] {
				sum.Superseded--
			}
		}
		// The per-file figures above count every file as read; once a call
		// sat in two of them, the store keeps it once, and the sentence says
		// what the store now holds for these files rather than adding the
		// same call up twice.
		if err := sum.recount(tx, processed); err != nil {
			return nil, err
		}
	}

	// The launcher's (or the person's) yes to replacing the generated estate
	// is spent only on real money: the estate goes once at least one call this
	// import kept is spend the daily ledger will carry. An export of blocked or
	// fallback-priced calls only lands those calls and leaves the estate, since
	// wiping it left charges empty, the next start seeded the estate again and
	// the next import wiped it again.
	wiped := false
	if wipe {
		spend, err := hasSpend(tx)
		if err != nil {
			return nil, err
		}
		// A commitment purchase is real money too, though it lands in
		// commitments and not in charges.
		if spend || sum.CommitmentRows > 0 {
			if err := replaceGeneratedEstate(tx); err != nil {
				return nil, err
			}
			wiped = true
		} else {
			sum.KeptGenerated = true
		}
	}

	if !opt.DryRun {
		if err := deriveCharges(tx, daysTouched); err != nil {
			return nil, err
		}
		if err := deriveAttribution(tx, daysTouched); err != nil {
			return nil, err
		}
		if wiped && opt.Rec != nil {
			// "info", never "": the shared envelope's severity is a closed
			// enum and the stack emitter refuses a value outside it. This
			// line passed "" from the day it was written, and every test
			// handed it the hash chain, which writes an empty severity
			// without complaint; on a console teed onto the bus the emit
			// failed, this function returned the refusal, and the deferred
			// rollback undid the whole import (costcrew#66, measured on the
			// appliance 2026-09-17: a real FOCUS export could not land). A
			// fixture being retired because real rows arrived is information,
			// not a warning.
			if err := opt.Rec.Emit("generated_estate_replaced", opt.Actor, "info", map[string]any{
				"connector": "tokenfuse-focus",
				"tables":    "charges (provenance IS NULL)," + strings.Join(generatedTables, ","),
			}, nil); err != nil {
				return nil, fmt.Errorf("journaling the generated estate's replacement: %w", err)
			}
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
	}

	return sum, nil
}

// hasSpend is whether ai_calls holds a call the daily ledger carries as
// spend: admitted, and priced from the book. Asked of the whole table, not of
// this import's files: while the generated estate is still there no real
// spend has ever landed, so any such row is this import's, and the question
// needs no list of files the size of the folder.
func hasSpend(tx *sql.Tx) (bool, error) {
	var ok bool
	err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM ai_calls WHERE blocked=0 AND NOT ` +
		FallbackPricedSQL + `)`).Scan(&ok)
	return ok, err
}

func hasGeneratedCharges(db *sql.DB) (bool, error) {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM charges WHERE provenance IS NULL`).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// replaceGeneratedEstate removes exactly what Seed and history.Seed put
// there. Called only once refusal 1 has already required either the flag or
// an empty store, so this never runs silently.
func replaceGeneratedEstate(tx *sql.Tx) error {
	if _, err := tx.Exec(`DELETE FROM charges WHERE provenance IS NULL`); err != nil {
		return fmt.Errorf("removing the generated charges: %w", err)
	}
	for _, t := range generatedTables {
		if _, err := tx.Exec("DELETE FROM " + t); err != nil &&
			!strings.Contains(err.Error(), "no such table") {
			return fmt.Errorf("emptying %s: %w", t, err)
		}
	}
	return nil
}

// xUnitMaxBytes bounds x_unit, the same 128 bytes a unit name is held to
// wherever a rule names one: a gateway's unit is a short slug, and the bound
// exists so a hostile file cannot write a name that fills a statement.
const xUnitMaxBytes = plainname.UnitMaxBytes

// focusRefusalsShown is how many refused rows the sentence names; the count
// of refused rows is always whole.
const focusRefusalsShown = 20

// plainUnitName is the rule x_unit is held to, and it is the rule a unit name
// is held to wherever this console prints one: x_unit becomes charges.team,
// which /chargeback and /allocation list and link, a CSV a spreadsheet opens
// carries, and a statement a team reads names. So it is at most xUnitMaxBytes,
// valid text, free of control, format (zero-width, text direction) and
// line-separating characters, and does not begin with a character a
// spreadsheet reads as a formula (plainname.Check, the same rule
// crew.ParseUnitTarget holds a unit rule to). Empty is allowed: a row with no unit is a
// row nobody attributed, which charges records as NULL. The value arrives
// already trimmed, so padding is not a question here.
//
// It answers with the reason, and the row is refused with it, by name, the
// way every other field of this reader is.
func plainUnitName(s string) string {
	if s == "" {
		return ""
	}
	return plainname.Check("x_unit", s, xUnitMaxBytes)
}

// -------------------------------------------------------------- the folder

// focusFolder lists the *.csv and *.csv.gz files in dir that are regular
// files, and names the ones it passed over for being something else.
//
// A symbolic link is never followed and a file that is not a regular one (a
// FIFO, a device) is never opened. The folder is configured by an operator,
// but what is in it is whatever the export job, or anybody who can write
// there, put in it: a link to another user's file reads that file into the
// estate, one to /dev/zero is read forever, a FIFO blocks the import. os.ReadDir
// reports the entry's own type without following it, which is what is
// checked; the cloud readers apply the same rule to the folders they walk.
func focusFolder(dir string) (files, skipped []string, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("reading %s: %w", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		lower := strings.ToLower(e.Name())
		if !strings.HasSuffix(lower, ".csv") && !strings.HasSuffix(lower, ".csv.gz") {
			continue
		}
		if !e.Type().IsRegular() {
			skipped = append(skipped, e.Name())
			continue
		}
		files = append(files, filepath.Join(dir, e.Name()))
	}
	// Sorted, not directory order: invariant 7 holds for this console's own
	// data and a folder read in whatever order the filesystem happens to
	// return is the same failure wearing a different hat.
	sort.Strings(files)
	sort.Strings(skipped)
	return files, skipped, nil
}

// processFocusFile reads one file start to finish with csv.Reader, one
// record at a time, and never io.ReadAll or os.ReadFile on it: the 200 MB
// hostile case exists to prove that this stays true under load rather than
// only in the small fixture.
//
// It returns its OWN summary rather than writing into a shared one: the
// caller only merges it, and only keeps whatever rows this file's ins.Exec
// calls already made, when this returns a nil error. A row-level problem
// (bad currency, bad cost, a ragged record) is recorded in the returned
// summary and the file carries on; a file-level problem (missing column, a
// gzip that will not open, a byte stream the CSV parser cannot make sense
// of) returns an error, and the caller rolls back this file's savepoint so
// nothing it inserted survives either.
func processFocusFile(path, door string, before *refusedCalls, ins, cins *sql.Stmt) (*focusSummary, error) {
	sum := newFocusSummary()
	sum.door = door
	sum.refused.prior = before.prior

	// focusFolder already passed over anything that is not a regular file;
	// this asks again at the moment of reading, because the folder can change
	// between the listing and the open. It narrows that window, it does not
	// close it: a swap between this Lstat and the Open below still lands.
	if fi, err := os.Lstat(path); err != nil {
		return nil, err
	} else if !fi.Mode().IsRegular() {
		return nil, errors.New("a symbolic link or not a regular file, not followed")
	}

	var sha string
	if ins != nil {
		// Only computed when something might be written: Test's dry run has
		// no idempotency key to keep, and hashing is a second full read of
		// whatever the file's size turns out to be.
		s, err := sha256OfFile(path)
		if err != nil {
			return nil, fmt.Errorf("hashing: %w", err)
		}
		sha = s
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var r io.Reader = f
	if strings.HasSuffix(strings.ToLower(path), ".gz") {
		gz, err := gzip.NewReader(f)
		if err != nil {
			return nil, fmt.Errorf("not a valid gzip file: %w", err)
		}
		defer gz.Close()
		r = gz
	}

	cr := csv.NewReader(r)
	// Field-count enforcement OFF: a row with the wrong number of fields is
	// refused BY NAME, one row at a time, rather than aborting the file the
	// way csv.ErrFieldCount would. encoding/csv's own RFC 4180 handling
	// (quoted commas, quoted newlines, doubled quotes) is unaffected either
	// way; this setting only turns off the COUNT check.
	cr.FieldsPerRecord = -1
	// The returned slice's backing array may be reused on the next Read.
	// Safe here because every field is copied into a Go string (via
	// strings.TrimSpace, or stored directly) before the next Read is called;
	// nothing retains the slice itself past one loop iteration.
	cr.ReuseRecord = true

	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("reading the header: %w", err)
	}
	col := map[string]int{}
	for i, h := range header {
		col[h] = i
	}
	sum.sha = sha
	var calls *callWriter
	if ins != nil {
		calls = &callWriter{ins: ins, sha: sha, door: door}
	}
	if isFocus15(col) {
		if err := readFocus15(cr, filepath.Base(path), header, col, sum, calls); err != nil {
			return nil, err
		}
		return sum, nil
	}
	var missing []string
	for _, want := range requiredFocusColumns {
		if _, ok := col[want]; !ok {
			missing = append(missing, want)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required column(s): %s", strings.Join(missing, ", "))
	}
	nCols := len(header)
	// The export's generation, which decides which of two copies of one call
	// is kept (supersede): 0 before TokenFuse 1.7.0, 1 with its x_key_id, 2
	// with 1.8.0's x_identity_reason as well.
	if _, ok := col["x_key_id"]; ok {
		sum.generation++
	}
	if _, ok := col["x_identity_reason"]; ok {
		sum.generation++
	}
	if _, ok := col["x_price_basis"]; ok {
		sum.generation++
	}
	if _, ok := col["x_pii_findings"]; ok {
		sum.generation++
	}
	if _, ok := col["x_reasoning_basis"]; ok {
		sum.generation++
	}
	// The newest step is counted on x_step because the gateway fills it on
	// every row, a refused call's 0 included, and a row without it is refused
	// (parseFocusRow). Any other column of that export can be empty, an empty
	// count is stored as NULL, and a row counted on it would read as older
	// than the file it came from.
	if _, ok := col["x_step"]; ok {
		sum.generation++
	}

	rowNo := 0
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// A byte stream the CSV parser itself cannot make sense of
			// (unterminated quote, truncated gzip mid-stream): the reader's
			// position afterwards cannot be trusted for another Read, so
			// this ends the FILE, named, rather than the row.
			return nil, fmt.Errorf("after row %d: %w", rowNo, err)
		}
		rowNo++

		if len(rec) != nCols {
			sum.refuse(fmt.Sprintf("%s row %d: %d field(s), header has %d",
				filepath.Base(path), rowNo, len(rec), nCols), nil, rowID(rec))
			continue
		}

		// ChargeCategory=Purchase is routed here, never into ai_calls: a
		// commitment purchase is not a model call, and letting it fall
		// through to the usage path would have deriveCharges sum a
		// commitment's own price into the desk's "Usage" total -- mutant
		// (g) in C4-SPEC.md section 4, "count a Purchase row as usage".
		// focusField returns "" for a column this file's header does not
		// have, and "" never equals "Purchase", so a file with none of the
		// six optional columns takes the ai_calls path for every row,
		// unchanged: "absent columns leave the generated fixture's table
		// alone" needs no separate header-presence check.
		if focusField(rec, col, "ChargeCategory") == "Purchase" {
			crow, flagged, err := parseCommitmentRow(rec, col)
			if err != nil {
				sum.refuse(fmt.Sprintf("%s row %d: %v", filepath.Base(path), rowNo, err), refusedCost(rec, col), rowID(rec))
				continue
			}
			sum.acceptCommitment(flagged)
			if cins != nil {
				if _, err := cins.Exec(crow.ID, crow.Kind, crow.Status, crow.Quantity,
					nullIfEmpty(crow.Unit), commitmentSource, crow.Start, crow.End,
					int64(crow.MonthlyCents)); err != nil {
					return nil, fmt.Errorf("row %d: writing to commitments: %w", rowNo, err)
				}
			}
			continue
		}

		row, err := parseFocusRow(rec, col)
		var unfiled errUnfiledRefusal
		if errors.As(err, &unfiled) {
			sum.unfiled(unfiled.reason, callID(rec, col))
			continue
		}
		if err != nil {
			sum.refuse(fmt.Sprintf("%s row %d: %v", filepath.Base(path), rowNo, err), refusedCost(rec, col), callID(rec, col))
			continue
		}
		sum.accept(row)

		if err := calls.write(rowNo, row); err != nil {
			return nil, err
		}
	}
	return sum, nil
}

// callWriter keeps the calls of one file; nil on a dry run, which keeps none.
type callWriter struct {
	ins       *sql.Stmt
	sha, door string
}

func (w *callWriter) write(rowNo int, row focusRow) error {
	if w == nil {
		return nil
	}
	blockedInt := 0
	if row.Blocked {
		blockedInt = 1
	}
	var toolCalls any
	if row.ToolCalls != nil {
		toolCalls = *row.ToolCalls
	}
	if _, err := w.ins.Exec(w.sha, rowNo, row.TS, row.Day, nullIfEmpty(row.Team), row.Agent,
		nullIfEmpty(row.RunID), nullIfEmpty(row.ParentRunID), nullIfEmpty(row.Provider),
		row.Model, row.TokensIn, row.TokensOut, int64(row.BilledMicros), blockedInt,
		row.Basis, nullIfEmpty(row.Outcome), toolCalls, nullIfEmpty(row.InvoiceID),
		row.KeyID, row.BlockReason, row.IdentityReason, w.door, row.PriceBasis, row.PIIFindings,
		row.Step, row.CacheRead, row.CacheWrite, row.CacheWrite1h,
		row.Reasoning, row.ReasoningBasis, row.CostOnly, row.PriceMode,
		row.ToolResultEst, row.ToolResultNewEst, row.ToolResultCount,
		row.InMicros, row.CacheReadMicros, row.CacheWriteMicros, row.CacheWrite1hMicros,
		row.OutMicros, row.CostSource); err != nil {
		return fmt.Errorf("row %d: writing to ai_calls: %w", rowNo, err)
	}
	return nil
}

// refusedCost is the money on a row that was refused, or nil when the row does
// not say it in dollars from 0 up.
func refusedCost(rec []string, col map[string]int) *money.Micros {
	if strings.TrimSpace(focusField(rec, col, "BillingCurrency")) != "USD" {
		return nil
	}
	m, err := money.ParseMicros(focusField(rec, col, "BilledCost"))
	if err != nil || m < 0 {
		return nil
	}
	return &m
}

func sha256OfFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// -------------------------------------------------------------- row shape

// focusField reads one column of one already-aligned record by name, or ""
// when this file's header does not carry that column at all: every optional
// column (x_tool_calls, x_outcome, and now ChargeCategory and the five
// CommitmentDiscount* columns) is read this way, so a file missing them
// takes the same path a file that has never heard of them always has.
func focusField(rec []string, col map[string]int, name string) string {
	i, ok := col[name]
	if !ok || i < 0 || i >= len(rec) {
		return ""
	}
	return rec[i]
}

type focusRow struct {
	TS, Day                      string
	Team, Agent, RunID           string
	ParentRunID, Provider, Model string
	TokensIn, TokensOut          int64
	BilledMicros                 money.Micros
	Blocked                      bool
	Basis, Outcome               string
	ToolCalls                    *int64
	// InvoiceID is empty when the file's own header names no InvoiceId
	// column at all: it is not in requiredFocusColumns, so its absence
	// refuses nothing (C2-SPEC.md section 2, "if the FOCUS InvoiceId
	// column is present in a file; absent otherwise").
	InvoiceID string
	// KeyID and BlockReason are TokenFuse 1.7.0's x_key_id and
	// x_block_reason. nil when the file's header has no such column (an
	// export from before 1.7.0), a pointer to "" or to the value when it
	// has: stored as NULL and as text respectively, so a row says which
	// export wrote it.
	KeyID, BlockReason *string
	// IdentityReason is TokenFuse 1.8.0's x_identity_reason, held the same
	// way: nil when the header has no such column. On a row refused for
	// identity it names the check that refused it; on an admitted row it
	// names the check TOKENFUSE_IDENTITY_STRICT=warn would have refused it
	// on, and that is the only thing that tells such a call from an honest
	// one (invariant 100).
	IdentityReason *string
	// PriceBasis is x_price_basis, held the same way: nil when the header has
	// no such column. "book" is a call settled at the gateway's price book;
	// "fallback" one the book had no price for, settled at the gateway's
	// fallback rate, an estimate (invariant 103).
	PriceBasis *string
	// PIIFindings is x_pii_findings, held the same way: "" when the scanner
	// let nothing through, else kinds and counts, "pii_card=1,pii_email=2",
	// checked by checkPIIFindings and never a value.
	PIIFindings *string

	// Invariant 119. A nil count is one the export did not carry, or carried
	// empty: unknown, never zero. ReasoningBasis and PriceMode are held the way
	// KeyID is, nil only when the header has no such column.
	Step                                           *int64
	CacheRead, CacheWrite, CacheWrite1h, Reasoning *int64
	ReasoningBasis                                 *string
	// CostOnly is x_cost_only, 1 on a row that is a second charge for a call
	// another row already counts (a guardrail's) and 0 on a call.
	CostOnly  *int64
	PriceMode *string
	// The gateway's estimate, from characters, of the tool results inside the
	// input: a part of what the billed counts already hold, never tokens beside
	// them.
	ToolResultEst, ToolResultNewEst, ToolResultCount *int64

	// Invariant 120, from the gateway's 1.5 file only and nil on a row of the
	// default export: where the amount comes from, and the part of it each kind
	// of token took. CacheWriteMicros holds CacheWrite1hMicros.
	CostSource                           *string
	InMicros, CacheReadMicros            *int64
	CacheWriteMicros, CacheWrite1hMicros *int64
	OutMicros                            *int64
}

// IsCall is false for a row that is a charge with no call of its own. An
// export that does not say is read as it always was, a call.
func (r focusRow) IsCall() bool { return r.CostOnly == nil || *r.CostOnly == 0 }

// CallSQL is IsCall as a condition on an ai_calls row, 1 or 0 and never NULL,
// so SUM of it counts calls. Every figure that is a number of calls counts
// with it; every figure that is money takes the row whichever it is
// (invariant 119).
const CallSQL = `(COALESCE(cost_only,0) = 0)`

// CallsSQL is how many calls a group holds: COUNT(*) less the charges that
// have no call of their own.
const CallsSQL = `COALESCE(SUM(` + CallSQL + `),0)`

// FallbackPriced is true when the gateway settled this call at a price other
// than its book's: its amount is the gateway's estimate, not a bill.
func (r focusRow) FallbackPriced() bool {
	return !r.Blocked && r.PriceBasis != nil && *r.PriceBasis != "" &&
		*r.PriceBasis != PriceBook && *r.PriceBasis != PriceKnown
}

// PriceBook is x_price_basis for a call priced from the gateway's price book;
// PriceFallback is the gateway's fallback rate. A word other than these two
// is kept apart from spend the same way a fallback is: it is not the book.
const (
	PriceBook     = "book"
	PriceFallback = "fallback"
	// PriceKnown is the same basis as PriceBook in the word TokenFuse's Cloud
	// wire uses today (cloudsink price_basis: known | fallback).
	PriceKnown = "known"
)

// FallbackPricedSQL is FallbackPriced as a condition on an ai_calls row: an
// admitted call whose export reported a basis other than the book. The daily
// ledger and every spend figure leave such a call out, and the pages show it
// apart; a row whose export did not report a basis is spend, as it always
// was, and the pages say the basis was not reported.
const FallbackPricedSQL = `(blocked = 0 AND COALESCE(price_basis,'') NOT IN ('', '` + PriceBook + `', '` + PriceKnown + `'))`

// Warned is true when the gateway admitted this call although its identity
// check failed. TOKENFUSE_IDENTITY_STRICT=warn records the check's finding on
// every row of such a call and files it, and its spend, under the agent id it
// claimed; enforce records the same finding on the refusal. Only an admitted
// row is a forwarded call (a row the Breaker blocked spent nothing), which is
// also what TokenFuse Cloud counts as identity_warned on a run.
func (r focusRow) Warned() bool {
	return !r.Blocked && r.IdentityReason != nil && *r.IdentityReason != ""
}

// IdentityWarnedSQL is Warned as a condition on an ai_calls row, the one
// formula every page and the packet count forwarded-under-warn calls with.
const IdentityWarnedSQL = `(blocked = 0 AND COALESCE(identity_reason,'') <> '')`

// errUnfiledRefusal is a row the gateway refused that no agent and no key
// can be named for: x_agent_id and ResourceId are both empty and
// x_block_reason says why the gateway blocked it. TokenFuse 1.7.0 files a call
// refused for identity under key:<key_id>, and with client keys off there is
// no key, so both columns are empty by design. It is the gateway's refusal,
// not bad data, and the import says so instead of listing it as a broken row.
type errUnfiledRefusal struct{ reason string }

func (e errUnfiledRefusal) Error() string {
	return "a gateway refusal (" + e.reason + ") filed under no agent and no key"
}

// xKeyIDMaxBytes and xBlockReasonMaxBytes bound the two 1.7.0 columns: a key
// id is a short name an operator gave a credential, a block reason is one of
// the Breaker's wire strings. Each is printed on /ai, so each is held to the
// same printed-name rule a unit is.
const (
	xKeyIDMaxBytes       = 256
	xBlockReasonMaxBytes = 64
	// xIdentityReasonMaxBytes bounds 1.8.0's x_identity_reason, one of the
	// identity check's own words (agent_id_not_allowed and four more), printed
	// on /ai the way a block reason is.
	xIdentityReasonMaxBytes = 64
	// xPriceBasisMaxBytes bounds x_price_basis, a one-word basis.
	xPriceBasisMaxBytes = 32
	// xPIIFindingsMaxBytes bounds x_pii_findings, a short list of kinds and
	// counts.
	xPIIFindingsMaxBytes = 256
	// xReasoningBasisMaxBytes and xPriceModeMaxBytes bound two more one-word
	// columns: "reported" or "estimated", and "standard+resident" and its like.
	xReasoningBasisMaxBytes = 32
	xPriceModeMaxBytes      = 32
)

// checkPIIFindings holds x_pii_findings to the shape TokenFuse writes: kinds
// and counts, "pii_card=1,pii_email=2", each kind a lower-case word and each
// count a whole number from 1, no kind twice. A value that is not that shape
// may carry the personal data the column exists to leave out, so the row is
// refused by name rather than stored.
func checkPIIFindings(v string) error {
	if v == "" {
		return nil
	}
	if len(v) > xPIIFindingsMaxBytes {
		return fmt.Errorf("x_pii_findings is %d bytes, over the %d byte limit", len(v), xPIIFindingsMaxBytes)
	}
	seen := map[string]bool{}
	for _, pair := range strings.Split(v, ",") {
		kind, count, ok := strings.Cut(pair, "=")
		if !ok || !piiKind(kind) || seen[kind] {
			// The value is not quoted: it may be the very data the column
			// exists to leave out.
			return errors.New("x_pii_findings is not kind=count pairs, each kind once (value not shown)")
		}
		seen[kind] = true
		n, err := strconv.ParseInt(count, 10, 32)
		if err != nil || n < 1 || strconv.FormatInt(n, 10) != count {
			return fmt.Errorf("x_pii_findings: the count for %s is not a whole number from 1 (value not shown)", kind)
		}
	}
	return nil
}

// piiKind is a scanner kind: a lower-case letter, then up to 31 lower-case
// letters, digits or underscores.
func piiKind(k string) bool {
	if k == "" || len(k) > 32 || k[0] < 'a' || k[0] > 'z' {
		return false
	}
	for _, c := range k {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}

// PIILetThroughSQL is an admitted call the gateway's scanner found personal
// data in and let through (TOKENFUSE_DLP_PII=shadow), the condition every
// page counts such calls with (invariant 103).
const PIILetThroughSQL = `(blocked = 0 AND COALESCE(pii_findings,'') <> '')`

// optionalPlain reads an optional column that is printed later: nil when the
// header lacks it, the trimmed value otherwise, refused by name when it is
// not plain text.
func optionalPlain(rec []string, col map[string]int, name string, max int) (*string, error) {
	if _, ok := col[name]; !ok {
		return nil, nil
	}
	v := strings.TrimSpace(focusField(rec, col, name))
	if v != "" {
		if reason := plainname.Check(name, v, max); reason != "" {
			return nil, errors.New(reason)
		}
	}
	return &v, nil
}

// optionalCount reads an optional count: nil when the header lacks the column
// or the cell is empty, because the gateway writes an empty cell for what it
// did not measure and a 0 for a measured none.
func optionalCount(rec []string, col map[string]int, name string) (*int64, error) {
	v := strings.TrimSpace(focusField(rec, col, name))
	if v == "" {
		return nil, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return nil, fmt.Errorf("%s %q is not a whole number from 0", name, v)
	}
	return &n, nil
}

// readStepColumns reads the counts and words of invariant 119 into row.
func readStepColumns(row *focusRow, rec []string, col map[string]int) error {
	for _, c := range []struct {
		name string
		to   **int64
	}{
		{"x_step", &row.Step},
		{"x_cache_read_tokens", &row.CacheRead},
		{"x_cache_write_tokens", &row.CacheWrite},
		{"x_cache_write_1h_tokens", &row.CacheWrite1h},
		{"x_reasoning_tokens", &row.Reasoning},
		{"x_tool_result_tokens_est", &row.ToolResultEst},
		{"x_tool_result_new_tokens_est", &row.ToolResultNewEst},
		{"x_tool_result_count", &row.ToolResultCount},
	} {
		n, err := optionalCount(rec, col, c.name)
		if err != nil {
			return err
		}
		*c.to = n
	}
	// The gateway writes a step on every row, so an empty one is a file that
	// is not its export; kept, the row would read as an older export's
	// (exportGenerationSQL) and an older copy could take its place.
	if _, ok := col["x_step"]; ok && row.Step == nil {
		return errors.New("x_step is empty")
	}
	var err error
	if row.ReasoningBasis, err = optionalPlain(rec, col, "x_reasoning_basis", xReasoningBasisMaxBytes); err != nil {
		return err
	}
	if row.PriceMode, err = optionalPlain(rec, col, "x_price_mode", xPriceModeMaxBytes); err != nil {
		return err
	}
	if _, ok := col["x_cost_only"]; ok {
		// Strict, unlike x_blocked: a word read as false would count a charge
		// as a call and say nothing.
		var n int64
		switch v := strings.TrimSpace(focusField(rec, col, "x_cost_only")); {
		case strings.EqualFold(v, "true"):
			n = 1
		case strings.EqualFold(v, "false"):
		default:
			return fmt.Errorf("x_cost_only %q is neither true nor false", v)
		}
		row.CostOnly = &n
	}
	if row.Blocked && !row.IsCall() {
		return errors.New("x_cost_only and x_blocked are both true: a refused call spent nothing, so it has no charge")
	}
	return nil
}

// parseFocusRow validates and converts one already-aligned record (same
// field count as the header) into a focusRow, or names what was wrong.
//
// BilledCost goes through money.ParseMicros, never float64: mutant (b) in
// the testing plan is exactly this line reverted, to a naive float64 parse
// and multiply. A single row's own amount is kept exact in Micros; only
// deriveCharges rounds, once, on a whole day's SUM.
func parseFocusRow(rec []string, col map[string]int) (focusRow, error) {
	field := func(name string) string { return focusField(rec, col, name) }

	currency := strings.TrimSpace(field("BillingCurrency"))
	if currency != "USD" {
		return focusRow{}, fmt.Errorf("currency %q, this reader is USD only", currency)
	}

	costStr := strings.TrimSpace(field("BilledCost"))
	micros, err := money.ParseMicros(costStr)
	if err != nil {
		return focusRow{}, fmt.Errorf("BilledCost %q does not parse as a decimal amount", costStr)
	}
	if micros < 0 {
		return focusRow{}, fmt.Errorf("BilledCost %q is negative", costStr)
	}

	tsStr := strings.TrimSpace(field("ChargePeriodStart"))
	if _, err := time.Parse(time.RFC3339, tsStr); err != nil {
		return focusRow{}, fmt.Errorf("ChargePeriodStart %q does not parse as RFC 3339", tsStr)
	}
	day := tsStr
	if len(day) > 10 {
		day = day[:10]
	}

	keyID, err := optionalPlain(rec, col, "x_key_id", xKeyIDMaxBytes)
	if err != nil {
		return focusRow{}, err
	}
	blockReason, err := optionalPlain(rec, col, "x_block_reason", xBlockReasonMaxBytes)
	if err != nil {
		return focusRow{}, err
	}
	identityReason, err := optionalPlain(rec, col, "x_identity_reason", xIdentityReasonMaxBytes)
	if err != nil {
		return focusRow{}, err
	}
	priceBasis, err := optionalPlain(rec, col, "x_price_basis", xPriceBasisMaxBytes)
	if err != nil {
		return focusRow{}, err
	}
	// Read apart from optionalPlain, whose refusal quotes the value: a value
	// that is not kinds and counts may be the personal data itself, and the
	// refusal is printed on the connector's page.
	var piiFindings *string
	if _, ok := col["x_pii_findings"]; ok {
		v := strings.TrimSpace(field("x_pii_findings"))
		if err := checkPIIFindings(v); err != nil {
			return focusRow{}, err
		}
		piiFindings = &v
	}

	blocked := strings.EqualFold(strings.TrimSpace(field("x_blocked")), "true")

	agent := strings.TrimSpace(field("x_agent_id"))
	if agent == "" {
		agent = strings.TrimSpace(field("ResourceId"))
	}
	if agent == "" {
		if blocked && blockReason != nil && *blockReason != "" {
			return focusRow{}, errUnfiledRefusal{reason: *blockReason}
		}
		return focusRow{}, fmt.Errorf("no agent: x_agent_id and ResourceId are both empty")
	}
	if blocked && micros != 0 {
		return focusRow{}, fmt.Errorf("blocked but BilledCost %q is not zero", costStr)
	}

	tokensIn, err := parseFocusTokens(field("x_tokens_in"), blocked)
	if err != nil {
		return focusRow{}, fmt.Errorf("x_tokens_in %q: %w", field("x_tokens_in"), err)
	}
	tokensOut, err := parseFocusTokens(field("x_tokens_out"), blocked)
	if err != nil {
		return focusRow{}, fmt.Errorf("x_tokens_out %q: %w", field("x_tokens_out"), err)
	}

	var toolCalls *int64
	if s := strings.TrimSpace(field("x_tool_calls")); s != "" {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return focusRow{}, fmt.Errorf("x_tool_calls %q is not an integer", s)
		}
		toolCalls = &n
	}

	unit := strings.TrimSpace(field("x_unit"))
	if reason := plainUnitName(unit); reason != "" {
		return focusRow{}, errors.New(reason)
	}

	row := focusRow{
		TS: tsStr, Day: day,
		Team:        unit,
		Agent:       agent,
		RunID:       strings.TrimSpace(field("x_run_id")),
		ParentRunID: strings.TrimSpace(field("x_parent_run_id")),
		Provider:    strings.TrimSpace(field("ProviderName")),
		Model:       strings.TrimSpace(field("x_model")),
		TokensIn:    tokensIn, TokensOut: tokensOut,
		BilledMicros: micros, Blocked: blocked,
		Basis:     strings.TrimSpace(field("x_cost_basis")),
		Outcome:   strings.TrimSpace(field("x_outcome")),
		ToolCalls: toolCalls,
		InvoiceID: strings.TrimSpace(field("InvoiceId")),
		KeyID:     keyID, BlockReason: blockReason,
		IdentityReason: identityReason,
		PriceBasis:     priceBasis,
		PIIFindings:    piiFindings,
	}
	if err := readStepColumns(&row, rec, col); err != nil {
		return focusRow{}, err
	}
	return row, nil
}

// ------------------------------------------------------------ commitments

// commitmentSource is the desk every commitment row from this reader is
// filed under: the same 'ai' deriveCharges already hardcodes for every
// charges row this reader writes, so a commitment and the desk it covers
// agree with the charges the coverage computation (internal/finops) divides
// it by. See CommitmentSchema's own comment for why.
const commitmentSource = "ai"

// maxCommitmentIDBytes bounds CommitmentDiscountId the same way every other
// fixed-size thing in this console is bounded: a number a hostile row is
// checked against, not a hope. A real commitment id is an ARN or a short
// opaque token, at most a few hundred bytes; this is generous.
const maxCommitmentIDBytes = 4096

// focusCommitmentStatuses is FOCUS 1.2's own two values for
// CommitmentDiscountStatus. A status outside this set is not refused --
// C4-SPEC.md section 4's own hostile case says "kept, flagged" -- because a
// provider's export using a value this reader has not seen yet is a fact
// worth keeping, not a reason to lose the whole row.
var focusCommitmentStatuses = map[string]bool{"Used": true, "Unused": true}

type commitmentRow struct {
	ID, Kind, Status, Unit string
	Quantity               float64
	MonthlyCents           money.Cents
	Start, End             string // "2006-01-02"
}

// parseCommitmentRow validates and converts one ChargeCategory=Purchase
// record into a commitmentRow, or names what was wrong. flagged is true
// when Status is non-empty and outside focusCommitmentStatuses: the row is
// still returned with no error, so the caller keeps it exactly as
// "kept, flagged" asks.
//
// BilledCost goes through money.ParseMicros, never float64, the same
// discipline parseFocusRow's own doc comment holds for the identical
// reason: mutant (a) in C4-SPEC.md section 4 is exactly this line reverted.
func parseCommitmentRow(rec []string, col map[string]int) (row commitmentRow, flagged bool, err error) {
	field := func(name string) string { return focusField(rec, col, name) }

	id := strings.TrimSpace(field("CommitmentDiscountId"))
	if id == "" {
		return commitmentRow{}, false, fmt.Errorf(
			"ChargeCategory is Purchase but CommitmentDiscountId is empty")
	}
	if len(id) > maxCommitmentIDBytes {
		return commitmentRow{}, false, fmt.Errorf(
			"CommitmentDiscountId is %d bytes, over the %d byte limit", len(id), maxCommitmentIDBytes)
	}

	currency := strings.TrimSpace(field("BillingCurrency"))
	if currency != "USD" {
		return commitmentRow{}, false, fmt.Errorf("currency %q, this reader is USD only", currency)
	}
	costStr := strings.TrimSpace(field("BilledCost"))
	micros, err := money.ParseMicros(costStr)
	if err != nil {
		return commitmentRow{}, false, fmt.Errorf("BilledCost %q does not parse as a decimal amount", costStr)
	}
	if micros < 0 {
		return commitmentRow{}, false, fmt.Errorf("BilledCost %q is negative", costStr)
	}

	startStr := strings.TrimSpace(field("ChargePeriodStart"))
	if _, err := time.Parse(time.RFC3339, startStr); err != nil {
		return commitmentRow{}, false, fmt.Errorf("ChargePeriodStart %q does not parse as RFC 3339", startStr)
	}
	endStr := strings.TrimSpace(field("ChargePeriodEnd"))
	if endStr == "" {
		endStr = startStr // no term given: this row alone is its own window
	}
	if _, err := time.Parse(time.RFC3339, endStr); err != nil {
		return commitmentRow{}, false, fmt.Errorf("ChargePeriodEnd %q does not parse as RFC 3339", endStr)
	}

	qtyStr := strings.TrimSpace(field("CommitmentDiscountQuantity"))
	qty, err := strconv.ParseFloat(qtyStr, 64)
	if err != nil {
		return commitmentRow{}, false, fmt.Errorf("CommitmentDiscountQuantity %q is not a number", qtyStr)
	}
	if qty < 0 {
		return commitmentRow{}, false, fmt.Errorf("CommitmentDiscountQuantity %q is negative", qtyStr)
	}

	status := strings.TrimSpace(field("CommitmentDiscountStatus"))
	flagged = status != "" && !focusCommitmentStatuses[status]

	return commitmentRow{
		ID:           id,
		Kind:         strings.TrimSpace(field("CommitmentDiscountType")),
		Status:       status,
		Unit:         strings.TrimSpace(field("CommitmentDiscountUnit")),
		Quantity:     qty,
		MonthlyCents: micros.Cents(),
		Start:        dateOf(startStr), End: dateOf(endStr),
	}, flagged, nil
}

// dateOf is an RFC 3339 timestamp's own date, the same slicing
// parseFocusRow's own Day field uses.
func dateOf(ts string) string {
	if len(ts) > 10 {
		return ts[:10]
	}
	return ts
}

func parseFocusTokens(s string, blocked bool) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		if blocked {
			return 0, nil
		}
		return 0, fmt.Errorf("empty")
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("not an integer")
	}
	if n < 0 {
		return 0, fmt.Errorf("negative")
	}
	return n, nil
}

// ----------------------------------------------------------------- summary

// focusSummary is what both Test (DryRun) and Import build and report: the
// same sentence describes what WOULD happen and what DID, because a
// describe-only pass that drifts from the real one is worse than none.
type focusSummary struct {
	FilesRead    int
	RowsAccepted int
	RefusedRows  int      // every refused row, counted whole
	Refusals     []string // the first focusRefusalsShown of them, named
	// RefusedMicros is what the refused rows say they cost, and RefusedNoCost
	// how many do not say it: money left out is named (invariant 120).
	RefusedMicros   money.Micros
	RefusedNoCost   int
	refused         *refusedCalls
	FileRefusals    []string
	Agents          map[string]bool
	Days            map[string]bool // this file's (or this whole import's) days touched
	FirstTS, LastTS string
	TotalMicros     money.Micros

	// CommitmentRows and CommitmentFlagged are C4-SPEC.md section 2's own
	// requirement: the summary says how many rows carried the
	// CommitmentDiscount* columns, separately from RowsAccepted, because a
	// commitment row is never an ai_calls row (see the ChargeCategory
	// routing in processFocusFile).
	CommitmentRows    int
	CommitmentFlagged int // of those, status outside focusCommitmentStatuses

	// Superseded counts the calls that sat in more than one export: each is
	// kept once, from the newer export (see supersede). Calls, not rows: every
	// import re-reads the whole folder, so an older file's copies are written
	// and replaced again each time, and a row count would grow with that.
	Superseded int
	// EmptyFolders names the configured folders that held no export yet.
	EmptyFolders []string
	// KeptGenerated is true when the generated estate was to be replaced and
	// was kept, because no call this import kept is spend.
	KeptGenerated bool
	// Unfiled counts the gateway's refusals that name no agent and no key,
	// by reason, so the sentence can say what they are (errUnfiledRefusal).
	Unfiled map[string]int
	// Warned counts the calls the gateway forwarded under identity warn mode
	// (focusRow.Warned), and WarnedMicros what they cost: real spend, filed
	// under the agent id each one claimed.
	Warned       int
	WarnedMicros money.Micros
	// Fallback counts the calls priced at a basis other than the gateway's
	// book (focusRow.FallbackPriced), and FallbackMicros their estimated
	// amount, which no spend figure includes (invariant 103).
	Fallback       int
	FallbackMicros money.Micros
	// Charges counts the rows that are a charge with no call of their own
	// (focusRow.IsCall) and are spend, and ChargesMicros what they cost: one
	// priced at the fallback rate is an estimate and is in FallbackMicros. All
	// are in RowsAccepted and TotalMicros, and in no count of calls above.
	Charges       int
	ChargesMicros money.Micros
	// Doors counts accepted rows by the door they were read through, and
	// twoDoors says the OpenAI-wire door's folder was configured, which is when
	// the sentence names them (invariant 102).
	Doors    map[string]int
	twoDoors bool
	// configured names the doors beyond the main folder whose folder was set.
	configured map[string]bool
	// Files15 is how many of FilesRead are the gateway's FOCUS 1.5 shape, Rows15
	// the rows they hold and Calls15 the calls and charges those rows are
	// (invariant 120).
	Files15, Rows15, Calls15 int
	// agentsCounted replaces len(Agents) once recount has read the store.
	agentsCounted int

	// per file only, never merged: the file's hash and its export's
	// generation (0 before TokenFuse 1.7.0, 1 with x_key_id, 2 with 1.8.0's
	// x_identity_reason as well).
	sha        string
	generation int
	door       string
}

func newFocusSummary() *focusSummary {
	return &focusSummary{refused: newRefusedCalls(), Agents: map[string]bool{}, Days: map[string]bool{},
		Unfiled: map[string]int{}, Doors: map[string]int{}, agentsCounted: -1}
}

func (s *focusSummary) accept(row focusRow) {
	s.RowsAccepted++
	s.Doors[s.door]++
	s.Agents[row.Agent] = true
	s.Days[row.Day] = true
	s.TotalMicros += row.BilledMicros
	if s.FirstTS == "" || row.TS < s.FirstTS {
		s.FirstTS = row.TS
	}
	if s.LastTS == "" || row.TS > s.LastTS {
		s.LastTS = row.TS
	}
	call := 1
	if !row.IsCall() {
		call = 0
		if !row.FallbackPriced() {
			s.Charges++
			s.ChargesMicros += row.BilledMicros
		}
	}
	if row.Warned() {
		s.Warned += call
		s.WarnedMicros += row.BilledMicros
	}
	if row.FallbackPriced() {
		s.Fallback += call
		s.FallbackMicros += row.BilledMicros
	}
}

// refuse counts a refused row and names it while there is room. Every row
// used to be named, so a file of a million bad rows built a sentence of a
// million clauses in memory and rendered it onto the connector page.
//
// A call refused in two files is one refused call, as an accepted one is one
// call: what it carries is said once (refusedCalls).
func (s *focusSummary) refuse(reason string, cost *money.Micros, id refusedID) {
	if s.refused.again(s.door, id) {
		return
	}
	s.RefusedRows++
	if cost == nil {
		s.RefusedNoCost++
	} else if t, ok := s.RefusedMicros.Plus(*cost); ok {
		s.RefusedMicros = t
	} else {
		s.RefusedNoCost++
	}
	if len(s.Refusals) < focusRefusalsShown {
		s.Refusals = append(s.Refusals, reason)
	}
}

func (s *focusSummary) acceptCommitment(flagged bool) {
	s.CommitmentRows++
	if flagged {
		s.CommitmentFlagged++
	}
}

// merge folds a successfully-processed file's summary into the whole
// import's. Called only when that file returned no error, so what it adds
// here is exactly what its savepoint just kept.
func (s *focusSummary) merge(o *focusSummary) {
	s.RowsAccepted += o.RowsAccepted
	for a := range o.Agents {
		s.Agents[a] = true
	}
	for d := range o.Days {
		s.Days[d] = true
	}
	s.TotalMicros += o.TotalMicros
	if o.FirstTS != "" && (s.FirstTS == "" || o.FirstTS < s.FirstTS) {
		s.FirstTS = o.FirstTS
	}
	if o.LastTS != "" && (s.LastTS == "" || o.LastTS > s.LastTS) {
		s.LastTS = o.LastTS
	}
	s.RefusedRows += o.RefusedRows
	s.RefusedNoCost += o.RefusedNoCost
	if t, ok := s.RefusedMicros.Plus(o.RefusedMicros); ok {
		s.RefusedMicros = t
	} else {
		s.RefusedNoCost += o.RefusedRows - o.RefusedNoCost
	}
	for k, n := range o.refused.change {
		s.refused.prior[k] += n
	}
	s.Files15 += o.Files15
	s.Rows15 += o.Rows15
	s.Calls15 += o.Calls15
	for _, r := range o.Refusals {
		if len(s.Refusals) < focusRefusalsShown {
			s.Refusals = append(s.Refusals, r)
		}
	}
	s.CommitmentRows += o.CommitmentRows
	s.CommitmentFlagged += o.CommitmentFlagged
	s.Warned += o.Warned
	s.WarnedMicros += o.WarnedMicros
	s.Fallback += o.Fallback
	s.FallbackMicros += o.FallbackMicros
	s.Charges += o.Charges
	s.ChargesMicros += o.ChargesMicros
	for d, n := range o.Doors {
		s.Doors[d] += n
	}
	for r, n := range o.Unfiled {
		s.Unfiled[r] += n
	}
}

func (s *focusSummary) unfiled(reason string, id refusedID) {
	if !s.refused.again(s.door, id) {
		s.Unfiled[reason]++
	}
}

// refusedID is which call a refused row is: everything two exports of one trace
// agree on, and apart from it the step, which an export from before x_step does
// not say.
type refusedID struct{ call, step string }

// callID is the identity of a call the store would have kept: what callKeySQL
// is made of, and the step beside it as supersede has it.
func callID(rec []string, col map[string]int) refusedID {
	at := func(n string) string { return strings.TrimSpace(focusField(rec, col, n)) }
	if at("x_run_id")+at("ChargePeriodStart")+at("x_model") == "" {
		return rowID(rec)
	}
	cost := at("BilledCost")
	if m, err := money.ParseMicros(cost); err == nil {
		cost = m.Exact()
	}
	return refusedID{strings.Join([]string{at("x_run_id"), at("ChargePeriodStart"), at("x_model"), at("x_tokens_in"),
		at("x_tokens_out"), cost, strings.ToLower(at("x_blocked"))}, "\x00"), at("x_step")}
}

// rowID is a row that names no call, known again only by being the same row.
func rowID(rec []string) refusedID { return refusedID{call: "row\x00" + strings.Join(rec, "\x00")} }

// refusedCalls tells a refused call met again in another file from a new one,
// by the rule accepted calls are kept by (supersede): rows of one file are
// calls of their own however alike; between files, a call is the same when the
// identity is and the steps agree or one of them is not known. So of two truly
// different refused calls alike in all of it, step included, both are counted
// when some file holds both, and one when no file does. The store has no row
// for a refused call, so what was met is kept here, hashed: a file of a million
// bad rows is a hundred megabytes of map at most, not its text.
type refusedCalls struct {
	prior  map[[16]byte]int // what the files before this one hold, by identity and step
	local  map[[16]byte]int // what this file holds so far
	change map[[16]byte]int // what this file does to prior, applied when it is kept (merge)
}

func newRefusedCalls() *refusedCalls {
	return &refusedCalls{prior: map[[16]byte]int{}, local: map[[16]byte]int{}, change: map[[16]byte]int{}}
}

func (r *refusedCalls) again(door string, id refusedID) bool {
	key := func(what string) [16]byte {
		sum := sha256.Sum256([]byte(door + "\x00" + what + "\x00" + id.call))
		return [16]byte(sum[:16])
	}
	all, unknown := key("all"), key("step unknown")
	if id.step == "" {
		r.local[unknown]++
		if r.local[unknown] <= r.prior[all] {
			return true
		}
		r.change[unknown]++
		r.change[all]++
		return false
	}
	step := key("step " + id.step)
	r.local[step]++
	if r.local[step] <= r.prior[step] {
		return true
	}
	r.change[step]++
	if r.prior[unknown]+r.change[unknown] > 0 {
		r.change[unknown]-- // an earlier file held it without its step, which is known now
		return true
	}
	r.change[all]++
	return false
}

// recount reads, from the store, what these files now hold: the rows, the
// distinct agents, the total and the span. Called only when a call sat in
// two exports, so the figures count it once.
func (s *focusSummary) recount(tx *sql.Tx, shas []string) error {
	if len(shas) == 0 {
		return nil
	}
	in := strings.TrimSuffix(strings.Repeat("?,", len(shas)), ",")
	args := make([]any, len(shas))
	for i, h := range shas {
		args[i] = h
	}
	var rows, agents, warned, fallback, charges int
	var micros, warnedMicros, fallbackMicros, chargesMicros int64
	var first, last sql.NullString
	if err := tx.QueryRow(`SELECT COUNT(*), COUNT(DISTINCT agent), COALESCE(SUM(billed_microusd),0),
			MIN(ts), MAX(ts),
			COALESCE(SUM(`+IdentityWarnedSQL+` AND `+CallSQL+`),0),
			COALESCE(SUM(CASE WHEN `+IdentityWarnedSQL+` THEN billed_microusd ELSE 0 END),0),
			COALESCE(SUM(`+FallbackPricedSQL+` AND `+CallSQL+`),0),
			COALESCE(SUM(CASE WHEN `+FallbackPricedSQL+` THEN billed_microusd ELSE 0 END),0),
			COALESCE(SUM(NOT `+CallSQL+` AND NOT `+FallbackPricedSQL+`),0),
			COALESCE(SUM(CASE WHEN `+CallSQL+` OR `+FallbackPricedSQL+` THEN 0 ELSE billed_microusd END),0)
			FROM ai_calls WHERE file_sha256 IN (`+in+`)`, args...).
		Scan(&rows, &agents, &micros, &first, &last, &warned, &warnedMicros, &fallback, &fallbackMicros,
			&charges, &chargesMicros); err != nil {
		return fmt.Errorf("counting what the store holds for this import: %w", err)
	}
	s.Warned, s.WarnedMicros = warned, money.Micros(warnedMicros)
	s.Fallback, s.FallbackMicros = fallback, money.Micros(fallbackMicros)
	s.Charges, s.ChargesMicros = charges, money.Micros(chargesMicros)
	drows, err := tx.Query(`SELECT COALESCE(door,'`+DoorMain+`'), COUNT(*) FROM ai_calls
		WHERE file_sha256 IN (`+in+`) GROUP BY 1`, args...)
	if err != nil {
		return fmt.Errorf("counting what the store holds for this import, by door: %w", err)
	}
	defer drows.Close()
	s.Doors = map[string]int{}
	for drows.Next() {
		var d string
		var n int
		if err := drows.Scan(&d, &n); err != nil {
			return err
		}
		s.Doors[d] = n
	}
	if err := drows.Err(); err != nil {
		return err
	}
	s.RowsAccepted, s.agentsCounted, s.TotalMicros = rows, agents, money.Micros(micros)
	s.FirstTS, s.LastTS = first.String, last.String
	return nil
}

// chargeKeys is the call_key of every charge with no call of its own among
// these files' rows.
func chargeKeys(tx *sql.Tx, shas []string) ([]string, error) {
	var out []string
	for _, sha := range shas {
		rows, err := tx.Query(`SELECT DISTINCT call_key FROM ai_calls WHERE file_sha256=? AND NOT `+CallSQL, sha)
		if err != nil {
			return nil, fmt.Errorf("reading the charges that have no call: %w", err)
		}
		for rows.Next() {
			var k string
			if err := rows.Scan(&k); err != nil {
				rows.Close()
				return nil, err
			}
			out = append(out, k)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		rows.Close()
	}
	return out, nil
}

// supersede makes a call that two exports carry count once, when both exports
// were read through the same door (invariant 106): two doors are two traces, so
// a call_key match between the main folder and the OpenAI-wire folder is two
// calls. Rows of other
// files with the same call_key as a row of this file are removed when they
// came from an export no newer than this one; this file's own rows are removed
// when another file's copy came from a newer export. "Newer" is the export's
// generation, read off the row: one step for TokenFuse 1.7.0's x_key_id (the
// row knows the credential and files an identity refusal under it rather than
// under the agent it claimed), one more for 1.8.0's x_identity_reason (the row
// says whether warn mode forwarded it; invariant 100), and so on to 1.38.0's
// x_step (invariant 119) and the 1.5 file's x_cost_source (invariant 120).
// Between two exports of
// the same generation the later file read wins, and the two are copies of the
// same calls anyway.
//
// The order the folder is read in therefore does not decide which copy is
// kept: an export from before 1.7.0 never displaces one from 1.7.0, whichever
// file name sorts first. It returns the rows removed and the days they were
// on, so the caller re-derives those days' charges.
func supersede(tx *sql.Tx, sha string, gen int, door string) (keys, days []string, err error) {
	// The step is asked beside the key and is not in it: an export from before
	// x_step says none, and its row is the same call. Two steps that are both
	// said and differ are two calls, however alike: without this a window that
	// ended between them lost the first one's money (invariant 120).
	const sameStep = `(twin.step IS NULL OR ai_calls.step IS NULL OR twin.step = ai_calls.step)`
	const others = `file_sha256 != ?1 AND call_key IN (SELECT call_key FROM ai_calls WHERE file_sha256 = ?1)
		AND EXISTS(SELECT 1 FROM ai_calls AS twin WHERE twin.call_key = ai_calls.call_key
			AND twin.file_sha256 = ?1 AND ` + sameStep + `)
		AND ` + exportGenerationSQL + ` <= ?2 AND COALESCE(door,'` + DoorMain + `') = ?3`
	const mine = `file_sha256 = ?1 AND EXISTS(SELECT 1 FROM (SELECT call_key, step FROM ai_calls
		WHERE file_sha256 != ?1 AND ` + exportGenerationSQL + ` > ?2 AND COALESCE(door,'` + DoorMain + `') = ?3) AS twin
		WHERE twin.call_key = ai_calls.call_key AND ` + sameStep + `)`
	for _, where := range []string{others, mine} {
		rows, err := tx.Query(`SELECT DISTINCT call_key, day FROM ai_calls WHERE `+where, sha, gen, door)
		if err != nil {
			return nil, nil, err
		}
		for rows.Next() {
			var k, d string
			if err := rows.Scan(&k, &d); err != nil {
				rows.Close()
				return nil, nil, err
			}
			keys, days = append(keys, k), append(days, d)
		}
		rows.Close()
		if _, err := tx.Exec(`DELETE FROM ai_calls WHERE `+where, sha, gen, door); err != nil {
			return nil, nil, err
		}
	}
	return keys, days, nil
}

// The doors a row can be read through (invariant 102). The FOCUS export does
// not say which gateway door a call came through; the folder it was read from
// does, because each door writes its own trace and its own export.
const (
	// DoorMain is the connector's own folder (the path input): the main
	// gateway, which in the shipped stacks fronts the Anthropic wire.
	DoorMain = "main"
	// DoorOpenAI is the second folder (OpenAIPathInput): the gateway whose
	// TOKENFUSE_WIRE is openai.
	DoorOpenAI = "openai-wire"
	// OpenAIPathInput is the connector input naming the OpenAI-wire door's
	// export folder; optional.
	OpenAIPathInput = "path_openai"
	// DoorBedrock is the third folder (BedrockPathInput, invariant 115): the
	// gateway whose upstream is Amazon Bedrock, with its own trace and export.
	DoorBedrock = "bedrock"
	// BedrockPathInput is the connector input naming the Bedrock door's
	// export folder (the gateway-bedrock folder of the stacks).
	BedrockPathInput = "path_bedrock"
)

// extraDoors are the doors beyond the main folder, in the order a sentence
// names them.
var extraDoors = []struct{ input, door, label string }{
	{OpenAIPathInput, DoorOpenAI, "OpenAI-wire"},
	{BedrockPathInput, DoorBedrock, "Bedrock"},
}

// sameFolder is true when two configured folders are one: the same path once
// cleaned, or the same directory reached two ways.
func sameFolder(a, b string) bool {
	if filepath.Clean(a) == filepath.Clean(b) {
		return true
	}
	fa, errA := os.Stat(a)
	fb, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(fa, fb)
}

// exportGenerationSQL is a row's export generation as supersede compares it,
// the same count processFocusFile makes from the header: a column the header
// carried is text on every row ("" or a value), a column it lacked is NULL.
// step is the one number in it, and it is never NULL on a row whose file
// carried x_step, because such a row is refused (readStepColumns).
const exportGenerationSQL = `((key_id IS NOT NULL) + (identity_reason IS NOT NULL) + (price_basis IS NOT NULL) + ` +
	`(pii_findings IS NOT NULL) + (reasoning_basis IS NOT NULL) + (step IS NOT NULL) + (cost_source IS NOT NULL))`

func wasWere(n int) string {
	if n == 1 {
		return "was"
	}
	return "were"
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func (s *focusSummary) Sentence(dryRun bool) string {
	verb := "Read"
	if dryRun {
		verb = "Would read"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %d file%s", verb, s.FilesRead, plural(s.FilesRead))
	if s.FirstTS != "" {
		fmt.Fprintf(&b, ", %s to %s", s.FirstTS, s.LastTS)
	}
	// TotalMicros.String(), not .Cents(): the whole point of keeping this in
	// Micros is that a reader asking what this folder holds sees a sub-cent
	// total (four decimals) rather than a total rounded down to nothing.
	agents := len(s.Agents)
	if s.agentsCounted >= 0 {
		agents = s.agentsCounted
	}
	// The column the total was added up from, which is not the same in the two
	// shapes of the gateway's export (invariant 120).
	cost := "BilledCost"
	if s.Files15 > 0 {
		cost = "EffectiveCost"
		if s.Files15 < s.FilesRead {
			cost = "recorded cost"
		}
	}
	fmt.Fprintf(&b, ", %d row%s, %d distinct agent%s, %s total %s.",
		s.RowsAccepted, plural(s.RowsAccepted), agents, plural(agents), s.TotalMicros, cost)
	if n := s.Files15; n > 0 {
		fmt.Fprintf(&b, " %d file%s in the gateway's FOCUS 1.5 shape, %d row%s read as %d call%s and charges: the cost "+
			"is its EffectiveCost, what the gateway charged its own ledger, because BilledCost is 0 in that shape.",
			n, map[bool]string{true: " is", false: "s are"}[n == 1], s.Rows15, plural(s.Rows15), s.Calls15, plural(s.Calls15))
	}
	if dryRun && s.FilesRead > 1 {
		b.WriteString(" This check adds every file up whole: a call that is in two of them is in this total twice, " +
			"and an import counts it once.")
	}
	if n := s.Superseded; n > 0 {
		fmt.Fprintf(&b, " %d call%s appeared in more than one export of the same trace and %s "+
			"counted once; the copy kept is the one from the newer export, told by the columns it "+
			"carries, or the one read last when they do not tell.", n, plural(n), wasWere(n))
	}
	if s.twoDoors {
		fmt.Fprintf(&b, " By door: %d row%s through the main gateway", s.Doors[DoorMain], plural(s.Doors[DoorMain]))
		for _, d := range extraDoors {
			if s.configured[d.door] {
				fmt.Fprintf(&b, ", %d through the %s door", s.Doors[d.door], d.label)
			}
		}
		b.WriteString(".")
	}
	if n := s.Warned; n > 0 {
		fmt.Fprintf(&b, " %d call%s (%s) %s forwarded under identity warn mode: the gateway's "+
			"identity check would have refused %s, and %s counted as spend under the agent id %s claimed.",
			n, plural(n), s.WarnedMicros, wasWere(n),
			map[bool]string{true: "it", false: "them"}[n == 1],
			map[bool]string{true: "it is", false: "they are"}[n == 1],
			map[bool]string{true: "it", false: "each"}[n == 1])
	}
	if n := s.Fallback; n > 0 {
		fmt.Fprintf(&b, " %d call%s (%s) %s priced at a basis other than the gateway's price book, its "+
			"fallback rate: an estimate, not a bill, kept apart from spend.", n, plural(n), s.FallbackMicros, wasWere(n))
	} else if s.FallbackMicros > 0 {
		fmt.Fprintf(&b, " Charges with no call of their own (%s) were priced at a basis other than the gateway's "+
			"price book, its fallback rate: an estimate, not a bill, kept apart from spend.", s.FallbackMicros)
	}
	if s.Charges == 1 {
		fmt.Fprintf(&b, " 1 row (%s) is a charge with no call of its own, such as a guardrail's: "+
			"it is spend, and it is not counted as a call.", s.ChargesMicros)
	} else if s.Charges > 1 {
		fmt.Fprintf(&b, " %d rows (%s) are charges with no call of their own, such as a guardrail's: "+
			"they are spend, and they are not counted as calls.", s.Charges, s.ChargesMicros)
	}
	if len(s.Unfiled) > 0 {
		reasons := make([]string, 0, len(s.Unfiled))
		total := 0
		for r, n := range s.Unfiled {
			reasons = append(reasons, fmt.Sprintf("%d %s", n, r))
			total += n
		}
		sort.Strings(reasons)
		fmt.Fprintf(&b, " %d call%s the gateway refused (%s) %s no agent and no key, because client "+
			"keys were off when it refused them: these are the gateway's refusals, not bad data, and "+
			"there is nobody to file them under, so they are not imported.",
			total, plural(total), strings.Join(reasons, ", "), map[bool]string{true: "names", false: "name"}[total == 1])
	}
	if n := s.CommitmentRows; n > 0 {
		fmt.Fprintf(&b, " %d commitment row%s carried the CommitmentDiscount* columns.", n, plural(n))
		if f := s.CommitmentFlagged; f > 0 {
			fmt.Fprintf(&b, " %d of them with a status outside the FOCUS enumeration (kept).", f)
		}
	}
	if n := s.RefusedRows; n > 0 {
		verb2 := "refused"
		if dryRun {
			verb2 = "would be refused"
		}
		fmt.Fprintf(&b, " %d row%s %s: %s", n, plural(n), verb2, strings.Join(s.Refusals, "; "))
		if more := n - len(s.Refusals); more > 0 {
			fmt.Fprintf(&b, "; and %d more", more)
		}
		b.WriteString(".")
		if s.RefusedMicros > 0 {
			fmt.Fprintf(&b, " Refused rows carry %s, which is in no figure here.", s.RefusedMicros.Exact())
		}
		if m := s.RefusedNoCost; m > 0 {
			fmt.Fprintf(&b, " %d refused row%s no amount in USD that could be added up.", m,
				map[bool]string{true: " gives", false: "s give"}[m == 1])
		}
	}
	if n := len(s.FileRefusals); n > 0 {
		fmt.Fprintf(&b, " %d file%s not read: %s.", n, plural(n), strings.Join(s.FileRefusals, "; "))
	}
	for _, f := range s.EmptyFolders {
		fmt.Fprintf(&b, " %s holds no export yet (no *.csv or *.csv.gz file).", f)
	}
	if s.KeptGenerated {
		b.WriteString(" The generated estate was kept: nothing these files carry is spend the ledger " +
			"counts (no call admitted and priced from the book, no commitment purchase), so nothing replaced it.")
	}
	return b.String()
}

// ------------------------------------------------------ derived ledger rows

func sortedDays(touched map[string]bool) []string {
	out := make([]string, 0, len(touched))
	for d := range touched {
		out = append(out, d)
	}
	sort.Strings(out)
	return out
}

// deriveCharges rebuilds the days this import touched from ai_calls, so a
// re-import changes nothing: the provenance-scoped rows for those days are
// deleted and rewritten from whatever ai_calls holds for them NOW, not only
// from the rows this call happened to insert. That is what makes two files
// touching the same day, or the same file imported twice, converge on the
// same charges instead of drifting apart.
//
// SUM THEN ROUND, exactly once, per group: the SQL SUM below adds whole
// Micros values (SQLite's SUM on an INTEGER column is exact 64-bit integer
// arithmetic, never float, well short of where a day's LLM calls could
// overflow it), and money.Micros.Cents is called on that sum, not on any row
// before it. Mutant (f) in the testing plan swaps this to ROUND THEN SUM --
// pre-rounding each row to its own cent boundary inside the SQL before
// summing those -- and the ten-row test catches it: ten calls at $0.0035 sum
// to four cents correctly rounded once, and to zero each rounded on its own
// first.
func deriveCharges(tx *sql.Tx, daysTouched map[string]bool) error {
	days := sortedDays(daysTouched)
	if len(days) == 0 {
		return nil
	}
	del, err := tx.Prepare(`DELETE FROM charges WHERE provenance='tokenfuse-focus' AND day=?`)
	if err != nil {
		return err
	}
	defer del.Close()
	ins, err := tx.Prepare(`INSERT INTO charges
		(source, day, service, team, category, billed_cents, quantity, unit, meter, model, invoice_id, provenance)
		VALUES ('ai', ?, ?, ?, 'Usage', ?, ?, 'tokens', ?, ?, ?, 'tokenfuse-focus')`)
	if err != nil {
		return err
	}
	defer ins.Close()

	for _, d := range days {
		if _, err := del.Exec(d); err != nil {
			return fmt.Errorf("clearing %s's derived charges: %w", d, err)
		}
		// invoice_id is grouped alongside team/provider/model, not merely
		// carried along: two rows that would otherwise be one charges row but
		// belong to different invoices must reconcile to those two invoices
		// separately, or "reconciliation to the cent" (C2-SPEC.md section 2)
		// would be reading a number this query itself had already blurred.
		rows, err := tx.Query(`SELECT COALESCE(team,''), COALESCE(provider,''), model,
				COALESCE(invoice_id,''), SUM(billed_microusd), SUM(tokens_in+tokens_out)
			FROM ai_calls WHERE day=? AND blocked=0 AND NOT `+FallbackPricedSQL+`
			GROUP BY COALESCE(team,''), COALESCE(provider,''), model, COALESCE(invoice_id,'')
			ORDER BY 1,2,3,4`, d)
		if err != nil {
			return err
		}
		type grp struct {
			team, provider, model, invoiceID string
			micros, qty                      int64
		}
		var groups []grp
		for rows.Next() {
			var g grp
			if err := rows.Scan(&g.team, &g.provider, &g.model, &g.invoiceID, &g.micros, &g.qty); err != nil {
				rows.Close()
				return err
			}
			groups = append(groups, g)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()

		for _, g := range groups {
			// The provider is the seller since tokenfuse#580: a gateway updated
			// mid-month moves the same Bedrock traffic from "OpenAI API" to
			// "AWS API" on the update date, so a per-service series breaks there.
			service := strings.TrimSpace(g.provider) + " API"
			cents := money.Micros(g.micros).Cents() // the one rounding, after the sum
			if _, err := ins.Exec(d, service, nullIfEmpty(g.team), int64(cents), g.qty,
				g.model, g.model, nullIfEmpty(g.invoiceID)); err != nil {
				return fmt.Errorf("writing the %s/%s charges row for %s: %w", g.team, g.model, d, err)
			}
		}
	}
	return nil
}

// deriveAttribution picks, for every (day, team, service) this import
// touched, the agent with the largest billed, non-blocked share that day,
// and replaces whatever attribution row already covered exactly that day.
//
// team is written as the Go string directly, never NULL: attribution.team
// has never held NULL in this codebase (world.Planted's seeded rows write it
// the same way in estate.Seed), and estate.AgentFor reads it back with a
// bare `team=?`, no COALESCE. A NULL here would agree with nothing that
// query ever binds, including the empty string this reader's own team-less
// rows produce, and the forecaster's own attribution would silently vanish.
func deriveAttribution(tx *sql.Tx, daysTouched map[string]bool) error {
	days := sortedDays(daysTouched)
	for _, d := range days {
		// Ranked by the exact Micros sum, not by billed_cents: two agents
		// whose calls individually round to zero cents would otherwise tie
		// at zero and the ranking would fall back to whatever order SQLite
		// happened to return, rather than to who actually spent more.
		rows, err := tx.Query(`SELECT COALESCE(team,''), COALESCE(provider,''),
				agent, SUM(billed_microusd) AS micros
			FROM ai_calls WHERE day=? AND blocked=0 AND NOT `+FallbackPricedSQL+`
			GROUP BY COALESCE(team,''), COALESCE(provider,''), agent
			ORDER BY 1, 2, micros DESC, agent ASC`, d)
		if err != nil {
			return err
		}
		type row struct {
			team, provider, agent string
			micros                int64
		}
		var all []row
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.team, &r.provider, &r.agent, &r.micros); err != nil {
				rows.Close()
				return err
			}
			all = append(all, r)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()

		// The winner per (team, service) is the first row of its group: the
		// query above already orders by micros DESC within the group, ties
		// broken on the agent's own name so the pick is the same on every
		// run rather than on whatever order SQLite happened to visit rows.
		seen := map[string]bool{}
		for _, r := range all {
			key := r.team + "\x00" + r.provider
			if seen[key] {
				continue
			}
			seen[key] = true
			service := strings.TrimSpace(r.provider) + " API"
			if _, err := tx.Exec(`DELETE FROM attribution
				WHERE source='ai' AND team=? AND service=? AND day_start=? AND day_end=?`,
				r.team, service, d, d); err != nil {
				return fmt.Errorf("clearing the old attribution for %s on %s: %w", service, d, err)
			}
			if _, err := tx.Exec(`INSERT INTO attribution
				(source, team, service, day_start, day_end, agent, confidence)
				VALUES ('ai', ?, ?, ?, ?, ?, 'gateway-header')`,
				r.team, service, d, d, r.agent); err != nil {
				return fmt.Errorf("writing attribution for %s on %s: %w", service, d, err)
			}
		}
	}
	return nil
}
