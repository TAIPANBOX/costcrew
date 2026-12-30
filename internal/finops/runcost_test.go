package finops_test

// Invariant 123: a run shows its cost by component, with what the gateway
// measured, what is an estimate and what is allocated from the cloud bill
// standing apart, and the allocated sums equal to the bill to the micro-dollar.

import (
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/finops"
	"github.com/TAIPANBOX/costcrew/internal/money"
)

const runCostDir = "testdata/run-cost"

const cloudHeader = "BilledCost,BillingCurrency,ChargeCategory,ChargePeriodStart,ChargePeriodEnd," +
	"ProviderName,ServiceName,SubAccountId,ResourceId,SkuMeter,ConsumedQuantity,ConsumedUnit,Tags\n"

// bill is one cloud FOCUS row: the amount, the day, the service, the meter and
// the agent tag ("" for an untagged row).
type bill struct {
	amount, day, service, meter, agent, category string
	// effective is EffectiveCost, "-!" for an empty cell; end is the day the
	// charge period ends, for a row longer than one.
	effective, end string
}

func billCSV(rows ...bill) string {
	out, withEffective := cloudHeader, false
	for _, b := range rows {
		withEffective = withEffective || b.effective != ""
	}
	if withEffective {
		out = "EffectiveCost," + out
	}
	for i, b := range rows {
		category := b.category
		if category == "" {
			category = "Usage"
		}
		tags := ""
		if b.agent != "" {
			j, _ := json.Marshal(map[string]string{"agent": b.agent})
			tags = `"` + strings.ReplaceAll(string(j), `"`, `""`) + `"`
		}
		if withEffective {
			out += strings.TrimPrefix(b.effective, "-!") + ","
		}
		end := b.day + "T23:00:00Z"
		if b.end != "" {
			end = b.end + "T00:00:00Z"
		}
		out += b.amount + ",USD," + category + "," + b.day + "T00:00:00Z," + end + ",AWS," + b.service +
			",111122223333,i-" + strconv.Itoa(i) + "," + b.meter + ",1.5,GB-Hours," + tags + "\n"
	}
	return out
}

const testComponentMap = "compute=Amazon EC2; memory=AWS Fargate|GB-*; storage=Amazon S3; tools=Amazon API Gateway"

func importBill(t *testing.T, db *sql.DB, dir string) {
	t.Helper()
	if err := connectors.Save(db, "aws-data-exports",
		map[string]string{"path": dir, "component_map": testComponentMap}); err != nil {
		t.Fatal(err)
	}
	if _, err := connectors.Import(db, "aws-data-exports", false, connectors.ImportOptions{}); err != nil {
		t.Fatal(err)
	}
}

func billDir(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// call is one gateway call of a run, for the split.
func call(run, agent, ts string) row { return row{run: run, agent: agent, ts: ts, micros: 100} }

func allocated(t *testing.T, db *sql.DB, run, component string) money.Micros {
	t.Helper()
	c, found, err := finops.RunBreakdown(db, run)
	if err != nil || !found {
		t.Fatalf("run %s: found %v, %v", run, found, err)
	}
	var sum money.Micros
	for _, a := range c.Allocated {
		if a.Component == component {
			sum += a.Amount
		}
	}
	return sum
}

func unallocated(t *testing.T, db *sql.DB) []string {
	t.Helper()
	a, err := finops.AllocateCloud(db)
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, u := range a.Unallocated {
		out = append(out, u.Agent+" "+u.Day+" "+u.Component+" "+strconv.FormatInt(int64(u.Amount), 10))
	}
	sort.Strings(out)
	return out
}

func TestComputeForAnAgentDayIsSplitAcrossItsRunsAndSumsExactly(t *testing.T) {
	db := outcomeDB(t,
		call("r10", "a1", "2026-11-02T09:00:00Z"), call("r10", "a1", "2026-11-02T09:00:10Z"),
		call("r30", "a1", "2026-11-02T10:00:00Z"), call("r30", "a1", "2026-11-02T10:00:30Z"),
		call("r60", "a1", "2026-11-02T11:00:00Z"), call("r60", "a1", "2026-11-02T11:01:00Z"),
		call("other", "a2", "2026-11-02T11:00:00Z"))
	importBill(t, db, billDir(t, "b.csv", billCSV(bill{amount: "1.000001", day: "2026-11-02",
		service: "Amazon EC2", meter: "BoxUsage", agent: "a1"})))
	got := []money.Micros{allocated(t, db, "r10", "compute"), allocated(t, db, "r30", "compute"),
		allocated(t, db, "r60", "compute")}
	want := []money.Micros{100000, 300000, 600001}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("shares %v, want %v", got, want)
			break
		}
	}
	if sum := got[0] + got[1] + got[2]; sum != 1000001 {
		t.Errorf("shares add up to %d, the bill says 1000001", sum)
	}
	if n := allocated(t, db, "other", "compute"); n != 0 {
		t.Errorf("another agent's run got %d of a1's compute", n)
	}
	if u := unallocated(t, db); len(u) != 0 {
		t.Errorf("unallocated %v, want none", u)
	}
}

