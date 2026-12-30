package web_test

// Invariant 123 on the page: what a cell says when the money is not known, the
// labels of an estimate, and the lines a reader checks the bill by.

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/finops"
)

// raw is the part of a page between two texts, markup kept.
func raw(t *testing.T, page, from, to string) string {
	t.Helper()
	_, rest, ok := strings.Cut(page, from)
	if !ok {
		t.Fatalf("the page has no %s", from)
	}
	part, _, _ := strings.Cut(rest, to)
	return from + part
}

// cells are the texts of one component's row on the run page, tags dropped.
func cells(t *testing.T, body, name string) []string {
	t.Helper()
	row := raw(t, body, "<td>"+name+"</td>", "</tr>")
	var out []string
	for _, c := range strings.Split(row, "</td>") {
		out = append(out, strings.TrimSpace(regexp.MustCompile(`<[^>]*>`).ReplaceAllString(c, " ")))
	}
	return out
}

func wantCells(t *testing.T, body, name string, want ...string) {
	t.Helper()
	got := cells(t, body, name)
	for i, w := range want {
		if i+1 >= len(got) || strings.Join(strings.Fields(got[i+1]), " ") != w {
			t.Errorf("%s reads %q, want %q after the name", name, got, want)
			return
		}
	}
}

func get200(t *testing.T, h *harness, path string) string {
	t.Helper()
	code, body, _ := h.get(t, path)
	if code != 200 {
		t.Fatalf("GET %s: %d", path, code)
	}
	return body
}

func TestMoneyNotKnownByKindIsNeverPrintedAsZero(t *testing.T) {
	admin := signedInAdmin(t)
	importRunCostExport(t, admin, "export-default.csv")
	body := get200(t, admin, "/ai/runs/run-components")
	for name, tokens := range map[string]string{"Input": "6 731", "Cache read": "8 192",
		"Cache write, 5 minutes": "3 096", "Cache write, 1 hour": "1 000", "Output": "1 027"} {
		wantCells(t, body, name, tokens, "not split", "")
	}
	wantCells(t, body, "Guardrail charges", "", "0.000750", "")
	wantCells(t, body, "Not split by kind of token", "", "0.030789", "")
	if strings.Contains(body, "0.000000") {
		t.Error("the page prints 0.000000 for money nobody knows")
	}
	gaps := get200(t, admin, "/ai/runs/run-gaps")
	if row := cells(t, gaps, "Output"); row[2] != "not split" || row[3] != "not split" {
		t.Errorf("run-gaps output reads %q, want both amounts not split", row)
	}
}

