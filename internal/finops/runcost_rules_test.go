package finops_test

// Invariant 123, the model's side: money by kind of token that is not known is
// never a zero, and a row whose parts do not hold together is not split.

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/finops"
)

func mustExec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	res, err := db.Exec(q, args...)
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		t.Fatalf("nothing changed: %s", q)
	}
}

func TestAComponentSaysHowManyOfItsTokensItsMoneyCovers(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(runCostDir, "export-1.5.csv"))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := os.ReadFile(filepath.Join(runCostDir, "export-default.csv"))
	if err != nil {
		t.Fatal(err)
	}
	db := outcomeDB(t)
	// The same runs the next day, from a file with no money by kind.
	importFolder(t, db, map[string][]byte{"a-1.5.csv": data,
		"b-default.csv": bytes.ReplaceAll(plain, []byte("2026-11-02T"), []byte("2026-11-03T"))})
	c := breakdown(t, db, "run-components")
	for key, want := range map[string]finops.Covered{
		"input": {Tokens: 2 * 6731, Known: 6731}, "output": {Tokens: 2 * 1027, Known: 1027},
		"cache_read": {Tokens: 2 * 8192, Known: 8192}, "cache_write_1h": {Tokens: 2000, Known: 1000},
	} {
		if got := c.Component(key).Measured; got != want {
			t.Errorf("%s: the measured amount covers %+v, want %+v", key, got, want)
		}
	}
	g := breakdown(t, db, "run-gaps").Component("output")
	if g.Estimated != (finops.Covered{Tokens: 200, Known: 100}) || g.Measured.Tokens != g.Tokens-200 {
		t.Errorf("run-gaps output covers %+v measured and %+v estimated of %d", g.Measured, g.Estimated, g.Tokens)
	}
	only := breakdown(t, runCostExport(t, "export-default.csv"), "run-components").Component("input")
	if only.Measured != (finops.Covered{Tokens: 6731}) {
		t.Errorf("the default export: %+v, want 6731 tokens and none with money by kind", only.Measured)
	}
}

func TestARowWhosePartsDoNotHoldTogetherIsNotSplit(t *testing.T) {
	const first = ` WHERE run_id='run-components' AND ts='2026-11-02T09:00:00Z'`
	for name, set := range map[string]string{
		"parts that miss the amount":    `in_microusd=in_microusd+1`,
		"an hour larger than the write": `cache_write_1h_microusd=cache_write_microusd+50`,
		"a negative hour":               `cache_write_1h_microusd=-1`,
		"parts that wrap to the amount": `in_microusd=9223372036854775807, cache_read_microusd=9223372036854775807, cache_write_microusd=0, cache_write_1h_microusd=0, out_microusd=billed_microusd+2`,
	} {
		db := runCostExport(t, "export-1.5.csv")
		before := breakdown(t, db, "run-components")
		mustExec(t, db, `UPDATE ai_calls SET `+set+first)
		c := breakdown(t, db, "run-components")
		sumsUp(t, c)
		if got := int64(c.Component("unsplit").Cost); got != 8658 {
			t.Errorf("%s: %d not split, want the row's whole 8658", name, got)
		}
		if c.Component("cache_write_5m").Cost < 0 || c.Component("input").Cost < 0 {
			t.Errorf("%s: a negative component", name)
		}
		if c.Tools.PricedCalls != before.Tools.PricedCalls-1 {
			t.Errorf("%s: %d calls price the tool results, want %d: this row's parts are not used", name,
				c.Tools.PricedCalls, before.Tools.PricedCalls-1)
		}
	}
	db := runCostExport(t, "export-1.5.csv")
	mustExec(t, db, `UPDATE ai_calls SET cache_write_1h_tokens=cache_write_tokens+4`+first)
	c := breakdown(t, db, "run-components")
	if a, b := c.Component("cache_write_5m").Tokens, c.Component("cache_write_1h").Tokens; a != 0 || b != 4096 {
		t.Errorf("an hour of more tokens than were written: %d and %d, want 0 and the 4096 written", a, b)
	}
}

func TestATokenCountThatDoesNotFitIsRefused(t *testing.T) {
	db := runCostExport(t, "export-1.5.csv")
	mustExec(t, db, `UPDATE ai_calls SET tokens_in=?, cache_read_tokens=? WHERE run_id='run-components' AND ts='2026-11-02T09:00:05Z'`,
		int64(math.MaxInt64), int64(math.MaxInt64))
	if _, _, err := finops.RunBreakdown(db, "run-components"); err == nil {
		t.Error("two counts of 2^63-1 were added")
	}
}

