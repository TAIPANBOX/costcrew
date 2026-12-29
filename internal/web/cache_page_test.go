package web_test

// Invariant 122 on the pages: the cache hit rate with its coverage on /ai and
// /kpis, and an outcome by model on /ai/runs that shows nothing under 30 runs.

import (
	"fmt"
	"strings"
	"testing"
)

func TestThePagesShowTheCacheHitRateOfThePublishedTrace(t *testing.T) {
	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	importExportsWeb(t, h, nil, parityExport)

	_, body, _ := h.get(t, "/ai")
	says(t, "/ai", reads(t, body, `id="cache"`, `id="price-basis"`),
		"7.6% of input tokens were read from the model's cache", "All 17 calls with input carry cache counts.")
	_, body, _ = h.get(t, "/kpis?period=2026-11")
	says(t, "/kpis", reads(t, body, `id="kpi-cache-hit-rate"`, "</tr>"), "7.6", "% of input tokens", "All 17 calls")

	_, body, _ = h.get(t, "/ai/runs")
	part := reads(t, body, `id="by-model"`, "By run")
	says(t, "/ai/runs", part, "Outcome by model", "Too few runs (fewer than 30)", "an observation")
	if strings.Contains(part, "%") {
		t.Errorf("a share is shown over fewer than 30 runs:\n%s", part)
	}
}

// plantRuns writes n runs of one call each, the first good of them successful.
func plantRuns(t *testing.T, h *harness, agent, model string, n, good int) {
	t.Helper()
	for i := range n {
		outcome := "abandoned"
		if i < good {
			outcome = "case_resolved"
		}
		if _, err := h.st.DB().Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,agent,model,run_id,outcome,billed_microusd,
			tokens_in,cache_read_tokens,cache_write_tokens,blocked,basis,tokens_out)
			VALUES('planted',(SELECT COALESCE(MAX(row_no),0)+1 FROM ai_calls),'2026-11-05T09:00:00Z','2026-11-05',?,?,?,?,500000,
			100,NULL,NULL,0,'settled',0)`, agent, model, fmt.Sprintf("%s-%s-%d", agent, model, i), outcome); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTheModelTableShowsAFigureFromThirtyRunsAndEscapesTheFilesNames(t *testing.T) {
	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	importExportsWeb(t, h, nil, parityExport)
	plantRuns(t, h, "<b>agent</b>", "<i>model</i>", 30, 20)
	for i := range 53 {
		plantRuns(t, h, "small", fmt.Sprintf("m%02d", i), 1, 1)
	}

	_, body, _ := h.get(t, "/ai/runs")
	part := reads(t, body, `id="by-model"`, "By run")
	says(t, "/ai/runs", part, "<b>agent</b> <i>model</i> 30 20 66% 0.75", "pairs with fewer than 30 runs, not listed")
	for _, raw := range []string{"<b>agent</b>", "<i>model</i>"} {
		if strings.Contains(body, raw) {
			t.Errorf("/ai/runs writes %s unescaped", raw)
		}
	}
	_, body, _ = h.get(t, "/ai")
	says(t, "/ai", reads(t, body, `id="cache"`, `id="price-basis"`), "of 100 calls with input", "<b>agent</b>")
	if strings.Contains(body, "<b>agent</b>") {
		t.Error("/ai writes an agent's name unescaped")
	}
}