func TestAMixedRunSaysHowManyTokensEachAmountCovers(t *testing.T) {
	admin := signedInAdmin(t)
	dir := t.TempDir()
	for name, shift := range map[string]bool{"export-1.5.csv": false, "export-default.csv": true} {
		data, err := os.ReadFile(filepath.Join("..", "finops", "testdata", "run-cost", name))
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if shift {
			text = strings.ReplaceAll(text, "2026-11-02T", "2026-11-03T")
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	importFrom(t, admin, "tokenfuse-focus", url.Values{"path": {dir}})
	body := get200(t, admin, "/ai/runs/run-components")
	wantCells(t, body, "Output", "2 054", "0.009645 covers 1 027 of 2 054 tokens", "")
	if !strings.Contains(body, "says how many of its tokens it covers") {
		t.Error("the page does not say what a partly known amount is")
	}
}

func TestTheRunPageLabelsWhatIsAnEstimate(t *testing.T) {
	admin := signedInAdmin(t)
	importRunCostExport(t, admin, "export-1.5.csv")
	body := get200(t, admin, "/ai/runs/run-gaps")
	for _, want := range []string{
		"<th class=\"num\">Fallback-priced estimate</th>",
		"0.045001 more is priced at the fallback rate, an estimate, and is not in it",
		"2 of its amounts were settled at the gateway's own estimate of their cost",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the page does not say %q", want)
		}
	}
	if _, err := admin.st.DB().Exec(`UPDATE ai_calls SET tool_result_new_tokens_est=NULL, tool_result_count=NULL,
		price_basis=CASE WHEN ts='2026-11-02T09:00:05Z' THEN 'fallback' ELSE price_basis END WHERE run_id='run-components'`); err != nil {
		t.Fatal(err)
	}
	body = get200(t, admin, "/ai/runs/run-components")
	if !strings.Contains(body, "1 of them priced at the fallback rate") {
		t.Error("the tool estimate does not say that a fallback-priced call is in it")
	}
	if !strings.Contains(body, "results counted: unknown") {
		t.Error("a count no row carries is not said to be unknown")
	}
}

func TestTheRunsPageShowsWhereEveryMappedAmountWent(t *testing.T) {
	admin := signedInAdmin(t)
	importRunCostExport(t, admin, "export-1.5.csv")
	line := func(amount, effective, category, start, end, service, agent string) string {
		return amount + "," + effective + ",USD," + category + "," + start + "," + end + ",AWS," + service +
			",111122223333,x,\"{\"\"agent\"\":\"\"" + agent + "\"\"}\"\n"
	}
	day := func(amount, category, d, agent string) string {
		return line(amount, "", category, "2026-11-"+d+"T00:00:00Z", "2026-11-"+d+"T23:00:00Z", "Amazon EC2", agent)
	}
	importCloudBill(t, admin, "compute=Amazon EC2; storage=Amazon S3",
		strings.Replace(cloudBillHead, "BilledCost,", "BilledCost,EffectiveCost,", 1)+
			line("0", "0.5", "Usage", "2026-11-02T00:00:00Z", "2026-11-02T23:00:00Z", "Amazon EC2", botAgent)+
			day("0.000049", "Usage", "03", botAgent)+day("-0.000049", "Credit", "04", botAgent)+
			day("2", "Usage", "02", "")+day("4", "Tax", "02", botAgent)+
			line("300", "", "Usage", "2026-11-01T00:00:00Z", "2026-12-01T00:00:00Z", "Amazon S3", botAgent))
	body := get200(t, admin, "/ai/runs")
	check := raw(t, body, `id="cloud-check"`, "</table>")
	for _, want := range [][2]string{
		{"Allocated to runs by duration", "0.500000"}, {"On a day its agent had no run", "0.000000"},
		{"Names no usable agent", "2.000000"}, {"In a bill row longer than a day", "300.000000"},
		{"Purchase and Tax rows", "4.000000"}, {"Mapped by component_map", "306.500000"},
	} {
		row := raw(t, check, want[0], "</tr>")
		if !strings.Contains(row, ">"+want[1]+"<") {
			t.Errorf("%s reads %s, want %s", want[0], row, want[1])
		}
	}
	for _, want := range []string{
		"0.500000 is <code>EffectiveCost</code>", "306.000000 is <code>BilledCost</code>",
		"first to last call", "idle time", "every month",
		"A credit row with no <code>SkuMeter</code> matches no rule that names a meter",
		"2026-11-01T00:00:00Z to 2026-12-01T00:00:00Z", "daily or hourly export",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/ai/runs does not say %q", want)
		}
	}
	// Six decimals, so the division can be checked from the page; newest first.
	outside := raw(t, body, `id="outside-runs"`, "</table>")
	a, b := strings.Index(outside, "-0.000049"), strings.LastIndex(outside, ">0.000049<")
	if a < 0 || b < 0 || a > b {
		t.Errorf("the unallocated amounts are not exact, or not newest first: %s", outside)
	}
	run := get200(t, admin, "/ai/runs/run-components")
	if !strings.Contains(run, "2026-11-03 Compute 0.000049") || !strings.Contains(run, "EffectiveCost") {
		t.Error("the run page rounds the unallocated amount, or does not name the bill's column")
	}
}

