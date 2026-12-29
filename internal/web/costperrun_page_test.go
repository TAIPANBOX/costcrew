package web_test

import (
	"fmt"
	"html"
	"math"
	"regexp"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/finops"
)

const parityExport = "../../finops/testdata/parity/export-default.csv"

var anyTag = regexp.MustCompile(`<[^>]*>`)

// reads is a part of a page as a person reads it: from the first marker to the
// second, without the markup.
func reads(t *testing.T, page, from, to string) string {
	t.Helper()
	_, rest, ok := strings.Cut(page, from)
	if !ok {
		t.Fatalf("the page has no %s", from)
	}
	part, _, _ := strings.Cut(rest, to)
	return strings.Join(strings.Fields(html.UnescapeString(anyTag.ReplaceAllString("<"+part, " "))), " ")
}

// gone is a page without the figure counted by tagged calls, which v0.14.0
// removed.
func gone(t *testing.T, what, page string) {
	t.Helper()
	for _, old := range []string{"Previous rule", "per tagged call", "until v0.14.0"} {
		if strings.Contains(page, old) {
			t.Errorf("%s still says %q", what, old)
		}
	}
}

func says(t *testing.T, what, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("%s does not say %q:\n%s", what, w, got)
		}
	}
}

func TestThePagesShowTheCostOfASuccessfulRunAsARange(t *testing.T) {
	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	importExportsWeb(t, h, nil, parityExport)

	_, body, _ := h.get(t, "/kpis?period=2026-11")
	says(t, "/kpis", reads(t, body, `id="kpi-cost-per-outcome"`, "</tr>"),
		"1.29 to 1.31 USD per successful run", "7 ended with an outcome and 5 of them succeeded", "1 run set no outcome")
	gone(t, "/kpis", body)

	_, body, _ = h.get(t, "/ai")
	says(t, "/ai", reads(t, body, `id="cost-per-outcome"`, "By agent"),
		"1.29 to 1.31 USD per successful run", "divided by 5", "The range is open: 1 run set no outcome",
		"A run succeeded when that is case_resolved")
	gone(t, "/ai", body)
	if strings.Contains(body, "business outcomes instead") {
		t.Error("/ai speaks of a business outcome feed this console does not have")
	}

	_, body, _ = h.get(t, "/ai/runs")
	says(t, "/ai/runs", reads(t, body, `id="outcomes"`, "By run"),
		"case_resolved counts as a success 5 13 0 6.02 1.20",
		"abandoned does not count as a success 1 2 1 0.41 0.41",
		"escalated does not count as a success 1 1 0 0.0041 0.0041",
		"(untagged) never set an outcome 1 2 0 0.10 0.10",
		"1.29 to 1.31")

	// The same words with another setting: abandoned counts too.
	if err := connectors.Save(h.st.DB(), "tokenfuse-focus", map[string]string{"success_outcomes": "case_resolved,abandoned"}); err != nil {
		t.Fatal(err)
	}
	_, body, _ = h.get(t, "/ai")
	says(t, "/ai with two successes", reads(t, body, `id="cost-per-outcome"`, "By agent"),
		"1.07 to 1.09 USD per successful run", "case_resolved or abandoned")
	// And one that cannot be used: no figure, and the page still opens.
	if err := connectors.Save(h.st.DB(), "tokenfuse-focus", map[string]string{"success_outcomes": strings.Repeat("x", 900)}); err != nil {
		t.Fatal(err)
	}
	for path, from := range map[string]string{"/ai": `id="cost-per-outcome"`, "/ai/runs": `<h2>By outcome`} {
		code, body, _ := h.get(t, path)
		if code != 200 {
			t.Fatalf("%s answers %d on a setting that cannot be used", path, code)
		}
		if got := reads(t, body, from, "<h2>By "); !strings.Contains(got, "not usable") || strings.Contains(got, "USD per successful run") {
			t.Errorf("%s on a setting that cannot be used:\n%s", path, got)
		}
	}
}

func TestThePagesRefuseWithNoSuccessfulRun(t *testing.T) {
	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	importExportsWeb(t, h, func(_, body string) string {
		return strings.ReplaceAll(body, "case_resolved", `<b>lost</b>`)
	}, parityExport)
	_, body, _ := h.get(t, "/kpis?period=2026-11")
	kpi := reads(t, body, `id="kpi-cost-per-outcome"`, "</tr>")
	says(t, "/kpis", kpi, "7 runs ended with an outcome this month and none of them", "cannot be computed")
	gone(t, "/kpis", body)
	if strings.Contains(kpi, "per successful run") {
		t.Errorf("a refusal carries a figure:\n%s", kpi)
	}
	_, body, _ = h.get(t, "/ai")
	says(t, "/ai", reads(t, body, `id="cost-per-outcome"`, "By agent"), "No figure: 7 runs ended")
	_, body, _ = h.get(t, "/ai/runs")
	if !strings.Contains(body, "&lt;b&gt;lost&lt;/b&gt;") || strings.Contains(body, "<b>lost") {
		t.Error("an outcome from a file is not escaped on /ai/runs")
	}
}

