package connectors

// Invariant 119: what an export did not carry stays unknown, an estimate never
// joins billed tokens, and a charge with no call of its own is money and not a
// call.
//
// One trace, exported twice. exportBeforeStep is the 36-column export of a
// gateway that writes the cache and reasoning counts; exportStep is the same
// trace from the gateway that appends x_step, x_cost_only, x_price_mode and
// the three tool-result columns. Five rows: a call that wrote the cache and
// carried no tool result (a measured zero), a call that read the cache with two
// tool results, that call's guardrail charge (no tokens, same run, step, tag
// and instant), a refused call at step 0, and a call the trace recorded before
// any of these columns existed, whose cells are empty in both files.

import (
	"database/sql"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

const (
	exportBeforeStep = "testdata/tokenfuse-focus-before-step-2026-12-29.csv"
	exportStep       = "testdata/tokenfuse-focus-step-2026-12-29.csv"
)

// addedColumns is every column this step adds to ai_calls, the five a reader
// of the --spec 1.5 file fills included, so no later step alters the table.
var addedColumns = []string{
	"step", "cache_read_tokens", "cache_write_tokens", "cache_write_1h_tokens", "reasoning_tokens",
	"reasoning_basis", "cost_only", "price_mode", "tool_result_tokens_est", "tool_result_new_tokens_est",
	"tool_result_count", "in_microusd", "cache_read_microusd", "cache_write_microusd",
	"cache_write_1h_microusd", "out_microusd", "cost_source",
}

// rowsOf reads columns of every ai_calls row in the trace's order, a NULL as
// "NULL" so it can never be taken for a zero or an empty word.
func rowsOf(t *testing.T, db *sql.DB, columns ...string) []string {
	t.Helper()
	q := make([]string, len(columns))
	for i, c := range columns {
		q[i] = "COALESCE(CAST(" + c + " AS TEXT),'NULL')"
	}
	rows, err := db.Query(`SELECT ` + strings.Join(q, "||'|'||") + ` FROM ai_calls ORDER BY ts, billed_microusd, row_no`)
	if err != nil {
		t.Fatalf("reading %s from ai_calls: %v", strings.Join(columns, ", "), err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

var newerColumns = []string{"step", "cache_read_tokens", "cache_write_tokens", "cache_write_1h_tokens",
	"reasoning_tokens", "reasoning_basis", "cost_only", "price_mode", "tool_result_tokens_est",
	"tool_result_new_tokens_est", "tool_result_count"}

// newerRows is exportStep as the store must hold it.
var newerRows = []string{
	"1|0|4000|1000|0|reported|0|standard|0|0|0",
	"2|4000|0|0|96|estimated|0|standard+resident|900|700|2",
	"2|NULL|NULL|NULL|NULL||1||NULL|NULL|NULL",
	"0|NULL|NULL|NULL|NULL||0||NULL|NULL|NULL",
	"7|NULL|NULL|NULL|NULL||0||NULL|NULL|NULL",
}

func mustImport(t *testing.T, db *sql.DB) string {
	t.Helper()
	msg, err := Import(db, "tokenfuse-focus", false, ImportOptions{})
	if err != nil {
		t.Fatalf("Import: %v (%s)", err, msg)
	}
	return msg
}

func sameRows(t *testing.T, what string, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got %s\nwant %s", what, strings.Join(got, "\n     "), strings.Join(want, "\n     "))
	}
}

func TestAnExportWithCacheColumnsFillsThemAndOneWithoutLeavesThemNull(t *testing.T) {
	// An export from before every one of these columns: the first 31.
	recs := readCSV(t, exportStep)
	var oldest [][]string
	for _, r := range recs {
		oldest = append(oldest, r[:31])
	}
	dir := t.TempDir()
	writeFocusFile(t, dir, "focus.csv", writeCSV(t, oldest))
	msg, db, err := importFrom(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	unknown := strings.TrimSuffix(strings.Repeat("NULL|", len(addedColumns)), "|")
	sameRows(t, "an export without the columns must leave every one of them unknown",
		rowsOf(t, db, addedColumns...), []string{unknown, unknown, unknown, unknown, unknown})
	if !strings.Contains(msg, "5 rows, 1 distinct agent, 0.03 total BilledCost.") || strings.Contains(msg, "no call of its own") {
		t.Errorf("an older export's sentence changed:\n%s", msg)
	}

	// The same trace exported by the newer gateway into the same folder.
	before := readAITotals(t, db)
	data, err := os.ReadFile(exportStep)
	if err != nil {
		t.Fatal(err)
	}
	writeFocusFile(t, dir, "focus-newer.csv", string(data))
	mustImport(t, db)
	if after := readAITotals(t, db); after != before {
		t.Errorf("the same five rows exported twice: %+v before the newer export, %+v after", before, after)
	}
	sameRows(t, "after the newer export every row carries what it says", rowsOf(t, db, newerColumns...), newerRows)
	sameRows(t, "the money by token kind comes from the 1.5 file and is unknown here",
		rowsOf(t, db, "in_microusd", "cache_read_microusd", "cache_write_microusd", "out_microusd"),
		[]string{"NULL|NULL|NULL|NULL", "NULL|NULL|NULL|NULL", "NULL|NULL|NULL|NULL", "NULL|NULL|NULL|NULL", "NULL|NULL|NULL|NULL"})
	// Billed tokens are the gateway's two counts and nothing beside them.
	sameRows(t, "billed tokens", rowsOf(t, db, "tokens_in", "tokens_out", "billed_microusd"),
		[]string{"1000|200|12000", "300|150|4000", "0|0|10000", "0|0|0", "500|60|2000"})
}

// The order the folder is read in must not decide which copy is kept. The older
// file sorts last here, so a store that does not see the newer rows as newer
// lets it take them back.
func TestANewerExportIsKeptWhicheverFileIsReadLast(t *testing.T) {
	recs := readCSV(t, exportStep)
	cut := func(n int) string {
		var out [][]string
		for _, r := range recs {
			out = append(out, r[:n])
		}
		return writeCSV(t, out)
	}
	for name, c := range map[string]struct {
		newer, older int
		columns      []string
		want         []string
	}{
		"the export with the step over the one before it": {42, 36, newerColumns, newerRows},
		"the export with the cache counts over the one before it": {36, 31, newerColumns[1:6], []string{
			"0|4000|1000|0|reported", "4000|0|0|96|estimated", "NULL|NULL|NULL|NULL|",
			"NULL|NULL|NULL|NULL|", "NULL|NULL|NULL|NULL|"}},
	} {
		for _, names := range [][2]string{{"a.csv", "z.csv"}, {"z.csv", "a.csv"}} {
			t.Run(name+", newer read as "+names[0], func(t *testing.T) {
				dir := t.TempDir()
				writeFocusFile(t, dir, names[0], cut(c.newer))
				writeFocusFile(t, dir, names[1], cut(c.older))
				st := openFocusStore(t)
				db := st.DB()
				configureFocus(t, db, dir)
				for i := 1; i <= 3; i++ {
					mustImport(t, db)
					if got, want := readAITotals(t, db), (aiTotals{calls: 5, blocked: 1, micros: 28000, cents: 3, charges: 1}); got != want {
						t.Errorf("import %d of two exports of five rows: %+v, want %+v", i, got, want)
					}
					sameRows(t, fmt.Sprintf("import %d: the older copy displaced the newer one", i),
						rowsOf(t, db, c.columns...), c.want)
				}
			})
		}
	}
}

func TestACostOnlyRowIsMoneyAndNotACall(t *testing.T) {
	dir := copyIntoDir(t, exportStep)
	msg, db, err := importFrom(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	// 0.012 + 0.004 + 0.002 of calls and 0.010 of guardrail: 2.8 cents, 3 in the ledger.
	if got := readAITotals(t, db); got.micros != 28000 || got.cents != 3 {
		t.Errorf("the guardrail's charge left the money: %+v, want 28000 micros and 3 cents", got)
	}
	want := "1 row (0.01) is a charge with no call of its own, such as a guardrail's: it is spend, and it is not counted as a call."
	if !strings.Contains(msg, want) {
		t.Errorf("the import's sentence does not name the charge that is no call, want %q in:\n%s", want, msg)
	}

	// The same rows forwarded under identity warn: the charge repeats the
	// call's finding, and one call must not read as two.
	recs := readCSV(t, exportStep)
	for _, r := range recs[1:] {
		r[28] = "agent_id_missing"
	}
	warned := t.TempDir()
	writeFocusFile(t, warned, "focus.csv", writeCSV(t, recs))
	wantWarn := "3 calls (0.03) were forwarded under identity warn mode"
	msg, _, err = importFrom(t, warned)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg, wantWarn) {
		t.Errorf("want %q in:\n%s", wantWarn, msg)
	}
	// The same through the store's own recount, once two exports overlap: four
	// calls appeared twice, not five.
	var older [][]string
	for _, r := range recs {
		older = append(older, r[:36])
	}
	writeFocusFile(t, warned, "older.csv", writeCSV(t, older))
	msg, _, err = importFrom(t, warned)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{wantWarn, want, "4 calls appeared in more than one export of the same trace and were counted once; the copy kept is the one from the newer export, told by the columns it carries, or the one read last when they do not tell."} {
		if !strings.Contains(msg, w) {
			t.Errorf("after two overlapping exports: want %q in:\n%s", w, msg)
		}
	}
}

// schemaBeforeStep is ai_calls exactly as v0.12.1 leaves it on disk.
const schemaBeforeStep = `
CREATE TABLE ai_calls(
  file_sha256 TEXT NOT NULL, row_no INTEGER NOT NULL,
  ts TEXT NOT NULL, day TEXT NOT NULL,
  team TEXT, agent TEXT NOT NULL, run_id TEXT, parent_run_id TEXT,
  provider TEXT, model TEXT NOT NULL,
  tokens_in INTEGER NOT NULL, tokens_out INTEGER NOT NULL,
  billed_microusd INTEGER NOT NULL,
  blocked INTEGER NOT NULL, basis TEXT NOT NULL,
  outcome TEXT, tool_calls INTEGER,
  invoice_id TEXT,
  PRIMARY KEY (file_sha256, row_no));
CREATE INDEX ai_calls_day ON ai_calls(day, team, model);
CREATE INDEX ai_calls_agent ON ai_calls(agent, day);
ALTER TABLE ai_calls ADD COLUMN key_id TEXT;
ALTER TABLE ai_calls ADD COLUMN block_reason TEXT;
ALTER TABLE ai_calls ADD COLUMN identity_reason TEXT;
ALTER TABLE ai_calls ADD COLUMN door TEXT;
ALTER TABLE ai_calls ADD COLUMN price_basis TEXT;
ALTER TABLE ai_calls ADD COLUMN pii_findings TEXT;
ALTER TABLE ai_calls ADD COLUMN call_key TEXT GENERATED ALWAYS AS (COALESCE(run_id,'') || '|' || ts || '|' || model || '|' || tokens_in || '|' || tokens_out || '|' || billed_microusd || '|' || blocked) VIRTUAL;
CREATE INDEX ai_calls_call_key ON ai_calls(call_key);
`

var columnsBeforeStep = []string{"file_sha256", "row_no", "ts", "day", "team", "agent", "run_id", "parent_run_id",
	"provider", "model", "tokens_in", "tokens_out", "billed_microusd", "blocked", "basis", "outcome", "tool_calls",
	"invoice_id", "key_id", "block_reason", "identity_reason", "door", "price_basis", "pii_findings", "call_key"}

func tableColumns(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM pragma_table_xinfo('ai_calls')`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

func indexColumns(t *testing.T, db *sql.DB, name string) string {
	t.Helper()
	var s sql.NullString
	if err := db.QueryRow(`SELECT group_concat(name) FROM (SELECT name FROM pragma_index_info(?) ORDER BY seqno)`, name).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s.String
}

func TestStartingTwiceAddsNoColumnTwice(t *testing.T) {
	st := openFocusStore(t)
	db := st.DB()
	if _, err := db.Exec(schemaBeforeStep); err != nil {
		t.Fatal(err)
	}
	// What the older version imported from the older export, row for row.
	older, oldDB, err := importFrom(t, copyIntoDir(t, exportBeforeStep))
	if err != nil {
		t.Fatalf("%v (%s)", err, older)
	}
	kept := columnsBeforeStep[:len(columnsBeforeStep)-1]
	rows, err := oldDB.Query(`SELECT ` + strings.Join(kept, ",") + ` FROM ai_calls`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		vals, ptrs := make([]any, len(kept)), make([]any, len(kept))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO ai_calls(`+strings.Join(kept, ",")+`) VALUES (`+
			strings.TrimSuffix(strings.Repeat("?,", len(kept)), ",")+`)`, vals...); err != nil {
			t.Fatal(err)
		}
	}
	rows.Close()
	before := rowsOf(t, db, columnsBeforeStep...)
	if len(before) != 5 {
		t.Fatalf("the older store holds %d rows, want 5", len(before))
	}

	wantColumns := append(append([]string{}, columnsBeforeStep...), addedColumns...)
	sort.Strings(wantColumns)
	for start := 1; start <= 2; start++ {
		if err := EnsureFocusSchema(db); err != nil {
			t.Fatalf("start %d: %v", start, err)
		}
		sameRows(t, fmt.Sprintf("start %d changed a row the older version wrote", start), rowsOf(t, db, columnsBeforeStep...), before)
		sameRows(t, fmt.Sprintf("start %d: the columns of ai_calls", start), tableColumns(t, db), wantColumns)
		if got := indexColumns(t, db, "ai_calls_run"); got != "run_id,step" {
			t.Errorf("start %d: the index ai_calls_run is over %q, want run_id,step on an existing store too", start, got)
		}
	}
	unknown := strings.TrimSuffix(strings.Repeat("NULL|", len(addedColumns)), "|")
	sameRows(t, "a row from before the upgrade knows none of it", rowsOf(t, db, addedColumns...),
		[]string{unknown, unknown, unknown, unknown, unknown})

	// The gateway is upgraded and exports the same trace into the same folder.
	configureFocus(t, db, copyIntoDir(t, exportStep))
	mustImport(t, db)
	sameRows(t, "after the upgraded gateway's export", rowsOf(t, db, newerColumns...), newerRows)
	if got := readAITotals(t, db); got.calls != 5 || got.micros != 28000 {
		t.Errorf("after the upgraded gateway's export: %+v, want 5 rows and 28000 micros", got)
	}
}

// A store may hold the newer file already, read by a console that did not know
// its columns: the same hash and row, so the next import must fill them in.
func TestTheSameFileReadAgainFillsWhatAnOlderConsoleLeftOut(t *testing.T) {
	_, db, err := importFrom(t, copyIntoDir(t, exportStep))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE ai_calls SET ` + strings.Join(newerColumns, "=NULL, ") + `=NULL`); err != nil {
		t.Fatal(err)
	}
	mustImport(t, db)
	sameRows(t, "the same file read again", rowsOf(t, db, newerColumns...), newerRows)
}

func TestHostileStepCacheAndEstimateCellsAreRefusedByName(t *testing.T) {
	recs := readCSV(t, exportStep)
	header, call, refused := recs[0], recs[2], recs[4]
	at := map[string]int{}
	for i, h := range header {
		at[h] = i
	}
	bad := map[string][]string{
		// The gateway writes these two on every row, and an empty one would
		// read as an older export or as a call.
		"x_step":      {"", " ", "-1", "1.5", "one", "9223372036854775808"},
		"x_cost_only": {"", "1", "yes", "tru", "=true"},
		// The two words are printed later, so they are held to the printed-name rule.
		"x_reasoning_basis": {"=1+1", "re\x07ported", "re\u200bported", strings.Repeat("r", 33)},
		"x_price_mode":      {"@standard", "stan\ndard", strings.Repeat("m", 33)},
	}
	for _, c := range []string{"x_cache_read_tokens", "x_cache_write_tokens", "x_cache_write_1h_tokens", "x_reasoning_tokens",
		"x_tool_result_tokens_est", "x_tool_result_new_tokens_est", "x_tool_result_count"} {
		bad[c] = []string{"-1", "1.5", "NULL", "1e3", "0x10", "9223372036854775808"}
	}
	try := func(t *testing.T, row []string) (string, int) {
		t.Helper()
		dir := t.TempDir()
		writeFocusFile(t, dir, "focus.csv", writeCSV(t, [][]string{header, row}))
		msg, db, err := importFrom(t, dir)
		if err != nil {
			t.Fatal(err)
		}
		return msg, countWhere(t, db, `1=1`)
	}
	for column, values := range bad {
		for _, v := range values {
			row := append([]string(nil), call...)
			row[at[column]] = v
			if msg, n := try(t, row); n != 0 || !strings.Contains(msg, column) {
				t.Errorf("%s = %q: %d row(s) kept, want it refused by name:\n%s", column, v, n, msg)
			}
		}
	}
	// A refusal spends nothing and a charge is money: one row cannot be both.
	row := append([]string(nil), refused...)
	row[at["x_cost_only"]] = "true"
	if msg, n := try(t, row); n != 0 || !strings.Contains(msg, "x_cost_only") {
		t.Errorf("a blocked row that says it is a charge was kept (%d):\n%s", n, msg)
	}
	// The inclusive bounds are fine.
	row = append([]string(nil), call...)
	row[at["x_step"]], row[at["x_cost_only"]] = " 9223372036854775807 ", "FALSE"
	row[at["x_price_mode"]], row[at["x_cache_read_tokens"]] = strings.Repeat("m", 32), "9223372036854775807"
	if msg, n := try(t, row); n != 1 {
		t.Errorf("values at their bounds were refused:\n%s", msg)
	}
}

// A large installation is upgraded at start, before anything is served. The
// size is 50,000 rows in an ordinary run and what COSTCREW_UPGRADE_ROWS names
// otherwise; the figure for a million is in docs/invariants/119.md.
func TestALargeStoreIsUpgradedInPlace(t *testing.T) {
	n := 50_000
	if s := os.Getenv("COSTCREW_UPGRADE_ROWS"); s != "" {
		if _, err := fmt.Sscanf(s, "%d", &n); err != nil {
			t.Fatal(err)
		}
	}
	st := openFocusStore(t)
	db := st.DB()
	if _, err := db.Exec(schemaBeforeStep); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i < ?)
		INSERT INTO ai_calls(file_sha256,row_no,ts,day,team,agent,run_id,provider,model,tokens_in,tokens_out,
			billed_microusd,blocked,basis,key_id,block_reason,identity_reason,door,price_basis,pii_findings)
		SELECT 'big', i, printf('2026-12-29T%02d:%02d:%02d.%03dZ', i/3600000%24, i/60000%60, i/1000%60, i%1000),
			'2026-12-29', 'lab', 'agent://home.example/lab/'||(i%50), 'run-'||(i/20), 'AWS', 'm', 100, 10, 7, 0,
			'settled', 'k', '', '', 'main', 'known', '' FROM n`, n); err != nil {
		t.Fatal(err)
	}
	for start := 1; start <= 2; start++ {
		t0 := time.Now()
		if err := EnsureFocusSchema(db); err != nil {
			t.Fatal(err)
		}
		t.Logf("start %d over %d rows: %s", start, n, time.Since(t0).Round(time.Millisecond))
		var rows, micros, unknown int
		if err := db.QueryRow(`SELECT COUNT(*), SUM(billed_microusd), SUM(step IS NULL AND cost_only IS NULL) FROM ai_calls`).
			Scan(&rows, &micros, &unknown); err != nil {
			t.Fatal(err)
		}
		if rows != n || micros != 7*n || unknown != n {
			t.Errorf("start %d: %d rows, %d micros, %d of unknown step; want %d, %d and %d", start, rows, micros, unknown, n, 7*n, n)
		}
	}
	// A run's rows are read in step order through the new index.
	rows, err := db.Query(`EXPLAIN QUERY PLAN SELECT step FROM ai_calls WHERE run_id='run-7' ORDER BY step`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan strings.Builder
	for rows.Next() {
		var a, b, c int
		var d string
		if err := rows.Scan(&a, &b, &c, &d); err != nil {
			t.Fatal(err)
		}
		plan.WriteString(d + "\n")
	}
	if p := plan.String(); !strings.Contains(p, "ai_calls_run") || strings.Contains(p, "TEMP B-TREE") {
		t.Errorf("a run in step order is not read through ai_calls_run:\n%s", p)
	}
}

func TestTheAWSReconciliationCountsNoCallForACharge(t *testing.T) {
	db, _ := curStore(t, theBill(), nil)
	importCUR(t, db)
	if _, err := db.Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,team,agent,run_id,provider,model,
		tokens_in,tokens_out,billed_microusd,blocked,basis,door,cost_only)
		VALUES('charge',1,'2026-12-10T21:30:00.000Z','2026-12-10','lab',?,'r7-c','AWS','amazon.nova-2-lite-v1:0',
		0,0,30,0,'settled','bedrock',1)`, agentA); err != nil {
		t.Fatal(err)
	}
	rec, err := ReconcileAWS(db, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if a := awsRow(t, rec, agentA, "amazon.nova-2-lite-v1:0"); a.GatewayMicros != 1080 || a.GatewayCalls != 2 {
		t.Errorf("runner-a with a guardrail charge of 30 micros: %d micros over %d calls, want 1080 over the same 2",
			a.GatewayMicros, a.GatewayCalls)
	}
}

// A charge the gateway priced at its fallback rate is an estimate kept out of
// spend, so the sentence neither calls it spend nor leaves its money unsaid.
func TestAFallbackPricedChargeIsNamedAndNotCalledSpend(t *testing.T) {
	recs := readCSV(t, exportStep)
	for i, h := range recs[0] {
		if h != "x_price_basis" {
			continue
		}
		for _, r := range recs[1:] {
			if strings.Contains(strings.Join(r, ","), "Amazon Bedrock Guardrails") {
				r[i] = "fallback"
			}
		}
	}
	dir := t.TempDir()
	writeFocusFile(t, dir, "focus.csv", writeCSV(t, recs))
	st := openFocusStore(t)
	configureFocus(t, st.DB(), dir)
	msg := mustImport(t, st.DB())
	if want := "Charges with no call of their own (0.01) were priced at a basis other than the gateway's price book"; !strings.Contains(msg, want) {
		t.Errorf("the sentence does not say %q:\n%s", want, msg)
	}
	if strings.Contains(msg, "it is spend") {
		t.Errorf("the sentence calls a fallback estimate spend:\n%s", msg)
	}
}
