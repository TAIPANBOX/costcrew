package web_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
)

const (
	parity15        = "../../finops/testdata/parity/export-1.5.csv"
	bothShapesWide  = "tokenfuse-focus-both-shapes-default.csv"
	bothShapesWide5 = "tokenfuse-focus-both-shapes-1.5.csv"
)

// aiPages is every page and download that shows money or calls of the
// gateway's export.
func aiPages(month, team string) []string {
	return []string{"/", "/ai", "/ai?period=" + month, "/ai/runs", "/ai/runs?period=" + month, "/kpis",
		"/kpis?period=" + month, "/leadership", "/reconciliation", "/reconciliation/aws", "/engines", "/budgets",
		"/chargeback", "/chargeback?period=" + month, "/allocation", "/allocation?period=" + month, "/teams",
		"/team/" + team, "/desks", "/desk/ai", "/services", "/forecast", "/utilisation", "/anomalies", "/results",
		"/export/allocation.csv", "/export/gl.csv", "/export/showback.csv", "/export/exec-packet.md",
		"/export/results.md", "/export/results.csv", "/export/reconciliation.csv", "/export/reconciliation-aws.csv"}
}

// whatVaries is what a page shows that is not of the data: a form's token and
// the clock.
var whatVaries = regexp.MustCompile(`name="csrf" value="[^"]*"|nonce="[^"]*"|\d\d:\d\d(:\d\d)?( UTC|Z)?`)

// One trace, exported in either shape or in both, is the same on every page: the
// file a person happened to export must not decide a figure.
func TestEveryPageShowsTheSameOfEitherShapeOfTheExport(t *testing.T) {
	for name, c := range map[string]struct{ def, f15, month, team string }{
		"published": {parityExport, parity15, "2026-11", "support"},
		"wide":      {bothShapesWide, bothShapesWide5, "2026-12", "treasury"},
	} {
		t.Run(name, func(t *testing.T) {
			pages := func(files ...string) map[string]string {
				h := start(t)
				h.signUp(t, "owner1", "owner-password-2026")
				importExportsWeb(t, h, nil, files...)
				out := map[string]string{}
				for _, p := range aiPages(c.month, c.team) {
					code, body, _ := h.get(t, p)
					if code != 200 {
						t.Fatalf("%s: %d", p, code)
					}
					out[p] = whatVaries.ReplaceAllString(body, "")
				}
				return out
			}
			want := pages(c.def)
			if !strings.Contains(want["/ai?period="+c.month], c.month) || strings.Contains(want["/ai/runs?period="+c.month], "No AI calls") {
				t.Fatal("the pages show nothing of the export, so comparing them says nothing")
			}
			for what, got := range map[string]map[string]string{
				"the 1.5 file": pages(c.f15),
				"both files":   pages(c.def, c.f15),
			} {
				for _, p := range aiPages(c.month, c.team) {
					if got[p] != want[p] {
						t.Errorf("%s, read from %s, differs from the default export:\n%s", p, what, firstDifference(got[p], want[p]))
					}
				}
			}
		})
	}
}

func firstDifference(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := range g {
		if i >= len(w) || g[i] != w[i] {
			if i >= len(w) {
				w = append(w, "(nothing)")
			}
			return " got " + g[i] + "\nwant " + w[min(i, len(w)-1)]
		}
	}
	return "it ends early"
}

func TestTheConnectorsPageSaysBothShapesAreRead(t *testing.T) {
	c, ok := connectors.Get("tokenfuse-focus")
	if !ok {
		t.Fatal("no tokenfuse-focus connector")
	}
	says(t, "the connector", c.Note, "--spec 1.5", "EffectiveCost", "counted once")

	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	importExportsWeb(t, h, nil, parity15)
	_, body, _ := h.get(t, "/connectors/tokenfuse-focus")
	says(t, "/connectors/tokenfuse-focus", reads(t, body, "<main", "</main>"),
		"19 rows, 1 distinct agent, 6.53 total EffectiveCost", "because BilledCost is 0 in that shape", "--spec 1.5")
}

// The names a caller chose reach a download as text wherever a spreadsheet may
// split the cell, not only at its start.
func TestADownloadedUnitCannotStartAFormulaInTheMiddle(t *testing.T) {
	h := start(t)
	h.signUp(t, "owner1", "owner-password-2026")
	b, err := os.ReadFile(filepath.Join("..", "connectors", "testdata", bothShapesWide5))
	if err != nil || !strings.Contains(string(b), "north;'=south") {
		t.Fatalf("the file has no unit with a formula after a separator (%v)", err)
	}
	importExportsWeb(t, h, nil, bothShapesWide5)
	_, body, _ := h.get(t, "/export/allocation.csv?period=2026-12")
	if !strings.Contains(body, "north;'=south") || strings.Contains(body, "north;=south") {
		t.Errorf("the unit is not written as text after its separator:\n%s", body)
	}
}