// Two months counted alike but for a range say why no change is stated.
func TestTheLeadershipTileStatesNoChangeAcrossAnOpenRange(t *testing.T) {
	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	period, previous := executiveMonths(t, h)
	plantCostPerOutcomeCall(t, h, period, "cur", 20000)
	plantCostPerOutcomeCall(t, h, previous, "prev", 30000)
	if _, err := h.st.DB().Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,run_id,agent,model,tokens_in,tokens_out,billed_microusd,blocked,basis)
		VALUES('x',1,?1||'-11T00:00:00Z',?1||'-11','open','a','m',1,1,50000,0,'settled')`, period); err != nil {
		t.Fatal(err)
	}
	_, body, _ := h.get(t, "/leadership")
	tile := reads(t, body, `id="figure-cost-per-outcome"`, `<p class="note">`)
	says(t, "the tile", tile, "0.02 to 0.07 USD per successful run", "previous: 0.03 USD per successful run", "no change stated")
	gone(t, "/leadership", body)
	if strings.Contains(tile, "change: ") {
		t.Errorf("the tile states a change across an open range:\n%s", tile)
	}
}

func executiveMonths(t *testing.T, h *harness) (period, previous string) {
	t.Helper()
	_, period, previous, err := finops.Executive(h.st.DB())
	if err != nil || previous == "" {
		t.Fatal(period, previous, err)
	}
	return period, previous
}

// plantRun is one run of one call, with the ledger row a call that is spend has.
func plantRun(t *testing.T, h *harness, month, run, model, basis, outcome string, blocked bool, micros int64) {
	t.Helper()
	db := h.st.DB()
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,team,run_id,agent,model,tokens_in,tokens_out,billed_microusd,blocked,basis,
		price_basis,outcome,step) VALUES(?1,1,?2||'-10T12:00:00Z',?2||'-10','ops',?1,'agent-of-'||?3,?3,100,50,?4,?5,'settled',NULLIF(?6,''),NULLIF(?7,''),1)`,
		run, month, model, micros, blocked, basis, outcome); err != nil {
		t.Fatal(err)
	}
	if blocked || basis == "fallback" {
		return
	}
	if _, err := db.Exec(`INSERT INTO charges(source,day,service,team,category,billed_cents,quantity,unit,meter,model,provenance)
		VALUES('ai',?1||'-10','API','ops','Usage',?2,150,'tokens',?3,?3,'tokenfuse-focus')`, month, micros/10_000, model); err != nil {
		t.Fatal(err)
	}
}

// Every page that shows the figure says what the figure does not hold.
func TestEveryPageNamesTheEstimateTheFigureLeavesOut(t *testing.T) {
	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	period, _ := executiveMonths(t, h)
	plantRun(t, h, period, "r1", "small", "book", "case_resolved", false, 1_000_000)
	for _, run := range []string{"r2", "r3", "r4"} {
		plantRun(t, h, period, run, "unlisted", "fallback", "case_resolved", false, 5_000_000)
	}
	const missing = "15.00 more was priced at the gateway's fallback rate"
	pages := func(want ...string) {
		t.Helper()
		for _, p := range []struct{ path, from, to string }{
			{"/kpis?period=" + period, `id="kpi-cost-per-outcome"`, "</tr>"},
			{"/leadership", `id="figure-cost-per-outcome"`, `<p class="note">`},
			{"/ai", `id="cost-per-outcome"`, "By agent"},
			{"/ai/runs", `id="outcomes"`, "By run"},
		} {
			_, body, _ := h.get(t, p.path)
			says(t, p.path, reads(t, body, p.from, p.to), want...)
		}
	}
	pages("0.25", missing, "the figure is too low")
	_, body, _ := h.get(t, "/ai")
	gone(t, "/ai", body)
	_, body, _ = h.get(t, "/ai/runs")
	says(t, "/ai/runs", reads(t, body, `id="outcomes"`, "By run"), "+ 15.00 fallback-priced, not in this cost 0.25 too low: without the fallback-priced amount")

	// Nothing but the estimates: every page refuses with the reason.
	if _, err := h.st.DB().Exec(`DELETE FROM ai_calls WHERE run_id='r1'`); err != nil {
		t.Fatal(err)
	}
	pages("3 runs succeeded this month and every amount of the month, 15.00 together, was priced at the gateway's fallback rate", "no cost to divide")
	_, body, _ = h.get(t, "/ai/runs")
	if got := reads(t, body, `id="outcomes"`, "By run"); !strings.Contains(got, "not in this cost —") {
		t.Errorf("the mean of runs that are all estimates is a figure:\n%s", got)
	}
}