func TestToolResultsAreNeverMoreThanTheWholeInput(t *testing.T) {
	db := runCostExport(t, "export-1.5.csv")
	mustExec(t, db, `UPDATE ai_calls SET tool_result_tokens_est=99999999 WHERE run_id='run-components' AND ts='2026-11-02T09:00:05Z'`)
	mustExec(t, db, `UPDATE ai_calls SET tool_result_tokens_est=0 WHERE run_id='run-components' AND ts<>'2026-11-02T09:00:05Z'
		AND tool_result_tokens_est IS NOT NULL`)
	var in int64
	if err := db.QueryRow(`SELECT in_microusd+cache_read_microusd+cache_write_microusd FROM ai_calls
		WHERE run_id='run-components' AND ts='2026-11-02T09:00:05Z'`).Scan(&in); err != nil {
		t.Fatal(err)
	}
	if c := breakdown(t, db, "run-components"); c.Tools.Cost == nil || *c.Tools.Cost != in {
		t.Errorf("tool results cost %s, want the whole input of that call, %d", optional(c.Tools.Cost), in)
	}
}

func TestARunSaysWhichOfItsMoneyIsAnEstimateOfTheGateway(t *testing.T) {
	c := breakdown(t, runCostExport(t, "export-1.5.csv"), "run-gaps")
	if c.SettledAtEstimate != 2 {
		t.Errorf("%d amounts settled at the gateway's estimate, want 2", c.SettledAtEstimate)
	}
	db := runCostExport(t, "export-1.5.csv")
	before := breakdown(t, db, "run-components")
	mustExec(t, db, `UPDATE ai_calls SET price_basis='fallback' WHERE run_id='run-components' AND ts='2026-11-02T09:00:05Z'`)
	after := breakdown(t, db, "run-components")
	if before.Tools.FallbackCalls != 0 || after.Tools.FallbackCalls != 1 {
		t.Errorf("fallback-priced calls in the tool estimate: %d and then %d, want 0 and 1", before.Tools.FallbackCalls, after.Tools.FallbackCalls)
	}
}

func TestARunsSpanIsItsCallsByTheirInstant(t *testing.T) {
	db := outcomeDB(t,
		// 01:00 at +05:00 is 20:00 the day before, though its text is the last.
		row{run: "r1", ts: "2026-11-03T01:00:00+05:00", micros: 1}, row{run: "r1", ts: "2026-11-02T22:00:00Z", micros: 1},
		row{run: "r1", ts: "2026-11-04T09:00:00Z", micros: 1, charge: true, step: 1},
		row{run: "r2", ts: "2026-11-04T09:00:00Z", micros: 1, charge: true, step: 1})
	if c := breakdown(t, db, "r1"); c.First != "2026-11-03T01:00:00+05:00" || c.Last != "2026-11-02T22:00:00Z" {
		t.Errorf("r1 runs from %s to %s", c.First, c.Last)
	}
	if c := breakdown(t, db, "r2"); c.First != "2026-11-04T09:00:00Z" || c.Last != c.First {
		t.Errorf("a run of one charge: %s to %s, want its own instant", c.First, c.Last)
	}
}

func TestARunOfDotsHasALinkABrowserKeeps(t *testing.T) {
	// A browser folds "..", and "%2E%2E" too, before it asks.
	for id, want := range map[string]string{".": "/ai/runs/dots?run=.", "..": "/ai/runs/dots?run=..", "...": "/ai/runs/...", "a/b": "/ai/runs/a%2Fb"} {
		if got := (finops.RunRow{RunID: id}).Href(); got != want {
			t.Errorf("run %q links to %s, want %s", id, got, want)
		}
	}
}

// Every copied file is the one its origin has.
func TestThePublishedRunCostSetIsTheOneItsHashesName(t *testing.T) {
	line := regexp.MustCompile(`(?m)^([0-9a-f]{64})  (\S+)$`)
	seen := map[string]bool{}
	for _, list := range []string{"SHA256SUMS", "SOURCE"} {
		text, err := os.ReadFile(filepath.Join(runCostDir, list))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range line.FindAllStringSubmatch(string(text), -1) {
			data, err := os.ReadFile(filepath.Join(runCostDir, m[2]))
			if err != nil {
				t.Fatal(err)
			}
			if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != m[1] {
				t.Errorf("%s is not the file %s names", m[2], list)
			}
			seen[m[2]] = true
		}
	}
	entries, err := os.ReadDir(runCostDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if n := e.Name(); !seen[n] && !strings.Contains("README.md SHA256SUMS SOURCE", n) {
			t.Errorf("%s has no hash", n)
		}
	}
}
