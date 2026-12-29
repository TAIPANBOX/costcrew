package connectors

// Invariant 120: the gateway's FOCUS 1.5 file is read call by call, and says of
// a call what the default export says of it.
//
// Both pairs of files are what the gateway's own `focus-export` wrote of one
// trace, once in each shape (testdata/tokenfuse-focus-both-shapes.SOURCE and
// internal/finops/testdata/parity/SOURCE say from which commit). The published
// pair is 19 calls and charges with one agent. The wide pair is every kind of
// row a trace can hold: five token kinds, one microdollar over five kinds, a
// call from before the cache columns, a call without usage, three guardrail
// charges, seven calls that were never sent, a fallback price, names a
// spreadsheet would run as a formula, and three calls this reader refuses.

import (
	"compress/gzip"
	"database/sql"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const (
	publishedDefault = "../finops/testdata/parity/export-default.csv"
	published15      = "../finops/testdata/parity/export-1.5.csv"
	wideDefault      = "testdata/tokenfuse-focus-both-shapes-default.csv"
	wide15           = "testdata/tokenfuse-focus-both-shapes-1.5.csv"
)

var bothShapes = []struct {
	name, def, f15 string
	calls          int
	micros         int64
}{
	{"published", publishedDefault, published15, 19, 6_527_752},
	{"wide", wideDefault, wide15, 34, 12_345_696_125},
}

// sharedColumns is everything of a row the two shapes have in common, which is
// every column but the cache counts and the money by token kind.
var sharedColumns = []string{"ts", "day", "team", "agent", "run_id", "parent_run_id", "provider", "model",
	"tokens_in", "tokens_out", "billed_microusd", "blocked", "basis", "outcome", "tool_calls", "invoice_id",
	"key_id", "block_reason", "identity_reason", "door", "price_basis", "pii_findings", "step",
	"reasoning_tokens", "reasoning_basis", "cost_only", "price_mode", "tool_result_tokens_est",
	"tool_result_new_tokens_est", "tool_result_count", "call_key"}

func fileText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// folderOf is a folder that holds these files, name then content.
func folderOf(t *testing.T, nameThenContent ...string) string {
	t.Helper()
	dir := t.TempDir()
	for i := 0; i < len(nameThenContent); i += 2 {
		writeFocusFile(t, dir, nameThenContent[i], nameThenContent[i+1])
	}
	return dir
}

func imported(t *testing.T, dir string) (string, *sql.DB) {
	t.Helper()
	msg, db, err := importFrom(t, dir)
	if err != nil {
		t.Fatalf("Import: %v (%s)", err, msg)
	}
	return msg, db
}

// inOrder reads columns of every row, sorted by what they say, because the two
// shapes number their rows differently.
func inOrder(t *testing.T, db *sql.DB, from string, columns ...string) []string {
	t.Helper()
	q := make([]string, len(columns))
	for i, c := range columns {
		q[i] = "COALESCE(quote(" + c + "),'NULL')"
	}
	rows, err := db.Query(`SELECT ` + strings.Join(q, "||'|'||") + ` AS r FROM ` + from + ` ORDER BY r`)
	if err != nil {
		t.Fatal(err)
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

func totalMicros(t *testing.T, db *sql.DB) (rows int, micros int64) {
	t.Helper()
	if err := db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(billed_microusd),0) FROM ai_calls`).Scan(&rows, &micros); err != nil {
		t.Fatal(err)
	}
	return rows, micros
}

var ledgerColumns = []string{"source", "day", "service", "team", "category", "billed_cents", "quantity", "unit",
	"meter", "model", "invoice_id", "provenance"}

func sameStores(t *testing.T, what string, got, want *sql.DB) {
	t.Helper()
	sameRows(t, what+": ai_calls", inOrder(t, got, "ai_calls", sharedColumns...), inOrder(t, want, "ai_calls", sharedColumns...))
	sameRows(t, what+": the daily ledger", inOrder(t, got, "charges", ledgerColumns...), inOrder(t, want, "charges", ledgerColumns...))
	who := []string{"source", "team", "service", "day_start", "day_end", "agent", "confidence"}
	sameRows(t, what+": attribution", inOrder(t, got, "attribution", who...), inOrder(t, want, "attribution", who...))
}

func TestTheSameTraceReadFromEitherShapeIsTheSame(t *testing.T) {
	for _, p := range bothShapes {
		t.Run(p.name, func(t *testing.T) {
			defMsg, def := imported(t, copyIntoDir(t, p.def))
			msg, db := imported(t, copyIntoDir(t, p.f15))
			for what, s := range map[string]*sql.DB{"default": def, "1.5": db} {
				if rows, micros := totalMicros(t, s); rows != p.calls || micros != p.micros {
					t.Errorf("the %s file: %d calls and %d micro-dollars, want %d and %d", what, rows, micros, p.calls, p.micros)
				}
			}
			sameStores(t, "the 1.5 file against the default one", db, def)
			// What the import says, but for the name of the cost and the sentence
			// about the shape.
			from := func(s string) string {
				_, rest, _ := strings.Cut(s, " total ")
				_, rest, _ = strings.Cut(rest, ".")
				return rest
			}
			_, after, ok := strings.Cut(from(msg), "what the gateway charged its own ledger, because BilledCost is 0 in that shape.")
			if !ok {
				t.Fatalf("the import does not say how the file was read:\n%s", msg)
			}
			rest := from(defMsg)
			if p.name == "wide" {
				// The refusals name their own row and column.
				after, _, _ = strings.Cut(after, " 3 rows refused")
				rest, _, _ = strings.Cut(rest, " 3 rows refused")
				for _, m := range []string{msg, defMsg} {
					if !strings.Contains(m, " 3 rows refused: ") || !strings.HasSuffix(m, " Refused rows carry 0.006600, which is in no figure here. 1 refused row gives no amount in USD that could be added up.") {
						t.Errorf("the refusals and their money are not named:\n%s", m)
					}
				}
			}
			if after != rest {
				t.Errorf("the two imports are told differently:\n1.5     %s\ndefault %s", after, rest)
			}
		})
	}
}

func TestTheSameTraceExportedBothWaysIsCountedOnce(t *testing.T) {
	for _, p := range bothShapes {
		for _, names := range [][2]string{{"a.csv", "z.csv"}, {"z.csv", "a.csv"}} {
			t.Run(p.name+", 1.5 as "+names[0], func(t *testing.T) {
				_, def := imported(t, copyIntoDir(t, p.def))
				_, alone := imported(t, copyIntoDir(t, p.f15))
				dir := folderOf(t, names[0], fileText(t, p.f15), names[1], fileText(t, p.def))
				msg, db := imported(t, dir)
				for i := 1; i <= 3; i++ {
					if rows, micros := totalMicros(t, db); rows != p.calls || micros != p.micros {
						t.Errorf("import %d of both files: %d calls and %d micro-dollars, want %d and %d", i, rows, micros, p.calls, p.micros)
					}
					sameStores(t, fmt.Sprintf("import %d of both files", i), db, def)
					// The copy kept is the one that parts its money by token kind.
					sameRows(t, "money by kind", inOrder(t, db, "ai_calls", append([]string{"call_key"}, kindColumns...)...),
						inOrder(t, alone, "ai_calls", append([]string{"call_key"}, kindColumns...)...))
					if n := countWhere(t, db, `cost_source IS NULL`); n != 0 {
						t.Errorf("import %d kept %d rows of the default file", i, n)
					}
					msg = mustImport(t, db)
				}
				if !strings.Contains(msg, "total recorded cost.") || !strings.Contains(msg, "appeared in more than one export of the same trace") {
					t.Errorf("the sentence does not say that the files overlap:\n%s", msg)
				}
			})
		}
	}
}

// A default export added after the 1.5 file, and a 1.5 file added after the
// default one: each import finds the other already in the store.
func TestAnExportAddedLaterInTheOtherShapeAddsNothing(t *testing.T) {
	for _, first := range []string{wideDefault, wide15} {
		second := map[string]string{wideDefault: wide15, wide15: wideDefault}[first]
		dir := copyIntoDir(t, first)
		_, db := imported(t, dir)
		writeFocusFile(t, dir, "later.csv", fileText(t, second))
		mustImport(t, db)
		_, want := imported(t, copyIntoDir(t, wideDefault))
		sameStores(t, second+" after "+first, db, want)
		if n := countWhere(t, db, `cost_source IS NULL`); n != 0 {
			t.Errorf("%s after %s: %d rows are the default file's", second, first, n)
		}
	}
}

var kindColumns = []string{"in_microusd", "cache_read_microusd", "cache_write_microusd", "cache_write_1h_microusd",
	"out_microusd", "cache_read_tokens", "cache_write_tokens", "cache_write_1h_tokens", "cost_source"}

func TestACallOfFiveKindRowsIsOneCallWithItsCostSummedOnce(t *testing.T) {
	_, db := imported(t, copyIntoDir(t, wide15))
	at := func(run string) string {
		var out []string
		for _, r := range inOrder(t, db, "ai_calls WHERE run_id='"+run+"'",
			append([]string{"tokens_in", "tokens_out", "billed_microusd"}, kindColumns...)...) {
			out = append(out, strings.ReplaceAll(r, "'", ""))
		}
		return strings.Join(out, " and ")
	}
	for run, want := range map[string]string{
		// 10 in, 300 read, 1000 written of which 600 for an hour, 20 out.
		"run-five":      "10|20|1840|10|30|1700|1200|100|300|1000|600|gateway-ledger",
		"run-one-micro": "10|20|1|0|0|1|1|0|300|1000|600|gateway-ledger",
		// The input of a trace from before the cache columns: whether any of it
		// was cached is unknown, and so is what the cached part cost.
		"run-old": "100|20|200|100|NULL|NULL|NULL|100|NULL|NULL|NULL|gateway-ledger",
		// A cost with no count is under no kind.
		"run-estimated": "0|0|700|NULL|NULL|NULL|NULL|NULL|NULL|NULL|NULL|gateway-ledger",
		// A call that was never sent took no tokens, and there is no cache count.
		"run-hold":      "0|0|0|0|NULL|NULL|NULL|0|NULL|NULL|NULL|gateway-ledger",
		"run-read-only": "0|0|520|0|520|0|0|0|500|0|0|gateway-ledger",
		// No input at all: the file cannot say whether the counts were known.
		"run-output-only": "0|50|510|0|NULL|NULL|NULL|510|NULL|NULL|NULL|gateway-ledger",
	} {
		if got := at(run); got != want {
			t.Errorf("%s:\n got %s\nwant %s", run, got, want)
		}
	}
	// The kinds add up to the call, wherever there are kinds.
	if n := countWhere(t, db, `in_microusd IS NOT NULL AND billed_microusd <>
		in_microusd + COALESCE(cache_read_microusd,0) + COALESCE(cache_write_microusd,0) + out_microusd`); n != 0 {
		t.Errorf("%d calls whose kinds do not add up to their cost", n)
	}
	if n := countWhere(t, db, `in_microusd IS NULL`); n != 5 {
		t.Errorf("%d rows with no money by kind, want 5: one call without usage, three guardrail charges, one call with no count", n)
	}
}

// -------------------------------------------------------------------- refusals

// grid is a 1.5 file as a table a test can edit by column name.
type grid struct {
	t    *testing.T
	recs [][]string
	raw  string // what stands after the last row
}

func grid15(t *testing.T, path string) *grid { return &grid{t: t, recs: readCSV(t, path)} }

func (g *grid) col(name string) int {
	g.t.Helper()
	for i, h := range g.recs[0] {
		if h == name {
			return i
		}
	}
	g.t.Fatalf("the file has no column %s", name)
	return -1
}

// set writes a cell of data row n, counted from 1.
func (g *grid) set(row int, name, value string) *grid {
	g.t.Helper()
	g.recs[row][g.col(name)] = value
	return g
}

func (g *grid) drop(names ...string) *grid {
	for _, n := range names {
		at := g.col(n)
		for i, r := range g.recs {
			g.recs[i] = append(append([]string{}, r[:at]...), r[at+1:]...)
		}
	}
	return g
}

func (g *grid) add(name, value string) *grid {
	for i, r := range g.recs {
		if i == 0 {
			g.recs[i] = append(r, name)
		} else {
			g.recs[i] = append(r, value)
		}
	}
	return g
}

func (g *grid) cut(row int) *grid {
	g.recs = append(g.recs[:row:row], g.recs[row+1:]...)
	return g
}

// unsold empties what a row says it is the cost of.
func (g *grid) unsold(row int) *grid {
	return g.set(row, "SkuPriceDetails", "").set(row, "ConsumedQuantity", "").set(row, "ConsumedUnit", "")
}

func (g *grid) text() string { return writeCSV(g.t, g.recs) + g.raw }

const asked15 = `"TokenDirection":"Input"`

// Rows 1 and 2 of the published file are one call, 3 and 4 the next; the last
// rows are other calls, so a refusal in the middle has rows before it to undo.
func TestA15FileOfAnotherShapeIsRefusedWholeWithTheReason(t *testing.T) {
	kinds := func(old, new string) func(*grid) {
		return func(g *grid) {
			at := g.col("SkuPriceDetails")
			if !strings.Contains(g.recs[3][at], old) {
				g.t.Fatalf("row 3 has no %s", old)
			}
			g.recs[3][at] = strings.Replace(g.recs[3][at], old, new, 1)
		}
	}
	for name, c := range map[string]struct {
		edit func(*grid)
		want string
	}{
		"the older shape, before the call parts": {func(g *grid) {
			g.drop("x_call_part", "x_call_parts", "x_cost_source", "x_step", "x_cost_only")
		}, "TokenFuse 1.38"},
		"the parts left out with --columns": {func(g *grid) { g.drop("x_call_part", "x_call_parts") },
			"missing required column(s): x_call_part, x_call_parts. `tokenfuse focus-export --spec 1.5` without --columns"},
		"both shapes in one header": {func(g *grid) { g.add("ProviderName", "AWS") }, "both shapes"},
		"a column named twice":      {func(g *grid) { g.add("EffectiveCost", "9") }, "names EffectiveCost twice"},
		"no price basis":            {func(g *grid) { g.drop("x_price_basis") }, "missing required column(s): x_price_basis"},
		"no cost source":            {func(g *grid) { g.drop("x_cost_source") }, "missing required column(s): x_cost_source"},
		"no effective cost":         {func(g *grid) { g.drop("EffectiveCost") }, "missing required column(s): EffectiveCost"},
		"the cost of another source": {func(g *grid) { g.set(4, "x_cost_source", "provider-invoice") },
			`row 4: x_cost_source "provider-invoice"`},
		"a billed amount":        {func(g *grid) { g.set(4, "BilledCost", "0.535555") }, `row 4: BilledCost "0.535555" is not 0`},
		"a tiny billed amount":   {func(g *grid) { g.set(4, "BilledCost", "0.0000001") }, "is not 0"},
		"no billed amount":       {func(g *grid) { g.set(4, "BilledCost", "") }, `BilledCost "" is not 0`},
		"another currency":       {func(g *grid) { g.set(4, "BillingCurrency", "EUR") }, `row 4: currency "EUR"`},
		"a correction":           {func(g *grid) { g.set(4, "ChargeClass", "Correction") }, `ChargeClass "Correction"`},
		"a purchase":             {func(g *grid) { g.set(4, "ChargeCategory", "Purchase") }, `ChargeCategory "Purchase"`},
		"a row lost":             {func(g *grid) { g.cut(4) }, "row 4: x_call_part 1 of 2 where 2 of 2 comes next"},
		"the first row lost":     {func(g *grid) { g.cut(3) }, "row 3: x_call_part 2 of 2 where a call begins"},
		"a row twice":            {func(g *grid) { g.recs = append(g.recs[:5:5], g.recs[4:]...) }, "row 5: x_call_part 2 of 2 where a call begins"},
		"the file cut in a call": {func(g *grid) { g.recs = g.recs[:4] }, "ends inside a call: row 3 is part 1 of 2"},
		"parts that change":      {func(g *grid) { g.set(4, "x_call_parts", "3") }, "row 4: x_call_part 2 of 3 where 2 of 2 comes next"},
		"no parts":               {func(g *grid) { g.set(3, "x_call_parts", "0") }, `row 3: x_call_parts "0"`},
		"more parts than kinds":  {func(g *grid) { g.set(3, "x_call_parts", "6") }, `row 3: x_call_parts "6"`},
		"a part that is no number": {func(g *grid) { g.set(3, "x_call_part", "one") },
			`row 3: x_call_part "one"`},
		"two runs in a call":     {func(g *grid) { g.set(4, "x_run_id", "run-other") }, "row 4: x_run_id is not that of row 3"},
		"two steps in a call":    {func(g *grid) { g.set(4, "x_step", "9") }, "row 4: x_step is not that of row 3"},
		"two instants in a call": {func(g *grid) { g.set(4, "ChargePeriodStart", "2026-11-02T09:00:06Z") }, "row 4: ChargePeriodStart is not"},
		"two agents in a call":   {func(g *grid) { g.set(4, "PrincipalId", "agent://example.test/other") }, "row 4: PrincipalId is not"},
		"two units in a call":    {func(g *grid) { g.set(4, "x_unit", "other") }, "row 4: x_unit is not"},
		"two bases in a call":    {func(g *grid) { g.set(4, "x_price_basis", "fallback") }, "row 4: x_price_basis is not"},
		"a kind twice":           {func(g *grid) { g.set(4, "SkuPriceDetails", g.recs[3][g.col("SkuPriceDetails")]) }, "row 4: a second row of uncached input"},
		"an unknown direction":   {kinds(asked15, `"TokenDirection":"Thinking"`), "row 3: SkuPriceDetails names a kind of token this reader does not know"},
		"no direction":           {kinds(asked15, `"x":"y"`), "does not know"},
		"an unknown cache action": {kinds(`"Uncached"`, `"Evict"`),
			"does not know"},
		"an unknown lifetime": {kinds(`"Uncached"`, `"Write","x_CacheTtl":"24h"`), "does not know"},
		"a write with no lifetime": {kinds(`"Uncached"`, `"Write"`),
			"does not know"},
		"a direction in another case": {kinds(`"TokenDirection"`, `"tokendirection"`), "does not know"},
		"a direction that is no text": {kinds(`"TokenDirection":"Input"`, `"TokenDirection":1`), "does not know"},
		"details that are not JSON":   {func(g *grid) { g.set(3, "SkuPriceDetails", "{") }, "row 3: SkuPriceDetails is not a JSON object"},
		"a kind and no quantity":      {func(g *grid) { g.set(3, "ConsumedQuantity", "") }, "row 3: SkuPriceDetails and ConsumedQuantity"},
		"a quantity and no kind":      {func(g *grid) { g.set(3, "SkuPriceDetails", "") }, "row 3: SkuPriceDetails and ConsumedQuantity"},
		"a quantity of something else": {func(g *grid) { g.set(3, "ConsumedUnit", "1000 Tokens") },
			`row 3: ConsumedUnit "1000 Tokens"`},
		"a negative quantity":       {func(g *grid) { g.set(3, "ConsumedQuantity", "-1") }, `row 3: ConsumedQuantity "-1"`},
		"half a token":              {func(g *grid) { g.set(3, "ConsumedQuantity", "0.5") }, `row 3: ConsumedQuantity "0.5"`},
		"no tokens beside others":   {func(g *grid) { g.set(3, "ConsumedQuantity", "0") }, "row 3: ConsumedQuantity 0"},
		"a cost that is no amount":  {func(g *grid) { g.set(3, "EffectiveCost", "free") }, `row 3: EffectiveCost "free"`},
		"no cost":                   {func(g *grid) { g.set(3, "EffectiveCost", "") }, `row 3: EffectiveCost ""`},
		"a cost finer than a micro": {func(g *grid) { g.set(3, "EffectiveCost", "0.8911121") }, "more than six decimals"},
		"a cost that does not fit":  {func(g *grid) { g.set(3, "EffectiveCost", "9223372036854.775807") }, "too large"},
		"a cost no number holds":    {func(g *grid) { g.set(3, "EffectiveCost", "99999999999999999999") }, "too large"},
		"a quote left open":         {func(g *grid) { g.raw = "\n\"0" }, "after row 39: "},
		"a charge that has tokens":  {func(g *grid) { g.set(3, "x_cost_only", "true") }, "row 3: x_cost_only is true and the row counts tokens"},
		"no kind beside a kind":     {func(g *grid) { g.unsold(4) }, "row 4: a row with no quantity beside others"},
		"unknown input beside cached": {func(g *grid) { g.replace(33, `"TokenCacheAction":"Uncached",`, "") },
			"row 33: input of unknown cache state in a call that says what was cached"},
		"more tokens than a number holds": {func(g *grid) {
			// The two lifetimes of a cache write are one count.
			g.set(33, "ConsumedQuantity", "9223372036854775807").set(34, "ConsumedQuantity", "9223372036854775807")
			g.replace(33, `"Uncached"`, `"Write","x_CacheTtl":"5m"`).replace(34, `"Read"`, `"Write","x_CacheTtl":"1h"`)
			g.set(35, "SkuPriceDetails", g.recs[1][g.col("SkuPriceDetails")])
		}, "row 33: more tokens than can be counted"},
		"one kind paid back":         {func(g *grid) { g.set(3, "EffectiveCost", "-0.000001") }, "row 4: a call with an amount below zero and one above"},
		"a refusal neither way":      {func(g *grid) { g.set(3, "x_blocked", "no") }, `row 3: x_blocked "no"`},
		"a charge neither way":       {func(g *grid) { g.set(3, "x_cost_only", "") }, `row 3: x_cost_only ""`},
		"the tool calls twice":       {func(g *grid) { g.set(3, "x_tool_calls", "1") }, "row 4: x_tool_calls is on two rows of one call"},
		"the estimate on two rows":   {func(g *grid) { g.set(3, "x_tool_result_count", "2").set(4, "x_tool_result_count", "2") }, "row 4: x_tool_result_count is on two rows"},
		"a row of another width":     {func(g *grid) { g.recs[4] = g.recs[4][:60] }, "row 4: 60 field(s), header has 62"},
		"a cost on a call not sent":  {func(g *grid) { g.unsent().set(notSent, "EffectiveCost", "0.000001") }, "no tokens and a cost"},
		"a call not sent, in cached": {func(g *grid) { g.unsent().replace(notSent, `"Uncached"`, `"Read"`) }, "ConsumedQuantity 0"},
	} {
		t.Run(name, func(t *testing.T) {
			g := grid15(t, published15)
			c.edit(g)
			// The default file of the same trace stands beside it and is read.
			dir := folderOf(t, "a15.csv", g.text())
			msg, db := imported(t, dir)
			if !strings.Contains(msg, " 1 file not read: a15.csv: ") || !strings.Contains(msg, c.want) {
				t.Errorf("want one file not read, saying %q:\n%s", c.want, msg)
			}
			if rows, micros := totalMicros(t, db); rows != 0 || micros != 0 {
				t.Errorf("%d rows and %d micro-dollars of a refused file were stored", rows, micros)
			}
			if n := len(inOrder(t, db, "charges WHERE provenance IS NOT NULL", "day")); n != 0 {
				t.Errorf("%d rows of the daily ledger come from a refused file", n)
			}
			// A check without importing says the same.
			if dry, err := check(db); err != nil || !strings.Contains(dry, c.want) {
				t.Errorf("the connector's test does not name the reason (%v):\n%s", err, dry)
			}
		})
	}
}

// check is the connector's test: it reads the folder and writes nothing.
func check(db *sql.DB) (string, error) {
	msg, _, err := Test(db, "tokenfuse-focus", func(string) string { return "" })
	return msg, err
}

// notSent is the row of the published file that is a refused call: one row of
// no tokens at no cost.
const notSent = 17

func (g *grid) unsent() *grid {
	g.t.Helper()
	if q := g.recs[notSent][g.col("ConsumedQuantity")]; q != "0" {
		g.t.Fatalf("row %d is not the call that was never sent: ConsumedQuantity %q", notSent, q)
	}
	return g
}

func (g *grid) replace(row int, old, new string) *grid {
	at := g.col("SkuPriceDetails")
	if !strings.Contains(g.recs[row][at], old) {
		g.t.Fatalf("row %d has no %s", row, old)
	}
	g.recs[row][at] = strings.Replace(g.recs[row][at], old, new, 1)
	return g
}

// A refused 1.5 file takes nothing away from the default one beside it.
func TestARefused15FileLeavesTheDefaultOneCounted(t *testing.T) {
	g := grid15(t, published15).set(39, "BilledCost", "1")
	msg, db := imported(t, folderOf(t, "a.csv", fileText(t, publishedDefault), "b.csv", g.text()))
	_, want := imported(t, copyIntoDir(t, publishedDefault))
	sameStores(t, "beside a refused file", db, want)
	if !strings.Contains(msg, "total BilledCost.") || strings.Contains(msg, "FOCUS 1.5 shape,") {
		t.Errorf("the sentence speaks of a file that was not read:\n%s", msg)
	}
}

// The same calls refused in either shape, each named with its row and the
// column of its own file, and the rest of the file is kept.
func TestACallRefusedInOneShapeIsRefusedInTheOther(t *testing.T) {
	msg, _ := imported(t, copyIntoDir(t, wide15))
	for _, want := range []string{
		`x_unit "=evil" begins with "=", which a spreadsheet opens as a formula`,
		"no agent: PrincipalId and ResourceId are both empty",
		`EffectiveCost "-0.000005" is negative`,
		"1 call the gateway refused (1 identity_mismatch) names no agent and no key",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("want %q in:\n%s", want, msg)
		}
	}
	g := grid15(t, published15)
	g.set(3, "CredentialId", "'=key").set(4, "CredentialId", "'=key")
	msg, db := imported(t, folderOf(t, "a.csv", g.text()))
	if !strings.Contains(msg, "a.csv row 3: CredentialId") || !strings.Contains(msg, "Refused rows carry 2.005003, which is in no figure here.") {
		t.Errorf("the refused call is not named by its first row, its column and its money:\n%s", msg)
	}
	if rows, micros := totalMicros(t, db); rows != 18 || micros != 6_527_752-2_005_003 {
		t.Errorf("%d calls and %d micro-dollars beside the refused one", rows, micros)
	}
}

// The gateway marks text cells only, so an apostrophe on a number is not its.
func TestAMarkOnANumberIsNotTakenOff(t *testing.T) {
	for _, c := range []string{"x_step", "x_reasoning_tokens", "x_tool_calls", "x_tool_result_tokens_est",
		"x_tool_result_new_tokens_est", "x_tool_result_count"} {
		g := grid15(t, published15)
		g.set(3, "x_tool_calls", "").set(4, "x_tool_calls", "")
		g.set(3, c, "'1")
		if c == "x_step" {
			g.set(4, c, "'1")
		}
		msg, db := imported(t, folderOf(t, "a.csv", g.text()))
		if rows, _ := totalMicros(t, db); rows != 18 || !strings.Contains(msg, "a.csv row 3: "+c+" \"'1\"") {
			t.Errorf("%s with a mark was read as a number: %d calls\n%s", c, rows, msg)
		}
	}
}

// What the refused rows carry is said once however many files hold the call,
// as an accepted call is counted once.
func TestTheMoneyOfARefusedCallIsSaidOnceAcrossFiles(t *testing.T) {
	window := func(path string, from, to int) string {
		h, calls := callsOf(t, path)
		recs := [][]string{h}
		for _, c := range calls[from:to] {
			recs = append(recs, c...)
		}
		return writeCSV(t, recs)
	}
	noStep := grid15(t, wideDefault)
	noStep.drop("x_step", "x_cost_only", "x_price_mode", "x_tool_result_tokens_est", "x_tool_result_new_tokens_est", "x_tool_result_count")
	def, f15, old := fileText(t, wideDefault), fileText(t, wide15), noStep.text()
	once := []string{" 3 rows refused: ", " Refused rows carry 0.006600, which is in no figure here. 1 refused row gives no amount",
		" 1 call the gateway refused (1 identity_mismatch)"}
	for name, files := range map[string][]string{
		"both shapes":                          {"a.csv", def, "b.csv", f15},
		"both shapes, the other order":         {"a.csv", f15, "b.csv", def},
		"overlapping windows, default":         {"a.csv", window(wideDefault, 0, 29), "b.csv", window(wideDefault, 16, 38)},
		"overlapping windows, 1.5":             {"a.csv", window(wide15, 0, 28), "b.csv", window(wide15, 10, 38)},
		"overlapping windows, one of each":     {"a.csv", window(wide15, 0, 28), "b.csv", window(wideDefault, 10, 38)},
		"an export from before the step":       {"a.csv", old, "b.csv", def},
		"an export from before the step, last": {"a.csv", def, "b.csv", old},
		"three exports, that one between":      {"a.csv", f15, "b.csv", old, "c.csv", def},
		"three exports, that one first":        {"a.csv", old, "b.csv", f15, "c.csv", def},
	} {
		dir := folderOf(t, files...)
		msg, db := imported(t, dir)
		dry, err := check(db)
		if err != nil {
			t.Fatal(err)
		}
		for what, m := range map[string]string{"import": msg, "import again": mustImport(t, db), "check": strings.Replace(dry, "would be refused", "refused", 1)} {
			for _, w := range once {
				if !strings.Contains(m, w) {
					t.Errorf("%s, %s: want %q in:\n%s", name, what, w, m)
				}
			}
		}
	}

	// Alike in everything but in one file they are two calls, as two accepted
	// ones are; the same file in the other shape adds none.
	twice := func(path string) string {
		h, calls := callsOf(t, path)
		recs := [][]string{h}
		for _, c := range append(calls, calls[26]) {
			recs = append(recs, c...)
		}
		return writeCSV(t, recs)
	}
	msg, _ := imported(t, folderOf(t, "a.csv", def, "b.csv", twice(wide15), "c.csv", twice(wideDefault)))
	if !strings.Contains(msg, " 4 rows refused: ") || !strings.Contains(msg, "carry 0.010700,") {
		t.Errorf("two calls alike in one file are not both named:\n%s", msg)
	}
	// The step tells them apart wherever it is known.
	other := grid15(t, wideDefault)
	other.set(27, "x_step", "4")
	msg, _ = imported(t, folderOf(t, "a.csv", def, "b.csv", other.text()))
	if !strings.Contains(msg, " 4 rows refused: ") || !strings.Contains(msg, "carry 0.010700,") {
		t.Errorf("two refused steps are named as one:\n%s", msg)
	}
	// Two doors are two gateways.
	st := openFocusStore(t)
	if err := Save(st.DB(), "tokenfuse-focus", map[string]string{"path": folderOf(t, "a.csv", def), OpenAIPathInput: folderOf(t, "a.csv", def)}); err != nil {
		t.Fatal(err)
	}
	if msg = mustImport(t, st.DB()); !strings.Contains(msg, " 6 rows refused: ") || !strings.Contains(msg, "carry 0.013200,") {
		t.Errorf("a call refused at each of two doors is named once:\n%s", msg)
	}
	// A broken row is one row in two copies of the file too, and a refused file
	// has no say: what it named is still to be named by the next.
	ragged := def + "1,2,3\n"
	msg, _ = imported(t, folderOf(t, "a.csv", ragged, "b.csv", ragged+"\n4,5\n", "0.csv", f15+"x\n", "d.csv", f15))
	if !strings.Contains(msg, " 5 rows refused: ") || !strings.Contains(msg, "carry 0.006600,") {
		t.Errorf("broken rows are named by the copy:\n%s", msg)
	}
}

func TestAProvidersOwn15FileIsNotTheGateways(t *testing.T) {
	file := "BilledCost,BillingCurrency,ChargePeriodStart,EffectiveCost,ServiceProviderName,ServiceName\n" +
		"5,USD,2026-12-01T00:00:00Z,5,AWS,Bedrock\n"
	msg, db := imported(t, folderOf(t, "cur.csv", file))
	if !strings.Contains(msg, "1 file not read") || !strings.Contains(msg, "x_cost_source") {
		t.Errorf("a provider's file is not refused as one:\n%s", msg)
	}
	assertNoRows(t, db)
}

// The gateway's file describes the calls a provider bills, so a reader of
// provider bills must not take it for one.
func TestNoBillReaderTakesTheGateways15File(t *testing.T) {
	for _, id := range []string{"aws-data-exports", "gcp-billing-export", "azure-focus"} {
		db := openFocusStore(t).DB()
		if err := Save(db, id, map[string]string{"path": copyIntoDir(t, published15), "provider_names": "Example Provider"}); err != nil {
			t.Fatal(err)
		}
		msg, err := Import(db, id, false, ImportOptions{})
		if err != nil {
			msg += err.Error()
		}
		if !strings.Contains(msg, "ProviderName") {
			t.Errorf("%s does not refuse the gateway's file by the column it lacks:\n%s", id, msg)
		}
		if n := countRowsOf(t, db, "charges"); n != 0 {
			t.Errorf("%s made %d charges of the gateway's file", id, n)
		}
	}
}

func countRowsOf(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// ------------------------------------------------------------------ text cells

// marked is the gateway's text_cell (tokenfuse crates/gateway/src/focusexport.rs),
// written again here so the rule can be tried on more than a file holds.
func marked(s string) string {
	opens := func(rest string) bool {
		if strings.ContainsAny(rest[:1], "\t\r\n") {
			return true
		}
		rest = strings.TrimLeft(rest, " \t\r\n\"\u200b\ufeff")
		for _, p := range []string{"=", "+", "-", "@", "\uff1d", "\uff0b", "\uff0d", "\uff20"} {
			if strings.HasPrefix(rest, p) {
				return true
			}
		}
		return false
	}
	var b strings.Builder
	starts := true
	for i, r := range s {
		if starts && (r == '\'' || opens(s[i:])) {
			b.WriteByte('\'')
		}
		b.WriteRune(r)
		starts = strings.ContainsRune(";|\t\r\n", r)
	}
	return b.String()
}

func TestAMarkedCellIsReadBackAsItsValue(t *testing.T) {
	for in, want := range map[string]string{
		"run-1": "run-1", "'=1": "=1", "''=1": "'=1", "a;'=1;b": "a;=1;b", "a;''b": "a;'b", "it's": "it's",
		"": "", "'": "", "''": "'", "'\t'=1": "\t=1", "'@cf/meta/llama": "@cf/meta/llama", "a|'-b": "a|-b",
	} {
		if got := unmark(in); got != want {
			t.Errorf("unmark(%q) = %q, want %q", in, got, want)
		}
	}
	const pieces = "'';;||\t\r\n=+-@ab \""
	rng := rand.New(rand.NewSource(120))
	for i := 0; i < 20_000; i++ {
		b := make([]byte, rng.Intn(9))
		for j := range b {
			b[j] = pieces[rng.Intn(len(pieces))]
		}
		if got := unmark(marked(string(b))); got != string(b) {
			t.Fatalf("%q is written %q and read back %q", b, marked(string(b)), got)
		}
	}
}

func TestNamesASpreadsheetWouldRunAreKeptWhole(t *testing.T) {
	_, db := imported(t, copyIntoDir(t, wide15))
	for what, n := range map[string]int{
		`run_id='=1+1' AND agent='=agent' AND outcome='@done' AND parent_run_id='-parent' AND provider='+Seller'`: 1,
		`run_id='''quoted' AND team='north;=south'`:                                                               1,
		`run_id='a;=1;''b' AND key_id='team|''ci'`:                                                                1,
		`run_id='=padded'`:                       1,
		"run_id='a\t-b\n+c'":                     1,
		`model='@cf/meta/llama-3.1-8b-instruct'`: 1,
		"model='odd\nmodel'":                     1,
		`model LIKE '''%' OR agent LIKE '''%'`:   0,
	} {
		if got := countWhere(t, db, what); got != n {
			t.Errorf("%d rows where %s, want %d", got, what, n)
		}
	}
}

// ------------------------------------------------------------- partial windows

// callsOf splits a file into its header and the text of each call, by run and
// step and instant, in the file's order.
func callsOf(t *testing.T, path string) (header []string, calls [][][]string) {
	t.Helper()
	recs := readCSV(t, path)
	part := -1
	for i, h := range recs[0] {
		if h == "x_call_part" {
			part = i
		}
	}
	for _, r := range recs[1:] {
		if part < 0 || r[part] == "1" {
			calls = append(calls, nil)
		}
		calls[len(calls)-1] = append(calls[len(calls)-1], r)
	}
	return recs[0], calls
}

// Exports of overlapping windows, in both shapes and in any order: the store
// holds every call some file has, once.
func TestAnyMixOfWindowsInBothShapesHoldsEachCallOnce(t *testing.T) {
	defHeader, defCalls := callsOf(t, publishedDefault)
	h15, calls15 := callsOf(t, published15)
	if len(defCalls) != len(calls15) {
		t.Fatalf("%d calls in one file and %d in the other", len(defCalls), len(calls15))
	}
	cost := func(call [][]string, header []string) (micros int64) {
		for i, h := range header {
			if h == "EffectiveCost" { // equal to BilledCost in the default file
				for _, r := range call {
					n, err := strconv.ParseInt(strings.Replace(r[i], ".", "", 1), 10, 64)
					if err != nil {
						t.Fatal(err)
					}
					micros += n
				}
			}
		}
		return micros
	}
	for seed := int64(0); seed < 40; seed++ {
		rng := rand.New(rand.NewSource(seed))
		dir := t.TempDir()
		held := map[int]bool{}
		for f := 0; f < 2+rng.Intn(4); f++ {
			from := rng.Intn(len(defCalls))
			to := from + 1 + rng.Intn(len(defCalls)-from)
			header, calls := defHeader, defCalls
			if rng.Intn(2) == 0 {
				header, calls = h15, calls15
			}
			recs := [][]string{header}
			for i := from; i < to; i++ {
				held[i] = true
				recs = append(recs, calls[i]...)
			}
			writeFocusFile(t, dir, fmt.Sprintf("%c%d.csv", 'a'+rng.Intn(26), f), writeCSV(t, recs))
		}
		var micros int64
		for i := range held {
			micros += cost(defCalls[i], defHeader)
		}
		_, db := imported(t, dir)
		mustImport(t, db)
		if rows, got := totalMicros(t, db); rows != len(held) || got != micros {
			t.Fatalf("seed %d: %d calls and %d micro-dollars, want %d and %d", seed, rows, got, len(held), micros)
		}
	}
}

// Two calls of one run alike in the second, the model, the tokens and the cost
// are two steps, and a window that ends between them must not lose one.
func TestTwoStepsAlikeInEverythingElseAreTwoCallsAcrossFiles(t *testing.T) {
	split := func(path string) (string, string) {
		h, calls := callsOf(t, path)
		run := -1
		for i, n := range h {
			if n == "x_run_id" {
				run = i
			}
		}
		var twins [][][]string
		for _, c := range calls {
			if c[0][run] == "run-twins" {
				twins = append(twins, c)
			}
		}
		if len(twins) != 2 {
			t.Fatalf("%d twins in %s", len(twins), path)
		}
		one := func(c [][]string) string { return writeCSV(t, append([][]string{h}, c...)) }
		return one(twins[0]), one(twins[1])
	}
	firstDef, secondDef := split(wideDefault)
	first15, second15 := split(wide15)
	for name, dir := range map[string]string{
		"two windows of the 1.5 file":     folderOf(t, "a.csv", first15, "b.csv", second15),
		"two windows of the default file": folderOf(t, "a.csv", firstDef, "b.csv", secondDef),
		"one of each":                     folderOf(t, "a.csv", firstDef, "b.csv", second15),
		"one of each, and both again":     folderOf(t, "a.csv", firstDef, "b.csv", second15, "c.csv", fileText(t, wide15)),
	} {
		_, db := imported(t, dir)
		mustImport(t, db)
		if got := inOrder(t, db, "ai_calls WHERE run_id='run-twins'", "step", "billed_microusd"); len(got) != 2 {
			t.Errorf("%s: kept %v, want step 1 and step 2 at 500 each", name, got)
		}
	}
}

// ---------------------------------------------------------------- the sentence

func TestTheImportSaysWhichCostA15FileCarries(t *testing.T) {
	msg, _ := imported(t, copyIntoDir(t, published15))
	for _, want := range []string{
		"19 rows, 1 distinct agent, 6.53 total EffectiveCost.",
		"1 file is in the gateway's FOCUS 1.5 shape, 39 rows read as 19 calls and charges: the cost is its EffectiveCost, " +
			"what the gateway charged its own ledger, because BilledCost is 0 in that shape.",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("want %q in:\n%s", want, msg)
		}
	}
	if strings.Contains(msg, "total BilledCost") {
		t.Errorf("a total of BilledCost would be 0:\n%s", msg)
	}
}

// The check that writes nothing cannot leave a copy out, and says so.
func TestACheckOfBothShapesSaysThatItsTotalHoldsACallTwice(t *testing.T) {
	db := openFocusStore(t).DB()
	configureFocus(t, db, folderOf(t, "a.csv", fileText(t, publishedDefault), "b.csv", fileText(t, published15)))
	msg, err := check(db)
	if err != nil {
		t.Fatal(err)
	}
	want := "This check adds every file up whole: a call that is in two of them is in this total twice, and an import counts it once."
	if !strings.Contains(msg, want) {
		t.Errorf("want %q in:\n%s", want, msg)
	}
	configureFocus(t, db, copyIntoDir(t, published15))
	if msg, err = check(db); err != nil || strings.Contains(msg, "This check adds") {
		t.Errorf("one file cannot overlap (%v):\n%s", err, msg)
	}
}

func TestA15FileIsReadCompressedToo(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "export.csv.gz"))
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	if _, err := gz.Write([]byte(fileText(t, wide15))); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	_, db := imported(t, dir)
	_, want := imported(t, copyIntoDir(t, wideDefault))
	sameStores(t, "the compressed file", db, want)
}
