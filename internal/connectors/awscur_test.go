package connectors

// Invariant 115: the gateway's journal set beside the AWS bill. The bill is a
// folder of CUR 2.0 files (AWS Data Exports, GZIP format: gzipped CSV) with
// the caller-identity column and the iamPrincipal/ tags; the journal is the
// gateway's rows for the doors that reach AWS. The reconciliation is per
// agent, model and region, names the doors, and never absorbs a gap.
//
// Every account id, ARN and tag value here is synthetic.

import (
	"compress/gzip"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const curHeader = "line_item_usage_start_date,line_item_usage_end_date,line_item_usage_account_id," +
	"line_item_product_code,line_item_usage_type,line_item_operation,line_item_line_item_type," +
	"line_item_unblended_cost,line_item_currency_code,line_item_resource_id,line_item_iam_principal," +
	"product_region_code,tags"

const (
	curNova   = "arn:aws:bedrock:eu-central-1::foundation-model/amazon.nova-2-lite-v1:0"
	curGptOss = "arn:aws:bedrock:eu-central-1::foundation-model/openai.gpt-oss-20b-1:0"
	agentA    = "agent://lab.example/costcrew/runner-a"
	agentB    = "agent://lab.example/costcrew/runner-b"
)

// curLine is one CUR 2.0 row for 2026-12-10, a whole UTC day, eu-central-1.
func curLine(product, usageType, lineType, cost, resource, principal, tags string) string {
	return strings.Join([]string{"2026-12-10T00:00:00Z", "2026-12-11T00:00:00Z", "111111111111",
		product, usageType, "InvokeModel", lineType, cost, "USD", resource, principal, "eu-central-1",
		csvQuote(tags)}, ",")
}

func csvQuote(s string) string {
	if s == "" {
		return ""
	}
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

func tagAgent(agent string) string { return `{"iamPrincipal/agent":"` + agent + `"}` }

// theBill is the synthetic month: runner-a tagged, runner-b known only by
// its role, an unmapped AgentCore role the gateway never saw, a row with no
// principal at all, another product, and a credit.
func theBill() []string {
	return []string{
		curLine("AmazonBedrock", "EUC1-NovaLite-input-tokens", "Usage", "0.000400", curNova,
			"arn:aws:sts::111111111111:assumed-role/costcrew-runner-a/s1", tagAgent(agentA)),
		curLine("AmazonBedrock", "EUC1-NovaLite-output-tokens", "Usage", "0.000600", curNova,
			"arn:aws:sts::111111111111:assumed-role/costcrew-runner-a/s1", tagAgent(agentA)),
		curLine("AmazonBedrock", "EUC1-gpt-oss-20b-input-tokens", "Usage", "0.001200", curGptOss,
			"arn:aws:sts::111111111111:assumed-role/costcrew-runner-b/s2", ""),
		curLine("AmazonBedrock", "EUC1-NovaLite-input-tokens", "Usage", "0.030000", curNova,
			"arn:aws:sts::111111111111:assumed-role/agentcore-strands/x9", ""),
		curLine("AmazonBedrock", "EUC1-NovaLite-input-tokens", "Usage", "0.002000", curNova, "", ""),
		curLine("AmazonS3", "EUC1-TimedStorage-ByteHrs", "Usage", "0.500000", "lab-bucket", "", ""),
		curLine("AmazonBedrock", "EUC1-NovaLite-input-tokens", "Credit", "-0.034200", curNova, "", ""),
	}
}

func writeCUR(t *testing.T, dir, name string, lines []string) {
	t.Helper()
	body := curHeader + "\n" + strings.Join(lines, "\n") + "\n"
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(name, ".gz") {
		f, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		zw := gzip.NewWriter(f)
		if _, err := zw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// curStore is a store holding the Bedrock door's journal and the bill.
func curStore(t *testing.T, bill []string, extra map[string]string) (*sql.DB, string) {
	t.Helper()
	st := openFocusStore(t)
	db := st.DB()
	main := t.TempDir()
	bedrock := copyIntoDir(t, "testdata/tokenfuse-focus-bedrock-door-2026-12-10.csv")
	if err := Save(db, "tokenfuse-focus", map[string]string{"path": main, BedrockPathInput: bedrock}); err != nil {
		t.Fatal(err)
	}
	if msg, err := Import(db, "tokenfuse-focus", false, ImportOptions{}); err != nil {
		t.Fatalf("importing the gateway's journal: %v (%s)", err, msg)
	}
	billDir := t.TempDir()
	writeCUR(t, billDir, "data/BILLING_PERIOD=2026-12/cur2-00001.csv.gz", bill)
	cfg := map[string]string{"path": billDir, "gateway_doors": "bedrock=eu-central-1",
		"role_agents": "costcrew-runner-b=" + agentB}
	for k, v := range extra {
		cfg[k] = v
	}
	if err := Save(db, "aws-cur2", cfg); err != nil {
		t.Fatal(err)
	}
	return db, billDir
}

func importCUR(t *testing.T, db *sql.DB) string {
	t.Helper()
	msg, err := Import(db, "aws-cur2", false, ImportOptions{})
	if err != nil {
		t.Fatalf("Import aws-cur2: %v (%s)", err, msg)
	}
	return msg
}

func awsRow(t *testing.T, rec AWSReconciliation, agent, model string) AWSReconRow {
	t.Helper()
	for _, r := range rec.Rows {
		if r.Agent == agent && r.Model == model {
			return r
		}
	}
	t.Fatalf("no reconciliation row for agent %q, model %q; rows: %+v", agent, model, rec.Rows)
	return AWSReconRow{}
}

func TestTheAWSBillIsSetBesideTheGatewaysJournalByAgentDoorModelAndRegion(t *testing.T) {
	db, _ := curStore(t, theBill(), nil)
	msg := importCUR(t, db)
	if !strings.Contains(msg, "6 Bedrock rows") || !strings.Contains(msg, "1 row of other products") {
		t.Errorf("the import's sentence does not count what it read and what it left:\n%s", msg)
	}
	rec, err := ReconcileAWS(db, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if rec.From != "2026-11-10" || rec.To != "2026-12-10" {
		t.Errorf("the default window is %s to %s, want the 31 days ending 2026-12-10", rec.From, rec.To)
	}

	a := awsRow(t, rec, agentA, "amazon.nova-2-lite-v1:0")
	if a.GatewayMicros != 1050 || a.BillMicros != 1000 || a.GapMicros != 50 {
		t.Errorf("runner-a: gateway %d, bill %d, gap %d; want 1050, 1000, 50", a.GatewayMicros, a.BillMicros, a.GapMicros)
	}
	if a.Region != "eu-central-1" || strings.Join(a.Doors, ",") != DoorBedrock {
		t.Errorf("runner-a: region %q, doors %v; want eu-central-1 through the Bedrock door", a.Region, a.Doors)
	}
	if a.GatewayLast != "2026-12-10T21:30:00Z" || a.BillLast != "2026-12-11T00:00:00Z" || a.GatewayCalls != 2 {
		t.Errorf("runner-a: last call %q over %d calls, bill through %q; want the export's "+
			"2026-12-10T21:30:00.000Z read as 2026-12-10T21:30:00Z over 2, bill through 2026-12-11T00:00:00Z",
			a.GatewayLast, a.GatewayCalls, a.BillLast)
	}
	if a.AgentBasis != AgentByTag || a.Status != StatusMatched {
		t.Errorf("runner-a: basis %q, status %q; want %q, %q", a.AgentBasis, a.Status, AgentByTag, StatusMatched)
	}

	b := awsRow(t, rec, agentB, "openai.gpt-oss-20b-1:0")
	if b.GatewayMicros != 1200 || b.BillMicros != 1200 || b.GapMicros != 0 || b.GatewayCalls != 1 {
		t.Errorf("runner-b: gateway %d over %d calls, bill %d, gap %d; want 1200 over 1 (the blocked call "+
			"is not spend), 1200, 0", b.GatewayMicros, b.GatewayCalls, b.BillMicros, b.GapMicros)
	}
	if b.AgentBasis != AgentByMappedRole {
		t.Errorf("runner-b is attributed by %q, want %q", b.AgentBasis, AgentByMappedRole)
	}

	// Money AWS billed that no gateway door saw is a row of its own.
	c := awsRow(t, rec, "role:agentcore-strands", "amazon.nova-2-lite-v1:0")
	if c.BillMicros != 30000 || c.GatewayMicros != 0 || c.Status != StatusGatewayUnder || len(c.Doors) != 0 {
		t.Errorf("the AgentCore role: %+v; want bill 30000, gateway 0, %q, no door", c, StatusGatewayUnder)
	}
	if c.AgentBasis != AgentByRole {
		t.Errorf("an unmapped role is attributed by %q, want %q", c.AgentBasis, AgentByRole)
	}
	d := awsRow(t, rec, "", "amazon.nova-2-lite-v1:0")
	if d.BillMicros != 2000 || d.AgentBasis != AgentByNothing {
		t.Errorf("the row with no principal: %+v; want bill 2000 named as no agent in the bill", d)
	}

	if rec.BillMicros != 34200 || rec.GatewayMicros != 2250 || rec.GapMicros != 2250-34200 {
		t.Errorf("totals: bill %d, gateway %d, gap %d; want 34200, 2250, -31950", rec.BillMicros, rec.GatewayMicros, rec.GapMicros)
	}
	if rec.OtherLineTypes["Credit"] != -34200 {
		t.Errorf("the credit is %d in the other line types, want -34200 kept apart from usage", rec.OtherLineTypes["Credit"])
	}
	if rec.BillCoveredThrough != "2026-12-11T00:00:00Z" {
		t.Errorf("the bill covers through %q, want 2026-12-11T00:00:00Z", rec.BillCoveredThrough)
	}
}

func TestAGatewayCallTheBillHasNotReachedIsNotBilledYetWithItsLag(t *testing.T) {
	db, _ := curStore(t, theBill(), nil)
	importCUR(t, db)
	// A call on the next morning, after the last hour the bill covers.
	if _, err := db.Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,team,agent,run_id,provider,model,
		tokens_in,tokens_out,billed_microusd,blocked,basis,door)
		VALUES('later',1,'2026-12-11T06:00:00Z','2026-12-11','lab',?, 'r7-c','AWS','amazon.nova-2-lite-v1:0',
		10,10,700,0,'settled','bedrock')`, agentB); err != nil {
		t.Fatal(err)
	}
	rec, err := ReconcileAWS(db, "2026-12-10", "2026-12-11")
	if err != nil {
		t.Fatal(err)
	}
	r := awsRow(t, rec, agentB, "amazon.nova-2-lite-v1:0")
	if r.Status != StatusNotBilledYet || r.LagHours != 6 {
		t.Errorf("a call after the bill's coverage: status %q, lag %dh; want %q, 6h", r.Status, r.LagHours, StatusNotBilledYet)
	}
	if rec.LagHours != 6 || rec.GatewayLatest != "2026-12-11T06:00:00Z" {
		t.Errorf("the window's lag is %dh with the journal's latest call at %q; want 6h at 2026-12-11T06:00:00Z",
			rec.LagHours, rec.GatewayLatest)
	}
	// A row the bill does cover is not behind it.
	if a := awsRow(t, rec, agentA, "amazon.nova-2-lite-v1:0"); a.LagHours != 0 {
		t.Errorf("runner-a's last call is inside what the bill covers, lag %dh, want 0", a.LagHours)
	}
}

func TestOnlyTheDoorsThatReachAWSAreReconciled(t *testing.T) {
	st := openFocusStore(t)
	db := st.DB()
	main := copyIntoDir(t, "testdata/tokenfuse-focus-runs-2026-10-14.csv")
	bedrock := copyIntoDir(t, "testdata/tokenfuse-focus-bedrock-door-2026-12-10.csv")
	if err := Save(db, "tokenfuse-focus", map[string]string{"path": main, BedrockPathInput: bedrock}); err != nil {
		t.Fatal(err)
	}
	if msg, err := Import(db, "tokenfuse-focus", false, ImportOptions{}); err != nil {
		t.Fatalf("%v (%s)", err, msg)
	}
	billDir := t.TempDir()
	writeCUR(t, billDir, "cur.csv", theBill())
	if err := Save(db, "aws-cur2", map[string]string{"path": billDir}); err != nil {
		t.Fatal(err)
	}
	importCUR(t, db)
	rec, err := ReconcileAWS(db, "2026-10-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rec.Rows {
		for _, d := range r.Doors {
			if d != DoorBedrock {
				t.Errorf("a row carries door %q; the default doors are the Bedrock door alone: %+v", d, r)
			}
		}
	}
	if rec.GatewayMicros != 2250 {
		t.Errorf("the journal's side sums %d, want the Bedrock door's 2250 alone", rec.GatewayMicros)
	}
	// No region was stated for the door, so the journal's rows sit apart from
	// the bill's eu-central-1 rows rather than being matched by a guess.
	a := awsRow(t, rec, agentA, "amazon.nova-2-lite-v1:0")
	if a.Region != "" || a.BillMicros != 0 {
		t.Errorf("a door with no region stated was matched to the bill's region: %+v", a)
	}
}

func TestAModelTheBillNamesOnlyByItsUsageTypeIsMappedOrKeptApart(t *testing.T) {
	bill := []string{curLine("AmazonBedrock", "EUC1-gpt-oss-20b-input-tokens", "Usage", "0.001200", "",
		"arn:aws:sts::111111111111:assumed-role/costcrew-runner-b/s2", "")}
	db, _ := curStore(t, bill, nil)
	importCUR(t, db)
	rec, err := ReconcileAWS(db, "", "")
	if err != nil {
		t.Fatal(err)
	}
	apart := awsRow(t, rec, agentB, "EUC1-gpt-oss-20b-input-tokens")
	if apart.BillMicros != 1200 || apart.GatewayMicros != 0 {
		t.Errorf("an unmapped usage type was matched to a model by a guess: %+v", apart)
	}

	if err := Save(db, "aws-cur2", map[string]string{"path": mustConfig(t, db)["path"],
		"gateway_doors": "bedrock=eu-central-1", "role_agents": "costcrew-runner-b=" + agentB,
		"model_map": "EUC1-gpt-oss-20b-input-tokens=openai.gpt-oss-20b-1:0"}); err != nil {
		t.Fatal(err)
	}
	rec, err = ReconcileAWS(db, "", "")
	if err != nil {
		t.Fatal(err)
	}
	m := awsRow(t, rec, agentB, "openai.gpt-oss-20b-1:0")
	if m.BillMicros != 1200 || m.GatewayMicros != 1200 || m.Status != StatusMatched {
		t.Errorf("a mapped usage type: %+v; want bill and gateway 1200, matched", m)
	}
}

func mustConfig(t *testing.T, db *sql.DB) map[string]string {
	t.Helper()
	c, err := Load(db, "aws-cur2")
	if err != nil {
		t.Fatal(err)
	}
	return c.Config
}

func TestTheBillFolderIsTheBillAndAReimportConverges(t *testing.T) {
	db, billDir := curStore(t, theBill(), nil)
	importCUR(t, db)
	importCUR(t, db)
	rec, err := ReconcileAWS(db, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if rec.BillMicros != 34200 {
		t.Errorf("a second import of the same folder moved the bill to %d, want 34200", rec.BillMicros)
	}
	// AWS replaced the month's file: the store follows the folder.
	if err := os.RemoveAll(filepath.Join(billDir, "data")); err != nil {
		t.Fatal(err)
	}
	writeCUR(t, billDir, "data/BILLING_PERIOD=2026-12/cur2-00002.csv.gz", theBill()[:1])
	importCUR(t, db)
	if rec, _ = ReconcileAWS(db, "", ""); rec.BillMicros != 400 {
		t.Errorf("after AWS replaced the month's file the bill reads %d, want the new file's 400", rec.BillMicros)
	}
}

func TestARefusedBillKeepsTheBillAlreadyRead(t *testing.T) {
	db, billDir := curStore(t, theBill(), nil)
	importCUR(t, db)
	writeCUR(t, billDir, "data/BILLING_PERIOD=2026-12/cur2-00009.csv", []string{
		strings.Replace(theBill()[0], ",USD,", ",EUR,", 1)})
	msg, err := Import(db, "aws-cur2", false, ImportOptions{})
	if err == nil {
		t.Fatalf("a bill holding a EUR row was imported: %s", msg)
	}
	if !strings.Contains(err.Error(), "EUR") || !strings.Contains(err.Error(), "cur2-00009.csv") {
		t.Errorf("the refusal does not name the currency and the file: %v", err)
	}
	if rec, _ := ReconcileAWS(db, "", ""); rec.BillMicros != 34200 {
		t.Errorf("a refused import changed the bill to %d, want the earlier 34200", rec.BillMicros)
	}
}

func TestHostileBillsAreRefusedByName(t *testing.T) {
	good := theBill()[0]
	cases := map[string]struct {
		header string
		lines  []string
		want   string
	}{
		"no cost column": {strings.Replace(curHeader, "line_item_unblended_cost", "cost", 1),
			[]string{good}, "line_item_unblended_cost"},
		"no region column": {strings.Replace(curHeader, "product_region_code", "region", 1),
			[]string{good}, "product_region_code"},
		"a cost that is not a number": {curHeader,
			[]string{strings.Replace(good, ",0.000400,", ",abc,", 1)}, "line_item_unblended_cost"},
		"a cost past a billion": {curHeader,
			[]string{strings.Replace(good, ",0.000400,", ",1000000000000,", 1)}, "line_item_unblended_cost"},
		"tags that are not JSON": {curHeader,
			[]string{strings.Replace(good, csvQuote(tagAgent(agentA)), `"{not json"`, 1)}, "tags"},
		"an agent tag with a control character": {curHeader,
			[]string{strings.Replace(good, agentA, `runner\u0007a`, 1)}, "agent"},
		"an agent tag that opens as a formula": {curHeader,
			[]string{strings.Replace(good, agentA, "=HYPERLINK()", 1)}, "agent"},
		"a usage start that is not a time": {curHeader,
			[]string{strings.Replace(good, "2026-12-10T00:00:00Z", "yesterday", 1)}, "line_item_usage_start_date"},
		"an end before the start": {curHeader,
			[]string{strings.Replace(good, "2026-12-11T00:00:00Z", "2026-12-09T00:00:00Z", 1)}, "line_item_usage_end_date"},
		"a ragged row": {curHeader, []string{good + ",extra"}, "fields"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			db, billDir := curStore(t, nil, nil)
			if err := os.RemoveAll(filepath.Join(billDir, "data")); err != nil {
				t.Fatal(err)
			}
			body := c.header + "\n" + strings.Join(c.lines, "\n") + "\n"
			if err := os.WriteFile(filepath.Join(billDir, "bill.csv"), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			msg, err := Import(db, "aws-cur2", false, ImportOptions{})
			if err == nil {
				t.Fatalf("a hostile bill was imported: %s", msg)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("the refusal does not name %q: %v", c.want, err)
			}
			var n int
			if err := db.QueryRow(`SELECT COUNT(*) FROM cur_lines`).Scan(&n); err == nil && n != 0 {
				t.Errorf("%d bill line(s) stored from a refused import", n)
			}
		})
	}
}

func TestALinkOrAParquetFileInTheBillFolderIsNamedNotRead(t *testing.T) {
	db, billDir := curStore(t, theBill(), nil)
	if err := os.WriteFile(filepath.Join(billDir, "part-0.parquet"), []byte("PAR1"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.csv")
	writeCUR(t, filepath.Dir(outside), "outside.csv", theBill())
	if err := os.Symlink(outside, filepath.Join(billDir, "linked.csv")); err != nil {
		t.Fatal(err)
	}
	msg := importCUR(t, db)
	if !strings.Contains(msg, "2 files not read") || !strings.Contains(msg, "Parquet") {
		t.Errorf("the sentence does not name the Parquet file and the link it did not read:\n%s", msg)
	}
	if rec, _ := ReconcileAWS(db, "", ""); rec.BillMicros != 34200 {
		t.Errorf("the bill reads %d: the link was followed or the Parquet file read, want 34200", rec.BillMicros)
	}
}

func TestTheBillsDryRunWritesNothing(t *testing.T) {
	db, _ := curStore(t, theBill(), nil)
	desc, ok, err := Test(db, "aws-cur2", os.Getenv)
	if err != nil || !ok || !strings.Contains(desc, "6 Bedrock rows") {
		t.Fatalf("Test: %v, %v:\n%s", ok, err, desc)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM cur_lines`).Scan(&n); err == nil && n != 0 {
		t.Errorf("the dry run stored %d bill line(s)", n)
	}
}

func TestTheBillsSettingsAreReadStrictly(t *testing.T) {
	for name, cfg := range map[string]map[string]string{
		"an unknown door":            {"gateway_doors": "bedrock,frontdoor"},
		"a region that is not plain": {"gateway_doors": "bedrock=eu central 1"},
		"a role map with no agent":   {"role_agents": "costcrew-runner-b="},
		"a model map with no model":  {"model_map": "EUC1-x="},
		"a tolerance that is words":  {"tolerance_cents": "one"},
	} {
		t.Run(name, func(t *testing.T) {
			db, _ := curStore(t, theBill(), cfg)
			if msg, err := Import(db, "aws-cur2", false, ImportOptions{}); err == nil {
				t.Errorf("a bad setting was accepted: %s", msg)
			}
		})
	}
}

func TestAnUnreadBillReconcilesAsNotBilledYet(t *testing.T) {
	db, _ := curStore(t, theBill(), nil)
	rec, err := ReconcileAWS(db, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if rec.Empty || len(rec.Rows) != 2 {
		t.Fatalf("before any bill is read the journal's two rows should still show: %+v", rec)
	}
	for _, r := range rec.Rows {
		if r.Status != StatusNotBilledYet {
			t.Errorf("with no bill read, %s is %q, want %q", r.Agent, r.Status, StatusNotBilledYet)
		}
	}
}

// A monthly Tax line runs to the month's end; the bill's coverage is the last
// hour its USAGE lines cover, or a call the bill has not reached reads as one
// the bill holds nothing for.
func TestABillsMonthlyLineDoesNotStretchItsCoverage(t *testing.T) {
	tax := strings.Replace(strings.Replace(curLine("AmazonBedrock", "EUC1-Tax", "Tax", "0.000100", "", "", ""),
		"2026-12-10T00:00:00Z", "2026-12-01T00:00:00Z", 1), "2026-12-11T00:00:00Z", "2027-01-01T00:00:00Z", 1)
	db, _ := curStore(t, append(theBill(), tax), nil)
	importCUR(t, db)
	if _, err := db.Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,team,agent,run_id,provider,model,
		tokens_in,tokens_out,billed_microusd,blocked,basis,door)
		VALUES('later',1,'2026-12-11T06:00:00Z','2026-12-11','lab',?, 'r7-c','AWS','amazon.nova-2-lite-v1:0',
		10,10,700,0,'settled','bedrock')`, agentB); err != nil {
		t.Fatal(err)
	}
	rec, err := ReconcileAWS(db, "2026-12-01", "2026-12-11")
	if err != nil {
		t.Fatal(err)
	}
	if rec.BillCoveredThrough != "2026-12-11T00:00:00Z" {
		t.Errorf("the bill covers through %q; a monthly Tax line is not usage the bill has reached, want 2026-12-11T00:00:00Z",
			rec.BillCoveredThrough)
	}
	if r := awsRow(t, rec, agentB, "amazon.nova-2-lite-v1:0"); r.Status != StatusNotBilledYet || r.LagHours != 6 {
		t.Errorf("a call after the usage the bill covers: %q, %dh; want %q, 6h", r.Status, r.LagHours, StatusNotBilledYet)
	}
}

// Calls after the last hour the bill covers are not yet in it: they are kept
// apart from the part the bill can be held to, so a row the bill has reached
// up to yesterday is not a gateway over for today's calls.
func TestCallsTheBillHasNotReachedAreKeptApartFromTheBilledPart(t *testing.T) {
	db, _ := curStore(t, theBill(), nil)
	importCUR(t, db)
	if _, err := db.Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,team,agent,run_id,provider,model,
		tokens_in,tokens_out,billed_microusd,blocked,basis,door)
		VALUES('later',1,'2026-12-11T08:00:00Z','2026-12-11','lab',?, 'r7-a','AWS','amazon.nova-2-lite-v1:0',
		10,10,500000,0,'settled','bedrock')`, agentA); err != nil {
		t.Fatal(err)
	}
	rec, err := ReconcileAWS(db, "2026-12-10", "2026-12-11")
	if err != nil {
		t.Fatal(err)
	}
	a := awsRow(t, rec, agentA, "amazon.nova-2-lite-v1:0")
	if a.GatewayMicros != 501_050 || a.NotYetBilledMicros != 500_000 || a.GapMicros != 50 || a.Status != StatusMatched {
		t.Errorf("runner-a: journal %d, not yet billed %d, gap %d, %q; want 501050, 500000, the billed part's 50, matched",
			a.GatewayMicros, a.NotYetBilledMicros, a.GapMicros, a.Status)
	}
	if a.LagHours != 8 {
		t.Errorf("runner-a's last call is 8h past the bill, lag %dh", a.LagHours)
	}
	if rec.NotYetBilledMicros != 500_000 || rec.GapMicros != (2250-34200) {
		t.Errorf("window: not yet billed %d, gap %d; want 500000 kept out of the gap -31950", rec.NotYetBilledMicros, rec.GapMicros)
	}
}

// CUR 2.0 can deliver each run of a month into its own folder, each holding
// the whole month; read together they count the month twice. The same bill
// line in two files refuses the import rather than doubling the bill.
func TestTheSameBillLineInTwoFilesIsRefused(t *testing.T) {
	db, billDir := curStore(t, theBill(), nil)
	writeCUR(t, billDir, "data/BILLING_PERIOD=2026-12/run-2/cur2-00001.csv.gz", theBill())
	msg, err := Import(db, "aws-cur2", false, ImportOptions{})
	if err == nil {
		t.Fatalf("two runs of the same month were both read: %s", msg)
	}
	if !strings.Contains(err.Error(), "run-2/cur2-00001.csv.gz") || !strings.Contains(err.Error(), "BILLING_PERIOD=2026-12/cur2-00001.csv.gz") {
		t.Errorf("the refusal does not name both files: %v", err)
	}
}

// Discounted and Savings-Plan-covered usage is usage an agent made.
func TestDiscountedUsageIsUsage(t *testing.T) {
	bill := []string{curLine("AmazonBedrock", "EUC1-NovaLite-input-tokens", "DiscountedUsage", "0.001000", curNova,
		"", tagAgent(agentA))}
	db, _ := curStore(t, bill, nil)
	importCUR(t, db)
	rec, _ := ReconcileAWS(db, "", "")
	if a := awsRow(t, rec, agentA, "amazon.nova-2-lite-v1:0"); a.BillMicros != 1000 {
		t.Errorf("DiscountedUsage read as %d of usage, want 1000", a.BillMicros)
	}
}

// A door with no region stated never matches a bill row that has no region.
func TestADoorWithNoRegionDoesNotMatchABillRowWithNoRegion(t *testing.T) {
	bill := []string{strings.Replace(theBill()[0], ",eu-central-1,", ",,", 1),
		strings.Replace(theBill()[1], ",eu-central-1,", ",,", 1)}
	db, _ := curStore(t, bill, map[string]string{"gateway_doors": "bedrock"})
	importCUR(t, db)
	rec, _ := ReconcileAWS(db, "", "")
	for _, r := range rec.Rows {
		if r.Agent == agentA && r.GatewayMicros > 0 && r.BillMicros > 0 {
			t.Errorf("a door with no region was matched to a bill row with no region: %+v", r)
		}
	}
}
