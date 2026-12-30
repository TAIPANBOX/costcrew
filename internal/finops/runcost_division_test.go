package finops_test

// Invariant 123, the cloud bill's side: which money is divided, by which
// column, among which runs, and where every mapped micro-dollar went.

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/finops"
	"github.com/TAIPANBOX/costcrew/internal/money"
)

const ec2 = "Amazon EC2"

func split(t *testing.T, db *sql.DB) finops.CloudSplit {
	t.Helper()
	s, err := finops.AllocateCloud(db)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// wantMoney compares the parts by name, so a failure says which one is off.
func wantMoney(t *testing.T, got finops.CloudMoney, want finops.CloudMoney) {
	t.Helper()
	got.Any, want.Any = false, false
	if got != want {
		t.Errorf("where the mapped money went:\n got %+v\nwant %+v", got, want)
	}
}

func importMapped(t *testing.T, db *sql.DB, dir string, cfg map[string]string) string {
	t.Helper()
	all := map[string]string{"path": dir}
	for k, v := range cfg {
		all[k] = v
	}
	if err := connectors.Save(db, "aws-data-exports", all); err != nil {
		t.Fatal(err)
	}
	msg, err := connectors.Import(db, "aws-data-exports", false, connectors.ImportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return msg
}

func TestABillRowLongerThanADayIsKeptWholeAndListedApart(t *testing.T) {
	db := outcomeDB(t,
		call("first", "a1", "2026-11-01T09:00:00Z"),
		call("big", "a1", "2026-11-15T00:00:00Z"), call("big", "a1", "2026-11-15T23:00:00Z"))
	importBill(t, db, billDir(t, "b.csv", billCSV(
		bill{amount: "300", day: "2026-11-01", end: "2026-12-01", service: ec2, agent: "a1"},
		// Exactly one day is a day.
		bill{amount: "2", day: "2026-11-01", end: "2026-11-02", service: ec2, agent: "a1"})))
	if a, b := allocated(t, db, "first", "compute"), allocated(t, db, "big", "compute"); a != 2000000 || b != 0 {
		t.Errorf("first got %d and big %d, want 2000000 and 0: a month is no day's", a, b)
	}
	s := split(t, db)
	want := finops.LongLine{Component: "compute", Service: ec2, Start: "2026-11-01T00:00:00Z",
		End: "2026-12-01T00:00:00Z", Agent: "a1", Amount: 300000000}
	if len(s.Long) != 1 || s.Long[0] != want {
		t.Errorf("rows longer than a day %+v, want %+v", s.Long, want)
	}
	wantMoney(t, s.Money, finops.CloudMoney{Mapped: 302000000, Allocated: 2000000, Long: 300000000, Billed: 302000000})
}

func TestUsageUnderACommitmentIsDividedByItsEffectiveCostAndItsFeeIsNotCountedAgain(t *testing.T) {
	db := outcomeDB(t, call("r1", "a1", "2026-11-02T09:00:00Z"))
	importBill(t, db, billDir(t, "b.csv", billCSV(
		bill{amount: "0", effective: "7", day: "2026-11-02", service: ec2, agent: "a1"},
		bill{amount: "10", effective: "0", day: "2026-11-02", service: ec2, agent: "a1", category: "Purchase"},
		// An empty cell and one that is no amount: BilledCost is what there is.
		bill{amount: "1", effective: "-!", day: "2026-11-02", service: ec2, agent: "a1"},
		bill{amount: "2", effective: "n/a", day: "2026-11-02", service: ec2, agent: "a1"})))
	if got := allocated(t, db, "r1", "compute"); got != 10000000 {
		t.Errorf("the run got %d, want 7 of EffectiveCost and 1 and 2 of BilledCost", got)
	}
	wantMoney(t, split(t, db).Money, finops.CloudMoney{Mapped: 10000000, Allocated: 10000000, Effective: 7000000, Billed: 3000000})
	// The bill's own pages keep BilledCost.
	var cents int64
	if err := db.QueryRow(`SELECT SUM(billed_cents) FROM charges WHERE provenance='aws-data-exports'`).Scan(&cents); err != nil || cents != 1300 {
		t.Errorf("the bill is %d cents (%v), want 1300: BilledCost and nothing else", cents, err)
	}
}

func TestAnAdjustmentIsDividedAsUsageIs(t *testing.T) {
	db := outcomeDB(t, call("r1", "a1", "2026-11-02T09:00:00Z"))
	importBill(t, db, billDir(t, "b.csv", billCSV(
		bill{amount: "3", day: "2026-11-02", service: ec2, agent: "a1", category: "Adjustment"})))
	if got := allocated(t, db, "r1", "compute"); got != 3000000 {
		t.Errorf("an adjustment gave the run %d, want 3000000", got)
	}
}

func TestMappedMoneyWithNoUsableAgentAndOfOtherCategoriesIsCounted(t *testing.T) {
	db := outcomeDB(t, call("r1", "a1", "2026-11-02T09:00:00Z"))
	msg := importMapped(t, db, billDir(t, "b.csv", billCSV(
		bill{amount: "1", day: "2026-11-02", service: ec2, agent: "a1"},
		bill{amount: "2", day: "2026-11-02", service: ec2},
		bill{amount: "4", day: "2026-11-02", service: ec2, agent: strings.Repeat("x", 300)},
		bill{amount: "8", day: "2026-11-02", service: ec2, agent: "=cmd()"},
		bill{amount: "16", day: "2026-11-02", service: ec2, agent: "bot\u202egpj"},
		bill{amount: "32", day: "2026-11-02", service: ec2, category: "Tax"},
		bill{amount: "64", day: "2026-11-03", service: ec2, agent: "a1"},
		bill{amount: "128", day: "2026-11-02", service: "Amazon Unmapped", agent: "a1"})),
		map[string]string{"component_map": testComponentMap})
	wantMoney(t, split(t, db).Money, finops.CloudMoney{Mapped: 127000000, Allocated: 1000000, NoRun: 64000000,
		NoAgent: 30000000, NotUsage: 32000000, Billed: 127000000})
	if !strings.Contains(msg, "3 agent tag values cannot be used") {
		t.Errorf("the import does not count the agent values it cannot use: %s", msg)
	}
}

func TestAModelServiceIsNeverARunsComponent(t *testing.T) {
	db := outcomeDB(t, call("r1", "a1", "2026-11-02T09:00:00Z"))
	dir := billDir(t, "b.csv", billCSV(
		bill{amount: "1", day: "2026-11-02", service: ec2, agent: "a1"},
		bill{amount: "2", day: "2026-11-02", service: "Amazon Bedrock", agent: "a1"},
		bill{amount: "4", day: "2026-11-02", service: "Claude Haiku 4.5 (Amazon Bedrock Edition)", agent: "a1"},
		// The runtime an agent runs in is compute, not a model.
		bill{amount: "8", day: "2026-11-02", service: "Amazon Bedrock AgentCore", agent: "a1"}))
	msg := importMapped(t, db, dir, map[string]string{"component_map": "compute=Amazon*; tools=Claude*"})
	if a, b := allocated(t, db, "r1", "compute"), allocated(t, db, "r1", "tools"); a != 9000000 || b != 0 {
		t.Errorf("compute %d and tools %d, want 9000000 and 0: the gateway measured the model's money", a, b)
	}
	for _, want := range []string{"2 rows of a model service", "Amazon Bedrock", "Claude Haiku 4.5 (Amazon Bedrock Edition)"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the import does not say %q: %s", want, msg)
		}
	}
	// What the CUR reader is told to read as model spend is a model here too.
	if err := connectors.Save(db, "aws-cur2", map[string]string{"path": dir, "product_codes": "AmazonBedrock, AmazonEC2"}); err != nil {
		t.Fatal(err)
	}
	importMapped(t, db, dir, map[string]string{"component_map": "compute=Amazon*"})
	if got := allocated(t, db, "r1", "compute"); got != 8000000 {
		t.Errorf("compute %d, want 8000000 once product_codes names EC2", got)
	}
}

func TestAComponentMapThatCountsMoneyTwiceIsRefusedWhenSavedAndWhenImported(t *testing.T) {
	db := outcomeDB(t)
	if _, err := db.Exec(connectors.Schema); err != nil {
		t.Fatal(err)
	}
	dir := billDir(t, "b.csv", billCSV(bill{amount: "1", day: "2026-11-02", service: ec2, agent: "a1"}))
	for setting, want := range map[string]string{
		"compute=A*":                                   "fewer than 3 characters",
		"compute=Ama*":                                 "",
		"compute=Amazon EC2=x":                         "more than one =",
		"compute=Amazon EC2; tools=amazon ec2":         "repeats",
		"memory=AWS Fargate|G*; memory=aws fargate|g*": "repeats",
	} {
		cfg := map[string]string{"path": dir, "component_map": setting}
		err := connectors.Save(db, "aws-data-exports", cfg)
		if want == "" {
			if err != nil {
				t.Errorf("saving %q: %v", setting, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("saving %q: %v, want a refusal that says %q", setting, err, want)
		}
		// A setting from before the check, or written past it.
		if _, err := db.Exec(`INSERT INTO connections(id,config) VALUES('aws-data-exports',?)
			ON CONFLICT(id) DO UPDATE SET config=excluded.config`, "component_map="+setting+"\npath="+dir+"\n"); err != nil {
			t.Fatal(err)
		}
		if _, err := connectors.Import(db, "aws-data-exports", false, connectors.ImportOptions{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("importing with %q: %v, want a refusal that says %q", setting, err, want)
		}
	}
	for setting, want := range map[string]string{
		"tools=Amazon Bedrock": "model service", "compute=amazonbedrock|x*": "model service",
	} {
		if err := connectors.Save(db, "aws-data-exports", map[string]string{"path": dir, "component_map": setting}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("saving %q: %v, want %q", setting, err, want)
		}
	}
	if err := connectors.Save(db, "gcp-billing-export", map[string]string{"path": dir, "agent_tag": "a\u202eb"}); err == nil {
		t.Error("an agent_tag that turns the text around was saved")
	}
}

func TestAChangedMapReachesTheRowsOfAFileThatLeftTheFolder(t *testing.T) {
	db := outcomeDB(t, call("r1", "a1", "2026-11-02T09:00:00Z"))
	dir := billDir(t, "b.csv", billCSV(bill{amount: "1", day: "2026-11-02", service: ec2, agent: "a1"}))
	gone := filepath.Join(dir, "c.csv")
	if err := os.WriteFile(gone, []byte(billCSV(bill{amount: "2", day: "2026-11-02", service: ec2, agent: "a1"},
		bill{amount: "9", day: "2026-11-02", service: "Amazon S3", agent: "a1"})), 0o600); err != nil {
		t.Fatal(err)
	}
	importMapped(t, db, dir, map[string]string{"component_map": testComponentMap})
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	msg := importMapped(t, db, dir, map[string]string{"component_map": "tools=Amazon S3"})
	if a, b := allocated(t, db, "r1", "compute"), allocated(t, db, "r1", "tools"); a != 0 || b != 9000000 {
		t.Errorf("compute %d and tools %d, want 0 and 9000000: the map in force is the last one", a, b)
	}
	if !strings.Contains(msg, "2 rows kept from files no longer in the folder") {
		t.Errorf("the import does not count the rows it kept: %s", msg)
	}
	// With no map at all, nothing is any run's.
	importMapped(t, db, dir, nil)
	if s := split(t, db); s.Money.Any {
		t.Errorf("no map, and yet %+v", s.Money)
	}
}

func TestAnImportGivesRowsStoredBeforeTheirAgentAndTheirAmount(t *testing.T) {
	db := outcomeDB(t, call("r1", "a1", "2026-11-02T09:00:00Z"))
	dir := billDir(t, "b.csv", billCSV(bill{amount: "0", effective: "5", day: "2026-11-02", service: ec2, agent: "a1"}))
	importBill(t, db, dir)
	// The row as a release before this rule wrote it.
	if _, err := db.Exec(`UPDATE cloud_focus_rows SET agent=NULL, component=NULL, resource_id=NULL, sku_meter=NULL,
		split_microusd=NULL, split_basis=NULL, period_start=NULL, period_end=NULL, undivided=NULL`); err != nil {
		t.Fatal(err)
	}
	if s := split(t, db); s.Money.Any {
		t.Fatalf("an old row: %+v", s.Money)
	}
	importBill(t, db, dir)
	if got := allocated(t, db, "r1", "compute"); got != 5000000 {
		t.Errorf("after the same file is imported again the run has %d, want 5000000", got)
	}
}

func TestOnePeriodInTwoFilesIsNeverDivided(t *testing.T) {
	db := outcomeDB(t, call("r1", "a1", "2026-11-02T09:00:00Z"), call("r1", "a1", "2026-11-03T09:00:00Z"),
		call("r1", "a1", "2026-11-04T09:00:00Z"))
	dir := billDir(t, "b.csv", billCSV(
		bill{amount: "1", day: "2026-11-02", service: ec2, agent: "a1"},
		bill{amount: "2", day: "2026-11-03", service: ec2, agent: "a1"},
		bill{amount: "4", day: "2026-11-04", service: ec2, agent: "a1"}))
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// The same first day, written otherwise, and a second day corrected.
	write("corrected.csv", billCSV(
		bill{amount: "1.0", day: "2026-11-02", service: ec2, agent: "a1"},
		bill{amount: "3", day: "2026-11-03", service: ec2, agent: "a1"}))
	msg := importMapped(t, db, dir, map[string]string{"component_map": testComponentMap})
	if got := allocated(t, db, "r1", "compute"); got != 4000000 {
		t.Errorf("the run got %d, want 4000000: only the day one file alone holds", got)
	}
	wantMoney(t, split(t, db).Money, finops.CloudMoney{Mapped: 11000000, Allocated: 4000000, Twice: 7000000, Billed: 11000000})
	for _, want := range []string{"b.csv", "corrected.csv", "2026-11-02 to 2026-11-03"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the import does not name %q: %s", want, msg)
		}
	}
	// The bill's own pages are as they were.
	var cents int64
	if err := db.QueryRow(`SELECT SUM(billed_cents) FROM charges WHERE provenance='aws-data-exports'`).Scan(&cents); err != nil || cents != 1100 {
		t.Errorf("the bill is %d cents (%v), want 1100", cents, err)
	}
	// Two lines alike in one file are the bill's own.
	write("corrected.csv", billCSV(bill{amount: "8", day: "2026-11-02", service: "Amazon S3", agent: "a1"}))
	importMapped(t, db, dir, map[string]string{"component_map": testComponentMap})
	if a, b := allocated(t, db, "r1", "compute"), allocated(t, db, "r1", "storage"); a != 7000000 || b != 8000000 {
		t.Errorf("one delivery per period: compute %d and storage %d, want 7000000 and 8000000", a, b)
	}
	// A file that left the folder is stored still. Its rows are marked while
	// another file repeats them, and freed when that file no longer does.
	if err := os.Rename(filepath.Join(dir, "b.csv"), filepath.Join(t.TempDir(), "b.csv")); err != nil {
		t.Fatal(err)
	}
	write("corrected.csv", billCSV(bill{amount: "1", day: "2026-11-02", service: ec2, agent: "a1"}))
	importMapped(t, db, dir, map[string]string{"component_map": testComponentMap})
	if got := allocated(t, db, "r1", "compute"); got != 6000000 {
		t.Errorf("repeated by the new file: compute %d, want 6000000", got)
	}
	write("corrected.csv", billCSV(bill{amount: "8", day: "2026-11-02", service: "Amazon S3", agent: "a1"}))
	importMapped(t, db, dir, map[string]string{"component_map": testComponentMap})
	if got := allocated(t, db, "r1", "compute"); got != 7000000 {
		t.Errorf("repeated no more: compute %d, want 7000000", got)
	}
}

func TestARefusedCallGivesNoTimeAndMidnightTakesNothingOfTheNextDay(t *testing.T) {
	refused := func(run, ts string) row { return row{run: run, agent: "a1", ts: ts, blocked: true} }
	db := outcomeDB(t,
		// Two refused calls ten hours apart, beside a run that worked an hour.
		refused("refused", "2026-11-02T01:00:00Z"), refused("refused", "2026-11-02T11:00:00Z"),
		call("worked", "a1", "2026-11-02T12:00:00Z"), call("worked", "a1", "2026-11-02T13:00:00Z"),
		refused("worked", "2026-11-02T23:00:00Z"),
		// The last call exactly at midnight, and one run whose only call is.
		call("edge", "a1", "2026-11-03T23:00:00Z"), call("edge", "a1", "2026-11-04T00:00:00Z"),
		call("next", "a1", "2026-11-04T00:00:00Z"))
	importBill(t, db, billDir(t, "b.csv", billCSV(
		bill{amount: "11", day: "2026-11-02", service: ec2, agent: "a1"},
		bill{amount: "5", day: "2026-11-03", service: ec2, agent: "a1"},
		bill{amount: "7", day: "2026-11-04", service: ec2, agent: "a1"})))
	for run, want := range map[string]money.Micros{"refused": 0, "worked": 11000000, "edge": 5000000, "next": 7000000} {
		if got := allocated(t, db, run, "compute"); got != want {
			t.Errorf("%s got %d, want %d", run, got, want)
		}
	}
}

func TestIdleTimeInsideARunCounts(t *testing.T) {
	db := outcomeDB(t,
		call("gap", "a1", "2026-11-02T09:00:00Z"), call("gap", "a1", "2026-11-04T09:00:00Z"),
		call("busy", "a1", "2026-11-03T09:00:00Z"), call("busy", "a1", "2026-11-03T10:00:00Z"))
	importBill(t, db, billDir(t, "b.csv", billCSV(bill{amount: "25", day: "2026-11-03", service: ec2, agent: "a1"})))
	if a, b := allocated(t, db, "gap", "compute"), allocated(t, db, "busy", "compute"); a != 24000000 || b != 1000000 {
		t.Errorf("gap %d and busy %d, want 24000000 and 1000000: from first to last call", a, b)
	}
}

func TestARunsTimeIsItsCallsToTheMillisecondAndTiesAreSettledTheSameWay(t *testing.T) {
	charge := row{run: "short", agent: "a1", ts: "2026-11-02T20:00:00Z", micros: 5, charge: true, step: 3}
	db := outcomeDB(t,
		call("short", "a1", "2026-11-02T09:00:00Z"), call("short", "a1", "2026-11-02T09:00:01.500Z"), charge,
		call("long", "a1", "2026-11-02T10:00:00Z"), call("long", "a1", "2026-11-02T10:00:02.500Z"),
		// The same length: the first to begin takes the remainder, then the run id.
		call("z", "a2", "2026-11-02T09:00:00Z"), call("m", "a2", "2026-11-02T10:00:00Z"), call("b", "a2", "2026-11-02T10:00:00Z"),
		call("y", "a3", "2026-11-02T10:00:00Z"), call("c", "a3", "2026-11-02T10:00:00Z"), call("d", "a3", "2026-11-02T10:00:00Z"))
	importBill(t, db, billDir(t, "b.csv", billCSV(
		bill{amount: "0.004", day: "2026-11-02", service: ec2, agent: "a1"},
		bill{amount: "0.000005", day: "2026-11-02", service: ec2, agent: "a2"},
		bill{amount: "0.000004", day: "2026-11-02", service: ec2, agent: "a3"})))
	for run, want := range map[string]money.Micros{"short": 1500, "long": 2500, "z": 3, "m": 1, "b": 1, "c": 2, "d": 1, "y": 1} {
		if got := allocated(t, db, run, "compute"); got != want {
			t.Errorf("%s got %d, want %d", run, got, want)
		}
	}
}

func TestARunPageListsOnlyItsOwnAgentsUnallocatedDays(t *testing.T) {
	db := outcomeDB(t, call("r1", "a1", "2026-11-02T09:00:00Z"), call("r2", "a2", "2026-11-02T09:00:00Z"))
	importBill(t, db, billDir(t, "b.csv", billCSV(
		bill{amount: "1", day: "2026-11-05", service: ec2, agent: "a1"},
		bill{amount: "2", day: "2026-11-05", service: ec2, agent: "a2"},
		bill{amount: "4", day: "2026-11-05", service: ec2, agent: "a3"})))
	c := breakdown(t, db, "r1")
	if len(c.Unrun) != 1 || c.Unrun[0].Agent != "a1" || c.Unrun[0].Amount != 1000000 {
		t.Errorf("r1's page lists %+v, want a1's day only", c.Unrun)
	}
}

func TestAnAmountThatDoesNotFitRefusesTheCloudPartAlone(t *testing.T) {
	db := outcomeDB(t, call("r1", "a1", "2026-11-02T09:00:00Z"), call("r2", "a2", "2026-11-02T09:00:00Z"))
	importBill(t, db, billDir(t, "b.csv", billCSV(
		bill{amount: "1", day: "2026-11-02", service: ec2, agent: "a1"},
		bill{amount: "2", day: "2026-11-02", service: ec2, agent: "a2"})))
	for _, amount := range []int64{math.MaxInt64, math.MinInt64} {
		if _, err := db.Exec(`UPDATE cloud_focus_rows SET split_microusd=? WHERE agent='a1'`, amount); err != nil {
			t.Fatal(err)
		}
		if _, err := finops.AllocateCloud(db); !errors.Is(err, finops.ErrTooLarge) {
			t.Errorf("%d: AllocateCloud %v, want ErrTooLarge", amount, err)
		}
		c := breakdown(t, db, "r1")
		if !c.CloudRefused || len(c.Allocated) != 0 || c.WithAllocated != c.Measured {
			t.Errorf("%d: refused %v with %v, want the cloud part refused", amount, c.CloudRefused, c.Allocated)
		}
		if c.Measured != 100 {
			t.Errorf("%d: measured %d, want 100 whatever the bill holds", amount, c.Measured)
		}
		if other := breakdown(t, db, "r2"); other.CloudRefused || other.AllocatedTotal != 2000000 {
			t.Errorf("%d: another agent's run: refused %v, %d allocated", amount, other.CloudRefused, other.AllocatedTotal)
		}
	}
}

// The reader's check: mapped money is allocated, or with no run, or with no
// agent, or longer than a day, or in two files, or of another category, and
// there is no seventh place. The sums on the right are taken from the rows the
// test wrote, never from the store.
func TestEveryMappedMicroDollarIsInExactlyOnePlace(t *testing.T) {
	for seed := int64(1); seed <= 40; seed++ {
		r := rand.New(rand.NewSource(seed))
		var calls []row
		for i, n := 0, r.Intn(12); i < n; i++ {
			agent := fmt.Sprintf("a%d", r.Intn(3))
			for j := 0; j <= r.Intn(3); j++ {
				c := call(fmt.Sprintf("r%d", i), agent, fmt.Sprintf("2026-11-%02dT%02d:%02d:00Z", 1+r.Intn(5), r.Intn(24), r.Intn(60)))
				c.blocked = r.Intn(5) == 0
				if c.blocked {
					c.micros = 0
				}
				calls = append(calls, c)
			}
		}
		var want finops.CloudMoney
		amount := func() (string, money.Micros) {
			v := r.Int63n(2_000_000_000) - 500_000_000
			if r.Intn(3) == 0 {
				v = r.Int63n(7) - 3
			}
			return money.Micros(v).Exact(), money.Micros(v)
		}
		var rows []bill
		for i := 0; i < 30; i++ {
			text, billed := amount()
			b := bill{amount: text, effective: "-!", day: fmt.Sprintf("2026-11-%02d", 1+r.Intn(6)),
				service:  []string{ec2, "Amazon S3", "Amazon Unmapped"}[r.Intn(3)],
				agent:    []string{"a0", "a1", "a2", "nobody", "", "=x"}[r.Intn(6)],
				category: []string{"Usage", "Usage", "Usage", "Credit", "Adjustment", "Tax", "Purchase"}[r.Intn(7)]}
			used, basis := billed, &want.Billed
			if r.Intn(2) == 0 {
				b.effective, used = amount()
				basis = &want.Effective
			}
			long := r.Intn(6) == 0
			if long {
				b.end = "2026-12-01"
			}
			rows = append(rows, b)
			if b.service == "Amazon Unmapped" {
				continue
			}
			want.Mapped += used
			*basis += used
			switch {
			case b.category == "Tax" || b.category == "Purchase":
				want.NotUsage += used
			case long:
				want.Long += used
			case b.agent == "" || b.agent == "=x":
				want.NoAgent += used
			}
		}
		db := outcomeDB(t, calls...)
		importBill(t, db, billDir(t, "b.csv", billCSV(rows...)))
		s := split(t, db)
		want.Allocated, want.NoRun = s.Money.Allocated, s.Money.NoRun
		wantMoney(t, s.Money, want)
		m := s.Money
		if got := m.Allocated + m.NoRun + m.NoAgent + m.Long + m.Twice + m.NotUsage; got != want.Mapped {
			t.Errorf("seed %d: the parts add up to %d, the rows to %d", seed, got, want.Mapped)
		}
		var toRuns, outside, long money.Micros
		for _, lines := range s.ByRun {
			for _, l := range lines {
				toRuns += l.Amount
			}
		}
		for _, l := range s.Unallocated {
			outside += l.Amount
		}
		for _, l := range s.Long {
			long += l.Amount
		}
		if toRuns != m.Allocated || outside != m.NoRun || long != m.Long {
			t.Errorf("seed %d: the lines hold %d, %d and %d, the totals say %d, %d and %d", seed,
				toRuns, outside, long, m.Allocated, m.NoRun, m.Long)
		}
		if t.Failed() {
			t.Fatalf("seed %d", seed)
		}
	}
}