// No action is no figure per action, and a run that has no row is named.
func TestTheActionsColumnLosesNoRunAndPrintsNoZero(t *testing.T) {
	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	period, _ := executiveMonths(t, h)
	plantRun(t, h, period, "quiet", "small", "book", "", false, 2_000_000)
	plantRun(t, h, period, "refused", "large", "", "case_resolved", true, 0)
	plantRun(t, h, period, "estimated", "unlisted", "fallback", "abandoned", false, 5_000_000)
	_, body, _ := h.get(t, "/ai")
	table := reads(t, body, `<h2>Price and volume`, `id="cost-per-outcome"`)
	says(t, "the table", table, "2 more runs ended with an outcome and are in no row above", " 0 —")
	if strings.Contains(table, "0 0.00") {
		t.Errorf("a row with no action has a cost per action:\n%s", table)
	}
}

// A month too large to add up refuses the figure, and the page still opens.
func TestTheAIPageOpensOnAMonthTooLargeToAddUp(t *testing.T) {
	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	period, _ := executiveMonths(t, h)
	plantRun(t, h, period, "r1", "small", "book", "case_resolved", false, 1<<62)
	plantRun(t, h, period, "r2", "large", "book", "case_resolved", false, 1<<62)
	code, body, _ := h.get(t, "/ai")
	if code != 200 {
		t.Fatalf("/ai answers %d", code)
	}
	says(t, "/ai", reads(t, body, `id="cost-per-outcome"`, "By agent"), "No figure: the month's amounts are too large to add up")
	if table := reads(t, body, `<h2>Price and volume`, `id="cost-per-outcome"`); !strings.Contains(table, " 1 ") || strings.Contains(table, "fixed ratio") {
		t.Errorf("the actions went with the figure:\n%s", table)
	}
}

func TestTheDoorsNameWhatIsNotInTheirSpend(t *testing.T) {
	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	period, _ := executiveMonths(t, h)
	plantRun(t, h, period, "r1", "small", "book", "", false, 1_000_000)
	plantRun(t, h, period, "r2", "unlisted", "fallback", "", false, 5_000_000)
	const want = "1.00 + 5.00 fallback-priced, not in spend"
	_, body, _ := h.get(t, "/engines")
	says(t, "/engines with one door", reads(t, body, "Where the imported AI spend came through", "</div>"), want)
	plantRun(t, h, period, "r3", "small", "book", "", false, 2_000_000)
	if _, err := h.st.DB().Exec(`UPDATE ai_calls SET door='openai-wire' WHERE run_id='r3'`); err != nil {
		t.Fatal(err)
	}
	for path, to := range map[string]string{"/engines": "</ul>", "/ai/runs": "</header>"} {
		_, body, _ := h.get(t, path)
		says(t, path+" with two doors", reads(t, body, map[string]string{"/engines": "Where the imported AI spend came through", "/ai/runs": "<h1>Runs"}[path], to), want)
	}
}

// The runs past the end of the list are added up with what is not in their spend.
func TestTheRunsNotListedNameTheirEstimate(t *testing.T) {
	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	period, _ := executiveMonths(t, h)
	for i := 0; i < 201; i++ {
		plantRun(t, h, period, fmt.Sprint("r", i), "unlisted", "fallback", "", false, 5_000_000)
	}
	_, body, _ := h.get(t, "/ai/runs")
	says(t, "/ai/runs", reads(t, body, "<p class=\"note\">And ", "</p>"), "1 more run", "and 5.00 fallback-priced that is not in spend, not listed")
}

// The AI page opens when the price basis cannot be added up, and says so.
func TestTheAIPageRefusesThePriceBasisItCannotAdd(t *testing.T) {
	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	period, _ := executiveMonths(t, h)
	plantRun(t, h, period, "r1", "small", "book", "case_resolved", true, 0)
	for _, run := range []string{"big1", "big2"} {
		if _, err := h.st.DB().Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,run_id,agent,model,tokens_in,tokens_out,billed_microusd,
			blocked,basis,price_basis) VALUES(?1,1,?2||'-10T12:00:00Z',?2||'-10',?1,?1,?1,1,1,?3,0,'settled','book')`,
			run, period, int64(math.MaxInt64/2+1)); err != nil {
			t.Fatal(err)
		}
	}
	code, body, _ := h.get(t, "/ai")
	if code != 200 {
		t.Fatalf("/ai answers %d", code)
	}
	says(t, "/ai", reads(t, body, `id="price-basis"`, `id="pii"`), "too large to add up")
}
