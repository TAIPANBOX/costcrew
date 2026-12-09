package web_test

// Invariant 115 through the console's own read routes: the gateway's journal
// beside the AWS bill, per agent, door, model and region, with the gap, the
// status and how far the bill lags the journal.

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
)

const curHeaderWeb = "line_item_usage_start_date,line_item_usage_end_date,line_item_usage_account_id," +
	"line_item_product_code,line_item_usage_type,line_item_operation,line_item_line_item_type," +
	"line_item_unblended_cost,line_item_currency_code,line_item_resource_id,line_item_iam_principal," +
	"product_region_code,tags"

func curRowWeb(cost, resource, principal, tags string) string {
	q := ""
	if tags != "" {
		q = `"` + strings.ReplaceAll(tags, `"`, `""`) + `"`
	}
	return strings.Join([]string{"2026-12-10T00:00:00Z", "2026-12-11T00:00:00Z", "111111111111",
		"AmazonBedrock", "EUC1-NovaLite-input-tokens", "InvokeModel", "Usage", cost, "USD", resource,
		principal, "eu-central-1", q}, ",")
}

const novaARN = "arn:aws:bedrock:eu-central-1::foundation-model/amazon.nova-2-lite-v1:0"

// awsReconStore puts the Bedrock door's journal and a synthetic bill in the
// console's store, the way the two connectors would.
func awsReconStore(t *testing.T, h *harness) {
	t.Helper()
	db := h.st.DB()
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	for i, c := range []struct {
		ts, agent string
		micros    int64
	}{
		{"2026-12-10T09:00:00Z", "agent://lab.example/costcrew/runner-a", 1050},
		{"2026-12-11T06:00:00Z", "agent://lab.example/costcrew/runner-b", 700},
	} {
		if _, err := db.Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,agent,provider,model,
			tokens_in,tokens_out,billed_microusd,blocked,basis,door)
			VALUES('w',?,?,?,?,'AWS','amazon.nova-2-lite-v1:0',10,10,?,0,'settled','bedrock')`,
			i+1, c.ts, c.ts[:10], c.agent, c.micros); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	body := curHeaderWeb + "\n" + strings.Join([]string{
		curRowWeb("0.001000", novaARN, "", `{"iamPrincipal/agent":"agent://lab.example/costcrew/runner-a"}`),
		curRowWeb("0.030000", novaARN, "arn:aws:sts::111111111111:assumed-role/agentcore-strands/x9", ""),
		curRowWeb("0.000100", novaARN, "", `{"iamPrincipal/agent":"<script>alert(1)</script>"}`),
		curRowWeb("0.000200", "arn:aws:bedrock:eu-central-1::foundation-model/=HYPERLINK(1)", "", ""),
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(dir, "cur.csv"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := connectors.Save(db, "aws-cur2", map[string]string{"path": dir,
		"gateway_doors": "bedrock=eu-central-1"}); err != nil {
		t.Fatal(err)
	}
	if msg, err := connectors.Import(db, "aws-cur2", false, connectors.ImportOptions{}); err != nil {
		t.Fatalf("importing the bill: %v (%s)", err, msg)
	}
}

func TestTheAWSReconciliationPageShowsTheJournalBesideTheBill(t *testing.T) {
	h := start(t)
	h.signUp(t, "boss", "boss-password-2026")
	awsReconStore(t, h)
	code, body, _ := h.get(t, "/reconciliation/aws?from=2026-12-10&to=2026-12-11")
	if code != 200 {
		t.Fatalf("GET /reconciliation/aws: %d\n%s", code, body)
	}
	for _, want := range []string{
		"agent://lab.example/costcrew/runner-a", "0.001050", "0.001000", "0.000050", // journal, bill, gap
		"role:agentcore-strands", "gateway under", // money the bill holds and no door saw
		"not billed yet", "6 h", // the call the bill has not reached, and its lag
		"eu-central-1", "bedrock", "IAM principal tag", "role",
		"2026-12-11T00:00:00Z", // what the bill covers through
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the AWS reconciliation page does not show %q", want)
		}
	}
	if strings.Contains(body, "<script>alert(1)</script>") || !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;") {
		t.Errorf("an agent tag carrying markup was not escaped")
	}
}

func TestTheAWSReconciliationCSVKeepsAFormulaAsText(t *testing.T) {
	h := start(t)
	h.signUp(t, "boss", "boss-password-2026")
	awsReconStore(t, h)
	code, body, _ := h.get(t, "/export/reconciliation-aws.csv?from=2026-12-10&to=2026-12-11")
	if code != 200 {
		t.Fatalf("GET /export/reconciliation-aws.csv: %d\n%s", code, body)
	}
	recs, err := csv.NewReader(strings.NewReader(body)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(recs[0], ",") != "agent,agent_basis,doors,model,region,gateway_usd,not_yet_billed_usd,bill_usd,gap_usd,status,gateway_last,bill_last,lag_hours,gateway_fallback_usd" {
		t.Errorf("header: %v", recs[0])
	}
	last := recs[len(recs)-1]
	if last[0] != "total" || last[5] != "0.001750" || last[6] != "0.000700" || last[7] != "0.031300" || last[8] != "-0.030250" {
		t.Errorf("the total line is %v, want journal 0.001750 of which 0.000700 not yet billed, bill 0.031300, "+
			"gap -0.030250", last)
	}
	for _, r := range recs {
		if r[3] == "=HYPERLINK(1)" {
			t.Errorf("a model that opens as a formula reached the CSV unguarded: %v", r)
		}
	}
	if !strings.Contains(body, "'=HYPERLINK(1)") {
		t.Errorf("the formula-shaped model is not in the CSV as text")
	}
}

func TestTheAWSReconciliationBeforeAnyImportSaysSo(t *testing.T) {
	h := start(t)
	h.signUp(t, "boss", "boss-password-2026")
	code, body, _ := h.get(t, "/reconciliation/aws")
	if code != 200 || !strings.Contains(body, "Nothing to reconcile") {
		t.Errorf("GET /reconciliation/aws on a fresh store: %d, want the empty sentence", code)
	}
	if code, body, _ = h.get(t, "/reconciliation"); !strings.Contains(body, `href="/reconciliation/aws"`) {
		t.Errorf("the reconciliation page does not lead to the AWS one (%d)", code)
	}
	if code, _, _ = h.get(t, "/reconciliation/aws?from=yesterday"); code != 400 {
		t.Errorf("a window that is not a day: %d, want 400", code)
	}
}

func TestAViewerReadsTheAWSReconciliation(t *testing.T) {
	h := start(t)
	h.signUp(t, "boss", "boss-password-2026")
	if ok, err := h.au.Create("watcher", "watcher-password-2026", "viewer"); err != nil || !ok {
		t.Fatalf("creating a viewer: %v %v", ok, err)
	}
	viewer := h.as(t, "watcher", "watcher-password-2026")
	for _, p := range []string{"/reconciliation/aws", "/export/reconciliation-aws.csv"} {
		if code, _, _ := viewer.get(t, p); code != 200 {
			t.Errorf("a viewer GET %s: %d, want 200", p, code)
		}
	}
}
