package web_test

import (
	"html"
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
		"1.29 to 1.31 USD per successful run", "7 ended with an outcome and 5 of them succeeded", "1 run set no outcome",
		"Previous rule: 0.73 USD per tagged call", "not the spending", "until v0.14.0")

	_, body, _ = h.get(t, "/ai")
	says(t, "/ai", reads(t, body, `id="cost-per-outcome"`, "By agent"),
		"1.29 to 1.31 USD per successful run", "divided by 5", "The range is open: 1 run set no outcome",
		"Previous rule: 0.73 USD per tagged call", "A run succeeded when that is case_resolved")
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

func TestThePagesRefuseWithNoSuccessfulRunAndKeepTheOldFigure(t *testing.T) {
	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	importExportsWeb(t, h, func(_, body string) string {
		return strings.ReplaceAll(body, "case_resolved", `<b>lost</b>`)
	}, parityExport)
	_, body, _ := h.get(t, "/kpis?period=2026-11")
	kpi := reads(t, body, `id="kpi-cost-per-outcome"`, "</tr>")
	says(t, "/kpis", kpi, "7 runs ended with an outcome this month and none of them", "Previous rule: 0.73", "cannot be computed")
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
	says(t, "the tile", tile, "0.02 to 0.07 USD per successful run", "previous: 0.03 USD per successful run", "no change stated", "Previous rule")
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