func TestTheRunsPageListsAHundredUnallocatedRowsAndTheRunPageTwenty(t *testing.T) {
	admin := signedInAdmin(t)
	importRunCostExport(t, admin, "export-1.5.csv")
	bill := cloudBillHead
	for d := 1; d <= 105; d++ {
		at := time.Date(2026, 5, d, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
		bill += fmt.Sprintf("0.000%03d", d) + ",USD,Usage," + at + "T00:00:00Z," + at + "T23:00:00Z,AWS,Amazon EC2,111122223333,x,\"{\"\"agent\"\":\"\"" + botAgent + "\"\"}\"\n"
	}
	importCloudBill(t, admin, "compute=Amazon EC2", bill)
	outside := raw(t, get200(t, admin, "/ai/runs"), `id="outside-runs"`, `<footer`)
	if n := strings.Count(outside, "<td>Compute</td>"); n != 100 {
		t.Errorf("%d rows listed, want 100", n)
	}
	if !strings.Contains(outside, "And 5 older rows, not listed.") {
		t.Error("the page does not say that 5 more are left out")
	}
	run := get200(t, admin, "/ai/runs/run-components")
	if n := strings.Count(run, " Compute 0.000"); n != 20 || !strings.Contains(run, "and 85 older") {
		t.Errorf("the run page lists %d days, want the newest 20 and the count of the rest", n)
	}
}

func TestARunOfDotsOpensItsPage(t *testing.T) {
	admin := signedInAdmin(t)
	for _, id := range []string{".", ".."} {
		admin := admin
		if id == ".." {
			admin = signedInAdmin(t)
		}
		importExportsWeb(t, admin, func(_, body string) string { return strings.ReplaceAll(body, "run-budget", id) },
			"tokenfuse-focus-runs-2026-10-14.csv")
		href := finops.RunRow{RunID: id}.Href()
		// What a browser asks for after it folds the dots of the path.
		u, err := url.Parse("http://x" + href)
		if err != nil {
			t.Fatal(err)
		}
		asked := u.JoinPath().RequestURI()
		if body := get200(t, admin, asked); !strings.Contains(body, "<p><code>"+id+"</code></p>") {
			t.Errorf("run %q: %s opens another page", id, asked)
		}
	}
}

func TestARunPageKeepsItsMeasuredFigureWhenTheBillDoesNotFit(t *testing.T) {
	admin := signedInAdmin(t)
	importRunCostExport(t, admin, "export-1.5.csv")
	importCloudBill(t, admin, "compute=Amazon EC2", cloudBill([3]string{"1", "Amazon EC2", botAgent}, [3]string{"2", "Amazon EC2", botAgent}))
	if _, err := admin.st.DB().Exec(`UPDATE cloud_focus_rows SET split_microusd=9223372036854775807`); err != nil {
		t.Fatal(err)
	}
	body := get200(t, admin, "/ai/runs/run-components")
	if !strings.Contains(body, "0.031539") || !strings.Contains(body, "too large to add up in 64 bits") {
		t.Error("the page lost the measured figure, or does not say why the bill's part is absent")
	}
	if !strings.Contains(get200(t, admin, "/ai/runs"), "No table: the cloud bill's amounts are too large to add up in 64 bits.") {
		t.Error("/ai/runs does not refuse the bill's part")
	}
}

func TestACreditLargerThanTheUsageIsExplained(t *testing.T) {
	admin := signedInAdmin(t)
	importRunCostExport(t, admin, "export-1.5.csv")
	importCloudBill(t, admin, "compute=Amazon EC2", cloudBill([3]string{"-3", "Amazon EC2", botAgent}))
	if body := get200(t, admin, "/ai/runs/run-components"); !strings.Contains(body, "Credits on the bill are more than its usage here") {
		t.Error("a total under the measured figure has no word for why")
	}
}

func TestAViewerReadsARunByComponent(t *testing.T) {
	h := start(t)
	h.signUp(t, "boss", "boss-password-2026")
	importRunCostExport(t, h.as(t, "boss", "boss-password-2026"), "export-1.5.csv")
	if ok, err := h.au.Create("watcher", "watcher-password-2026", "viewer"); err != nil || !ok {
		t.Fatalf("creating a viewer: %v %v", ok, err)
	}
	get200(t, h.as(t, "watcher", "watcher-password-2026"), "/ai/runs/run-components")
}

func TestAMonthTooLargeToAddUpRefusesItsTableAndKeepsThePage(t *testing.T) {
	admin := signedInAdmin(t)
	importRunCostExport(t, admin, "export-1.5.csv")
	if _, err := admin.st.DB().Exec(`UPDATE ai_calls SET billed_microusd=9223372036854775807, identity_reason='agent_id_not_allowed', agent='bot-'||row_no
		WHERE blocked=0 AND run_id='run-no-estimate'`); err != nil {
		t.Fatal(err)
	}
	if body := get200(t, admin, "/ai/runs"); !strings.Contains(raw(t, body, `id="by-run"`, "</div>\n</div>"), "too large to add up in 64 bits") {
		t.Error("/ai/runs does not refuse the table of runs")
	}
	if body := get200(t, admin, "/ai"); !strings.Contains(body, "Calls forwarded under identity warn mode are not shown") {
		t.Error("/ai does not say that the warned calls do not add up")
	}
}

func TestMeasuresWithNoNumericTargetAreSortedApart(t *testing.T) {
	admin := signedInAdmin(t)
	body := get200(t, admin, "/kpis?sort=verdict&dir=asc")
	marks := regexp.MustCompile(`>(misses|meets|no verdict: no data|no verdict: the target has no number)</span>`).FindAllStringSubmatch(body, -1)
	order := ""
	for _, m := range marks {
		if !strings.HasSuffix(order, m[1]+" ") {
			order += m[1] + " "
		}
	}
	if order != "no verdict: no data misses no verdict: the target has no number meets " {
		t.Errorf("the verdicts come as %q, want no data, then misses, then no number, then meets", order)
	}
}