func TestADayWithCloudCostAndNoRunStaysUnallocated(t *testing.T) {
	db := outcomeDB(t, call("r1", "a1", "2026-11-02T09:00:00Z"),
		// A call with no run id is in no run.
		call("", "a1", "2026-11-03T09:00:00Z"))
	importBill(t, db, billDir(t, "b.csv", billCSV(
		bill{amount: "2", day: "2026-11-03", service: "Amazon EC2", agent: "a1"},
		bill{amount: "3", day: "2026-11-02", service: "Amazon S3", agent: "nobody"})))
	want := []string{"a1 2026-11-03 compute 2000000", "nobody 2026-11-02 storage 3000000"}
	if got := unallocated(t, db); !equalStrings(got, want) {
		t.Errorf("unallocated %v, want %v", got, want)
	}
	if n := allocated(t, db, "r1", "compute") + allocated(t, db, "r1", "storage"); n != 0 {
		t.Errorf("r1 got %d micro-dollars of another day or agent", n)
	}
}

func equalStrings(a, b []string) bool {
	return strings.Join(a, "\n") == strings.Join(b, "\n")
}

func TestARunAcrossMidnightAndARunOfOneCallAreSplitByTheirDaysOwnTime(t *testing.T) {
	db := outcomeDB(t,
		// 23:00 to 01:00: one hour on each day.
		call("night", "a1", "2026-11-02T23:00:00Z"), call("night", "a1", "2026-11-03T01:00:00Z"),
		// 30 minutes on the first day, and one call, counted as one second, on the second.
		call("day", "a1", "2026-11-02T10:00:00Z"), call("day", "a1", "2026-11-02T10:30:00Z"),
		call("one", "a1", "2026-11-03T10:00:00Z"))
	importBill(t, db, billDir(t, "b.csv", billCSV(
		bill{amount: "0.90", day: "2026-11-02", service: "Amazon EC2", agent: "a1"},
		bill{amount: "0.003601", day: "2026-11-03", service: "Amazon EC2", agent: "a1"})))
	// Day one: night 3600 s, day 1800 s, so two thirds and one third of 0.90.
	// Day two: night 3600 s, one 1 s, so 3601 micro-dollars are 3600 and 1.
	for run, want := range map[string]money.Micros{"night": 600000 + 3600, "day": 300000, "one": 1} {
		if got := allocated(t, db, run, "compute"); got != want {
			t.Errorf("%s got %d, want %d", run, got, want)
		}
	}
}

func TestTwoRowsOfOneDayAddUpCreditsComeOffAndAReImportChangesNothing(t *testing.T) {
	db := outcomeDB(t,
		call("r1", "a1", "2026-11-02T09:00:00Z"), call("r1", "a1", "2026-11-02T09:00:01Z"),
		call("r2", "a1", "2026-11-02T10:00:00Z"), call("r2", "a1", "2026-11-02T10:00:02Z"))
	dir := billDir(t, "b.csv", billCSV(
		bill{amount: "0.000004", day: "2026-11-02", service: "Amazon EC2", agent: "a1"},
		bill{amount: "0.000006", day: "2026-11-02", service: "Amazon EC2", agent: "a1"},
		bill{amount: "-0.000003", day: "2026-11-02", service: "Amazon S3", agent: "a1", category: "Credit"},
		bill{amount: "-0.000001", day: "2026-11-02", service: "AWS Fargate", meter: "GB-Hours", agent: "a1"},
		// A fee and a tax are not what a run used.
		bill{amount: "5", day: "2026-11-02", service: "Amazon EC2", agent: "a1", category: "Purchase"},
		bill{amount: "6", day: "2026-11-02", service: "Amazon EC2", agent: "a1", category: "Tax"}))
	for i := 0; i < 2; i++ {
		importBill(t, db, dir)
		if got := []money.Micros{allocated(t, db, "r1", "compute"), allocated(t, db, "r2", "compute")}; got[0] != 3 || got[1] != 7 {
			t.Errorf("import %d: compute %v, want [3 7]", i, got)
		}
		if got := []money.Micros{allocated(t, db, "r1", "storage"), allocated(t, db, "r2", "storage")}; got[0] != -1 || got[1] != -2 {
			t.Errorf("import %d: a credit split %v, want [-1 -2]", i, got)
		}
		if got := []money.Micros{allocated(t, db, "r1", "memory"), allocated(t, db, "r2", "memory")}; got[0] != 0 || got[1] != -1 {
			t.Errorf("import %d: a negative remainder %v, want [0 -1]", i, got)
		}
	}
}

