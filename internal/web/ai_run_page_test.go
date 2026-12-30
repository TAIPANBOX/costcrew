package web_test

// Invariant 123: /ai/runs/<run> shows what one run cost by component: measured
// by the gateway, estimated, and allocated from the cloud bill, each apart and
// each said so.

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func importRunCostExport(t *testing.T, admin *harness, name string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "finops", "testdata", "run-cost", name))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
		t.Fatal(err)
	}
	importFrom(t, admin, "tokenfuse-focus", url.Values{"path": {dir}})
}

func importFrom(t *testing.T, admin *harness, id string, settings url.Values) {
	t.Helper()
	settings.Set("csrf", admin.csrf(t, "/connectors/"+id))
	code, loc := admin.post(t, "/connectors/"+id+"/save", settings)
	if code != 303 || strings.Contains(loc, "msg=") {
		t.Fatalf("saving %s: %d %s", id, code, loc)
	}
	code, loc = admin.post(t, "/connectors/"+id+"/import", url.Values{
		"csrf": {admin.csrf(t, "/connectors/"+id)}, "replace-generated": {"yes"},
	})
	if code != 303 || strings.Contains(loc, "msg=") {
		t.Fatalf("importing %s: %d %s", id, code, loc)
	}
}

const cloudBillHead = "BilledCost,BillingCurrency,ChargeCategory,ChargePeriodStart,ChargePeriodEnd," +
	"ProviderName,ServiceName,SubAccountId,SkuMeter,Tags\n"

func cloudBill(rows ...[3]string) string {
	out := cloudBillHead
	for _, r := range rows {
		out += r[0] + ",USD,Usage,2026-11-02T00:00:00Z,2026-11-02T23:00:00Z,AWS," + r[1] + ",111122223333,x,\"{\"\"agent\"\":\"\"" + r[2] + "\"\"}\"\n"
	}
	return out
}

func importCloudBill(t *testing.T, admin *harness, componentMap, content string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bill.csv"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	s := url.Values{"path": {dir}}
	if componentMap != "" {
		s.Set("component_map", componentMap)
	}
	importFrom(t, admin, "aws-data-exports", s)
}

const botAgent = "agent://example.test/support-bot"

func signedInAdmin(t *testing.T) *harness {
	t.Helper()
	h := start(t)
	h.signUp(t, "boss", "boss-password-2026")
	return h.as(t, "boss", "boss-password-2026")
}

func TestTheRunPageShowsEveryComponentWithItsLabel(t *testing.T) {
	admin := signedInAdmin(t)
	importRunCostExport(t, admin, "export-1.5.csv")
	importCloudBill(t, admin, "compute=Amazon EC2; memory=AWS Fargate",
		cloudBill([3]string{"0.5", "Amazon EC2", botAgent}, [3]string{"0.25", "AWS Fargate", botAgent},
			[3]string{"7", "Amazon EC2", "agent://example.test/idle"}))

	code, body, _ := admin.get(t, "/ai/runs/run-components")
	if code != 200 {
		t.Fatalf("GET /ai/runs/run-components: %d", code)
	}
	for _, want := range []string{
		"Measured by the gateway", "Measured plus allocated", "allocated by duration",
		"<td>Input</td>", "<td>Cache read</td>", "<td>Cache write, 5 minutes</td>",
		"<td>Cache write, 1 hour</td>", "<td>Output</td>", "<td>Guardrail charges</td>",
		"<td>Compute</td>", "<td>Memory</td>",
		"Tool results (estimate)", "3 of 4 sent calls", "0.0049",
		"/ai/runs",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the run page does not show %q", want)
		}
	}
	if strings.Contains(body, "component_map") {
		t.Error("the page asks for component_map although rows are mapped")
	}
	// The measured total of the published fixture, 0.031539, and never the sum
	// with the estimate (0.036420).
	if !strings.Contains(body, "0.031539") || strings.Contains(body, "0.036420") {
		t.Error("the measured total is not 0.031539, or an estimate is in a total")
	}
	_, runs, _ := admin.get(t, "/ai/runs")
	for _, want := range []string{`href="/ai/runs/run-components"`, "Cloud bill not in any run",
		"agent://example.test/idle", "7.00"} {
		if !strings.Contains(runs, want) {
			t.Errorf("/ai/runs does not show %q", want)
		}
	}
}

func TestTheRunPageSaysWhichSettingTurnsTheComponentsOn(t *testing.T) {
	admin := signedInAdmin(t)
	importRunCostExport(t, admin, "export-default.csv")
	importCloudBill(t, admin, "", cloudBill([3]string{"0.5", "Amazon EC2", botAgent}))
	code, body, _ := admin.get(t, "/ai/runs/run-components")
	if code != 200 {
		t.Fatalf("GET: %d", code)
	}
	for _, want := range []string{"component_map", "--spec 1.5", "8 192"} {
		if !strings.Contains(body, want) {
			t.Errorf("the page does not say %q", want)
		}
	}
	if strings.Contains(body, "<td>Compute</td>") {
		t.Error("a component with no map")
	}
}

func TestARunIDIsShownAsTextAndAnUnknownRunIsNotFound(t *testing.T) {
	admin := signedInAdmin(t)
	hostile := "a/b?<i>x</i>#1"
	importExportsWeb(t, admin, func(_, body string) string {
		return strings.ReplaceAll(body, "run-budget", hostile)
	}, "tokenfuse-focus-runs-2026-10-14.csv")
	_, runs, _ := admin.get(t, "/ai/runs")
	href := `href="/ai/runs/` + url.PathEscape(hostile) + `"`
	if !strings.Contains(strings.ReplaceAll(runs, "&amp;", "&"), href) {
		t.Errorf("/ai/runs has no link %s", href)
	}
	code, body, _ := admin.get(t, "/ai/runs/"+url.PathEscape(hostile))
	if code != 200 || strings.Contains(body, "<i>x</i>") || !strings.Contains(body, "&lt;i&gt;x") {
		t.Errorf("GET the hostile run: %d, raw markup %v", code, strings.Contains(body, "<i>x</i>"))
	}
	if code, _, _ := admin.get(t, "/ai/runs/no-such-run"); code != 404 {
		t.Errorf("an unknown run: %d, want 404", code)
	}
}