func TestAnUnmappedOrUntaggedRowIsInNoRunAndATagSpelledDifferentlyIsItsOwn(t *testing.T) {
	db := outcomeDB(t,
		call("r1", "Support-Bot", "2026-11-02T09:00:00Z"),
		call("r2", "support-bot", "2026-11-02T09:00:00Z"))
	importBill(t, db, billDir(t, "b.csv", billCSV(
		bill{amount: "1", day: "2026-11-02", service: "Amazon EC2", agent: "support-bot"},
		bill{amount: "2", day: "2026-11-02", service: "Amazon EC2", agent: "Support-Bot"},
		bill{amount: "4", day: "2026-11-02", service: "Amazon EC2", agent: "support_bot"},
		bill{amount: "8", day: "2026-11-02", service: "Amazon EC2"},
		bill{amount: "16", day: "2026-11-02", service: "Amazon Unmapped", agent: "support-bot"},
		bill{amount: "32", day: "2026-11-02", service: "AWS Fargate", meter: "vCPU-Hours", agent: "support-bot"})))
	if got := allocated(t, db, "r1", "compute"); got != 2000000 {
		t.Errorf("Support-Bot's run got %d, want 2000000", got)
	}
	if got := allocated(t, db, "r2", "compute"); got != 1000000 {
		t.Errorf("support-bot's run got %d, want 1000000", got)
	}
	want := []string{"support_bot 2026-11-02 compute 4000000"}
	if got := unallocated(t, db); !equalStrings(got, want) {
		t.Errorf("unallocated %v, want %v", got, want)
	}
	for _, run := range []string{"r1", "r2"} {
		c, _, err := finops.RunBreakdown(db, run)
		if err != nil {
			t.Fatal(err)
		}
		if len(c.Allocated) != 1 {
			t.Errorf("%s has %d allocated lines, want the compute one only: %v", run, len(c.Allocated), c.Allocated)
		}
	}
}

func TestAnAllocationTooLargeToAddUpIsRefused(t *testing.T) {
	db := outcomeDB(t, call("r1", "a1", "2026-11-02T09:00:00Z"))
	importBill(t, db, billDir(t, "b.csv", billCSV(bill{amount: "1", day: "2026-11-02", service: "Amazon EC2", agent: "a1"})))
	if _, err := db.Exec(`INSERT INTO cloud_focus_rows(connector,file_sha256,row_no,path,day,service,category,
		billed_microusd,agent,component) VALUES('aws-data-exports','x',1,'x','2026-11-02','Amazon EC2','Usage',?,'a1','compute')`,
		int64(math.MaxInt64)); err != nil {
		t.Fatal(err)
	}
	if _, err := finops.AllocateCloud(db); !errors.Is(err, finops.ErrTooLarge) {
		t.Errorf("AllocateCloud: %v, want ErrTooLarge", err)
	}
	if c := breakdown(t, db, "r1"); !c.CloudRefused || len(c.Allocated) != 0 || c.WithAllocated != 100 {
		t.Errorf("the run's page: refused %v, %v allocated, %d in all, want its own 100 alone", c.CloudRefused, c.Allocated, c.WithAllocated)
	}
}

func TestAnUnknownRunHasNoPage(t *testing.T) {
	db := outcomeDB(t, call("r1", "a1", "2026-11-02T09:00:00Z"))
	for _, run := range []string{"r2", ""} {
		if _, found, err := finops.RunBreakdown(db, run); found || err != nil {
			t.Errorf("run %q: found %v, %v", run, found, err)
		}
	}
}

// ------------------------------------------------- the published fixture

type runCostAnswer struct {
	RunID      string `json:"run_id"`
	Cost       int64  `json:"cost_microusd"`
	Calls      int    `json:"calls"`
	Sent       int    `json:"sent_calls"`
	Blocked    int    `json:"blocked_calls"`
	Charges    int    `json:"guardrail_charges"`
	Fallback   int    `json:"fallback_priced_calls"`
	Components map[string]struct {
		Cost   int64  `json:"cost_microusd"`
		Tokens *int64 `json:"tokens"`
	} `json:"components"`
	Tools struct {
		Cost     *int64 `json:"cost_microusd_est"`
		Tokens   *int64 `json:"tokens_est"`
		New      *int64 `json:"new_tokens_est"`
		Resent   *int64 `json:"resent_tokens_est"`
		Results  *int64 `json:"results"`
		Sent     int    `json:"sent_calls"`
		Measured int    `json:"measured_calls"`
		Priced   int    `json:"priced_calls"`
	} `json:"tool_results_estimate"`
}

func publishedRuns(t *testing.T) []runCostAnswer {
	t.Helper()
	var out []runCostAnswer
	for _, name := range []string{"expected.json", "expected-no-estimate.json", "expected-gaps.json"} {
		data, err := os.ReadFile(filepath.Join(runCostDir, name))
		if err != nil {
			t.Fatal(err)
		}
		var p runCostAnswer
		if err := json.Unmarshal(data, &p); err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

func runCostExport(t *testing.T, name string) *sql.DB {
	t.Helper()
	db := outcomeDB(t)
	data, err := os.ReadFile(filepath.Join(runCostDir, name))
	if err != nil {
		t.Fatal(err)
	}
	importFolder(t, db, map[string][]byte{name: data})
	return db
}

func breakdown(t *testing.T, db *sql.DB, run string) finops.RunCost {
	t.Helper()
	c, found, err := finops.RunBreakdown(db, run)
	if err != nil || !found {
		t.Fatalf("run %s: found %v, %v", run, found, err)
	}
	return c
}

// sumsUp is the rule the page keeps: the components are the measured cost, to
// the micro-dollar, with the fallback-priced estimate beside them.
func sumsUp(t *testing.T, c finops.RunCost) {
	t.Helper()
	var measured, estimated money.Micros
	for _, part := range c.Components {
		measured += part.Cost
		estimated += part.Fallback
	}
	if measured != c.Measured || estimated != c.Estimated {
		t.Errorf("%s: components add up to %d and %d estimated, the run says %d and %d",
			c.RunID, measured, estimated, c.Measured, c.Estimated)
	}
}

func optional(n *int64) string {
	if n == nil {
		return "unknown"
	}
	return strconv.FormatInt(*n, 10)
}

func TestTheModelComponentsMatchThePublishedRunCostFixture(t *testing.T) {
	db := runCostExport(t, "export-1.5.csv")
	for _, p := range publishedRuns(t) {
		c := breakdown(t, db, p.RunID)
		sumsUp(t, c)
		if total := int64(c.Measured + c.Estimated); total != p.Cost {
			t.Errorf("%s: cost %d, published %d", p.RunID, total, p.Cost)
		}
		if c.Calls != p.Calls || c.SentCalls != p.Sent || c.BlockedCalls != p.Blocked ||
			c.GuardrailCharges != p.Charges || c.FallbackCalls != p.Fallback {
			t.Errorf("%s: %d calls, %d sent, %d blocked, %d charges, %d fallback; published %d %d %d %d %d", p.RunID,
				c.Calls, c.SentCalls, c.BlockedCalls, c.GuardrailCharges, c.FallbackCalls,
				p.Calls, p.Sent, p.Blocked, p.Charges, p.Fallback)
		}
		for key, want := range p.Components {
			part := c.Component(key)
			if got := int64(part.Cost + part.Fallback); got != want.Cost {
				t.Errorf("%s %s: %d micro-dollars, published %d", p.RunID, key, got, want.Cost)
			}
			if want.Tokens != nil && part.Tokens != *want.Tokens {
				t.Errorf("%s %s: %d tokens, published %d", p.RunID, key, part.Tokens, *want.Tokens)
			}
		}
		if part := c.Component("unsplit"); part.Cost+part.Fallback != 0 {
			t.Errorf("%s: %d micro-dollars not split, from a file that says every kind", p.RunID, part.Cost+part.Fallback)
		}
		got := c.Tools
		for name, pair := range map[string][2]string{
			"cost_microusd_est": {optional(got.Cost), optional(p.Tools.Cost)},
			"tokens_est":        {optional(got.Tokens), optional(p.Tools.Tokens)},
			"new_tokens_est":    {optional(got.New), optional(p.Tools.New)},
			"resent_tokens_est": {optional(got.Resent), optional(p.Tools.Resent)},
			"results":           {optional(got.Results), optional(p.Tools.Results)},
		} {
			if pair[0] != pair[1] {
				t.Errorf("%s %s: %s, published %s", p.RunID, name, pair[0], pair[1])
			}
		}
		if got.SentCalls != p.Tools.Sent || got.MeasuredCalls != p.Tools.Measured || got.PricedCalls != p.Tools.Priced {
			t.Errorf("%s coverage %d/%d/%d, published %d/%d/%d", p.RunID, got.SentCalls, got.MeasuredCalls,
				got.PricedCalls, p.Tools.Sent, p.Tools.Measured, p.Tools.Priced)
		}
	}
}

func TestARunFromTheDefaultExportShowsItsTokensAndLeavesItsMoneyUnsplit(t *testing.T) {
	db := runCostExport(t, "export-default.csv")
	for _, p := range publishedRuns(t) {
		c := breakdown(t, db, p.RunID)
		sumsUp(t, c)
		if c.HasKindMoney {
			t.Errorf("%s: the default export has no money by kind of token", p.RunID)
		}
		for key, want := range p.Components {
			if key == "guardrail" || key == "unmetered" {
				if got := int64(c.Component(key).Cost + c.Component(key).Fallback); got != want.Cost {
					t.Errorf("%s %s: %d, published %d", p.RunID, key, got, want.Cost)
				}
				continue
			}
			part := c.Component(key)
			if part.Cost != 0 || part.Fallback != 0 {
				t.Errorf("%s %s: money %d from a file that carries none by kind", p.RunID, key, part.Cost+part.Fallback)
			}
			if want.Tokens != nil && part.Tokens != *want.Tokens {
				t.Errorf("%s %s: %d tokens, published %d", p.RunID, key, part.Tokens, *want.Tokens)
			}
		}
		if total := int64(c.Measured + c.Estimated); total != p.Cost {
			t.Errorf("%s: cost %d, published %d", p.RunID, total, p.Cost)
		}
		if c.Tools.Cost != nil {
			t.Errorf("%s: a tool result cost of %d with no input cost to share", p.RunID, *c.Tools.Cost)
		}
	}
}

func TestAnEstimateIsNeverInsideTheMeasuredTotal(t *testing.T) {
	db := runCostExport(t, "export-1.5.csv")
	// run-gaps has a call priced at the fallback rate (0.045001 of its 0.114778)
	// and run-components has a tool-result estimate of 0.004881.
	gaps := breakdown(t, db, "run-gaps")
	if gaps.Estimated != 45001 || gaps.Measured != 114778-45001 {
		t.Errorf("run-gaps measured %d and estimated %d, want %d and 45001", gaps.Measured, gaps.Estimated, 114778-45001)
	}
	importBill(t, db, billDir(t, "b.csv", billCSV(bill{amount: "0.5", day: "2026-11-02",
		service: "Amazon EC2", agent: "agent://example.test/support-bot"})))
	c := breakdown(t, db, "run-components")
	if c.Measured != 31539 {
		t.Errorf("measured %d, want 31539: nothing allocated and nothing estimated is in it", c.Measured)
	}
	if c.AllocatedTotal <= 0 || c.WithAllocated != c.Measured+c.AllocatedTotal {
		t.Errorf("with allocated %d, want measured %d plus allocated %d", c.WithAllocated, c.Measured, c.AllocatedTotal)
	}
	g := breakdown(t, db, "run-gaps")
	if g.WithAllocated != g.Measured+g.AllocatedTotal {
		t.Errorf("run-gaps with allocated %d holds the fallback estimate", g.WithAllocated)
	}
}

// ------------------------------------------------- an existing installation

func TestAStoreFromBeforeTheCloudColumnsKeepsItsRows(t *testing.T) {
	db := bareDB(t)
	for _, q := range []string{
		`CREATE TABLE cloud_focus_rows(connector TEXT NOT NULL, file_sha256 TEXT NOT NULL, row_no INTEGER NOT NULL,
			path TEXT NOT NULL, day TEXT NOT NULL, service TEXT NOT NULL, team TEXT, category TEXT NOT NULL,
			charge_class TEXT, billed_microusd INTEGER NOT NULL, invoice_id TEXT, sub_account_id TEXT,
			PRIMARY KEY (connector, file_sha256, row_no))`,
		`INSERT INTO cloud_focus_rows VALUES('aws-data-exports','s',1,'b.csv','2026-11-02','Amazon EC2',NULL,'Usage',NULL,5,NULL,NULL)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := connectors.EnsureFocusSchema(db); err != nil {
			t.Fatal(err)
		}
	}
	a, err := finops.AllocateCloud(db)
	if err != nil || len(a.Unallocated) != 0 || len(a.ByRun) != 0 {
		t.Errorf("an old row: %v %v %v, want nothing", a.ByRun, a.Unallocated, err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM cloud_focus_rows WHERE agent IS NULL AND component IS NULL AND billed_microusd=5`).Scan(&n); err != nil || n != 1 {
		t.Errorf("the old row: %d %v", n, err)
	}
}
