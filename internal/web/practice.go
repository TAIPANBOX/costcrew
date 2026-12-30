package web

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/anomaly"
	"github.com/TAIPANBOX/costcrew/internal/crew"
	"github.com/TAIPANBOX/costcrew/internal/estate"
	"github.com/TAIPANBOX/costcrew/internal/finops"
	"github.com/TAIPANBOX/costcrew/internal/money"
	"github.com/TAIPANBOX/costcrew/internal/world"
)

var (
	tplKPIs        = page("kpis.html")
	tplUtilisation = page("utilisation.html")
	tplSaaS        = page("saas.html")
	tplAI          = page("ai.html")
	tplAIRuns      = page("ai_runs.html")
	tplAIRun       = page("ai_run.html")
)

func (s *Server) kpis(w http.ResponseWriter, r *http.Request) {
	if s.guard(w, r) == nil {
		return
	}
	p, _ := s.period(r)
	ks, err := finops.KPIs(s.db, p)
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	caps, err := finops.Maturity(s.db, p)
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	reporting, blocked, meeting := finops.KPICounts(ks)
	// Default: grouped, which is how the library is meant to be read. Sorting
	// by verdict is the other thing somebody wants, and it is one click.
	srt := readSort(r, "group", false)
	applySort(ks, srt, map[string]func(a, b finops.KPI) int{
		"group": func(a, b finops.KPI) int { return cmpString(a.Group, b.Group) },
		"kpi":   func(a, b finops.KPI) int { return cmpString(a.Name, b.Name) },
		"value": func(a, b finops.KPI) int { return cmpString(a.Value, b.Value) },
		"verdict": func(a, b finops.KPI) int {
			// Refusals first, then below target, then met: the page's own
			// argument is that the refusals are the part worth reading.
			rank := func(k finops.KPI) int {
				switch {
				case k.Blocked != "":
					return 0
				case k.NoNumber:
					return 2
				case !k.Meets:
					return 1
				}
				return 3
			}
			return cmpInt(rank(a), rank(b))
		},
	}, "group")
	s.render(w, tplKPIs, struct {
		shell
		KPIs                        []finops.KPI
		Caps                        []finops.Capability
		Levels                      []string
		Reporting, Blocked, Meeting int
		Sort                        sortSpec
	}{s.shellFor(r, "KPIs", "kpis"), ks, caps, finops.Levels(),
		reporting, blocked, meeting, srt})
}

func (s *Server) utilisation(w http.ResponseWriter, r *http.Request) {
	if s.guard(w, r) == nil {
		return
	}
	var candidates, fine int
	var saving money.Cents
	for _, u := range world.UtilisationRows {
		if u.Advice != "" {
			candidates++
			saving += u.Saving
		} else {
			fine++
		}
	}
	rows := copyOf(world.UtilisationRows)
	sp := readSort(r, "saving", true)
	applySort(rows, sp, map[string]func(x, y world.Utilisation) int{
		"desk":     func(x, y world.Utilisation) int { return cmpString(x.Source, y.Source) },
		"service":  func(x, y world.Utilisation) int { return cmpString(x.Service, y.Service) },
		"team":     func(x, y world.Utilisation) int { return cmpString(x.Team, y.Team) },
		"resource": func(x, y world.Utilisation) int { return cmpString(x.Resource, y.Resource) },
		"kind":     func(x, y world.Utilisation) int { return cmpString(x.Kind, y.Kind) },
		"cpu":      func(x, y world.Utilisation) int { return cmpFloat(x.P95CPU, y.P95CPU) },
		"mem":      func(x, y world.Utilisation) int { return cmpFloat(x.P95Mem, y.P95Mem) },
		"monthly":  func(x, y world.Utilisation) int { return cmpInt64(int64(x.Monthly), int64(y.Monthly)) },
		"saving":   func(x, y world.Utilisation) int { return cmpInt64(int64(x.Saving), int64(y.Saving)) },
	}, "saving")
	s.render(w, tplUtilisation, struct {
		shell
		Rows             []world.Utilisation
		Candidates, Fine int
		Saving           money.Cents
		Sort             sortSpec
	}{s.shellFor(r, "Utilisation", "utilisation"), rows,
		candidates, fine, saving, sp})
}

func (s *Server) saas(w http.ResponseWriter, r *http.Request) {
	if s.guard(w, r) == nil {
		return
	}
	// The store first, the generated world only when nothing has been
	// imported: the same rule the AI page holds between finops.AIUnits and
	// world.AIUnits(), reused here rather than reinvented. A generated
	// licence never reaches this table (world.Licences stays in memory), so
	// "any rows at all" is the whole test for which one is showing.
	imported, err := finops.Licences(s.db)
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	real := len(imported) > 0
	licences := world.Licences
	if real {
		licences = imported
	}

	var idle, issued int
	var waste money.Cents
	for _, l := range licences {
		idle += l.Idle()
		issued += l.Issued
		waste += l.Waste()
	}
	// Ninety days from the estate's own last day, not from today: the fixture
	// is dated, and a renewal calendar measured against the wall clock would
	// quietly empty as time passed. This tile is about cloud COMMITMENTS
	// specifically (world.Commitments has no imported counterpart), left
	// untouched by the licence swap above; the newly-imported SaaS SEAT
	// renewals have their own ninety-day view in the analyst packet
	// (internal/deliver's renewalsSection), not folded into this tile.
	soon := len(world.ExpiringWithin(90, world.LastDay))
	rows := copyOf(licences)
	sp := readSort(r, "waste", true)
	applySort(rows, sp, map[string]func(x, y world.Licence) int{
		"vendor":  func(x, y world.Licence) int { return cmpString(x.Vendor, y.Vendor) },
		"product": func(x, y world.Licence) int { return cmpString(x.Product, y.Product) },
		"team":    func(x, y world.Licence) int { return cmpString(x.Team, y.Team) },
		"issued":  func(x, y world.Licence) int { return cmpInt(x.Issued, y.Issued) },
		"active":  func(x, y world.Licence) int { return cmpInt(x.Active30, y.Active30) },
		"idle":    func(x, y world.Licence) int { return cmpInt(x.Idle(), y.Idle()) },
		"seat":    func(x, y world.Licence) int { return cmpInt64(int64(x.PerSeat), int64(y.PerSeat)) },
		"waste":   func(x, y world.Licence) int { return cmpInt64(int64(x.Waste()), int64(y.Waste())) },
		"renews":  func(x, y world.Licence) int { return cmpString(x.Renews, y.Renews) },
	}, "waste")
	commRows, commReal, err := finops.Commitments(s.db)
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	comms := copyOf(commRows)
	cp := readSortNamed(r, "csort", "used", false)
	applySort(comms, cp, map[string]func(x, y world.Commitment) int{
		"desk":    func(x, y world.Commitment) int { return cmpString(x.Source, y.Source) },
		"name":    func(x, y world.Commitment) int { return cmpString(x.Name, y.Name) },
		"kind":    func(x, y world.Commitment) int { return cmpString(x.Kind, y.Kind) },
		"hourly":  func(x, y world.Commitment) int { return cmpInt64(int64(x.Hourly), int64(y.Hourly)) },
		"used":    func(x, y world.Commitment) int { return cmpFloat(x.Used, y.Used) },
		"expires": func(x, y world.Commitment) int { return cmpString(x.Expires, y.Expires) },
	}, "used")
	s.render(w, tplSaaS, struct {
		shell
		Rows            []world.Licence
		Commitments     []world.Commitment
		CommitmentsReal bool
		Waterline       float64
		Waste           money.Cents
		Idle            int
		Issued          int
		Soon            int
		Real            bool
		Sort            sortSpec
		SortCommitments sortSpec
	}{s.shellFor(r, "SaaS", "saas"), rows, comms, commReal,
		world.Waterline, waste, idle, issued, soon, real, sp, cp})
}

func (s *Server) ai(w http.ResponseWriter, r *http.Request) {
	if s.guard(w, r) == nil {
		return
	}
	month := world.LastDay[:7]
	// Real data first: it lands on whatever month the imported file covers,
	// not necessarily the generated world's own last day, and a page that
	// only ever looked at world.LastDay would show nothing real just
	// because the file was for a different month.
	if latest, ok, err := finops.LatestRealAIMonth(s.db); err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	} else if ok {
		month = latest
	}

	// The store first, the generated world only when the store has nothing
	// for this month: real rows from a connector like tokenfuse-focus
	// replace the fixture entirely once they exist, rather than sitting
	// beside it, which is what refusal 1 in the reader itself guarantees.
	// The runs once, for the table's Actions and for the figure below it. A month
	// or a setting the figure cannot be made of refuses the figure alone.
	outcomes, err := finops.Outcomes(s.db, month)
	outcomesRefused := finops.OutcomesRefusal(err)
	if err != nil && outcomesRefused == "" {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	table, err := finops.AIUnits(s.db, month, outcomes)
	if errors.Is(err, finops.ErrTooLarge) {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	rows, hasOutcomes := table.Units, table.Tagged
	// The month's admitted calls by the price the gateway settled them at
	// (invariant 103). A month whose every call was priced off the book has
	// no row in the ledger and is still a month of real calls.
	// A month too large to add up refuses that panel and not the page.
	basis, err := finops.PriceBases(s.db, month)
	basisRefused := ""
	if errors.Is(err, finops.ErrTooLarge) {
		basisRefused = err.Error()
	} else if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	real := len(rows) > 0 || basis.Calls() > 0 || basisRefused != ""
	if !real {
		for _, u := range world.AIUnits() {
			if u.Month != month {
				continue
			}
			rows = append(rows, u)
		}
	}
	var total money.Cents
	var tokens int64
	for _, u := range rows {
		total += u.Cost
		tokens += u.Tokens
	}

	var agentRows []finops.AgentAIRow
	var mixedNote, exportNote string
	var blockedBy []finops.ReasonCount
	var warn finops.IdentityWarn
	var pii finops.PIILetThrough
	fromFeed := false
	var cache finops.CacheShare
	cacheRefused, warnRefused := "", ""
	if real {
		cache, err = finops.CacheHits(s.db, month)
		if errors.Is(err, finops.ErrTooManyTokens) {
			cacheRefused = err.Error()
		} else if err != nil {
			http.Error(w, "store unavailable", http.StatusInternalServerError)
			return
		}
		if fromFeed, err = finops.HasOutcomeFeed(s.db, month); err != nil {
			http.Error(w, "store unavailable", http.StatusInternalServerError)
			return
		}
		if pii, err = finops.PIIFindings(s.db, month); err != nil {
			http.Error(w, "store unavailable", http.StatusInternalServerError)
			return
		}
		if warn, err = finops.IdentityWarnings(s.db, month); errors.Is(err, finops.ErrTooLarge) {
			warnRefused = err.Error()
		} else if err != nil {
			http.Error(w, "store unavailable", http.StatusInternalServerError)
			return
		}
		if agentRows, err = finops.AIByAgent(s.db, month); err != nil {
			http.Error(w, "store unavailable", http.StatusInternalServerError)
			return
		}
		if blockedBy, err = finops.BlockedByReason(s.db, month); err != nil {
			http.Error(w, "store unavailable", http.StatusInternalServerError)
			return
		}
		before, from170, err := finops.ExportMix(s.db, month)
		if err != nil {
			http.Error(w, "store unavailable", http.StatusInternalServerError)
			return
		}
		exportNote = finops.ExportMixNote(before, from170)
		if mixedNote, err = finops.MixedMoneyNote(s.db, "ai", month); err != nil {
			http.Error(w, "store unavailable", http.StatusInternalServerError)
			return
		}
	}

	list, _ := anomaly.List(s.db, anomaly.Filter{Source: "ai"})
	// What this console's OWN agents cost, from the board rather than from the
	// invoices. It is a separate number and it is said to be a separate one:
	// the crew runs on models the estate does not bill for through these
	// meters, so folding it into the desk total would double nothing and
	// explain less. The crew page reports the same figure.
	var crewCost money.Cents
	var crewTasks int
	if scores, err := crew.Scoreboards(s.db); err == nil {
		for _, sc := range scores {
			crewCost += sc.Spent
			crewTasks += sc.Tasks
		}
	}
	sp := readSort(r, "cost", true)
	applySort(rows, sp, map[string]func(x, y world.AIUnit) int{
		"team":      func(x, y world.AIUnit) int { return cmpString(x.Team, y.Team) },
		"model":     func(x, y world.AIUnit) int { return cmpString(x.Model, y.Model) },
		"tokens":    func(x, y world.AIUnit) int { return cmpInt64(x.Tokens, y.Tokens) },
		"cost":      func(x, y world.AIUnit) int { return cmpInt64(int64(x.Cost), int64(y.Cost)) },
		"permil":    func(x, y world.AIUnit) int { return cmpInt64(int64(x.PerMillion()), int64(y.PerMillion())) },
		"actions":   func(x, y world.AIUnit) int { return cmpInt(x.Actions, y.Actions) },
		"deflected": func(x, y world.AIUnit) int { return cmpInt(x.Deflected, y.Deflected) },
	}, "cost")
	s.render(w, tplAI, struct {
		shell
		Rows        []world.AIUnit
		Total       money.Cents
		Tokens      string
		Anomalies   int
		Sort        sortSpec
		CrewCost    money.Cents
		CrewTasks   int
		Month       string
		Real        bool
		HasOutcomes bool
		AgentRows   []finops.AgentAIRow
		MixedNote   string
		ExportNote  string
		BlockedBy   []finops.ReasonCount
		Warn        finops.IdentityWarn
		Basis       finops.PriceBasis
		PII         finops.PIILetThrough

		Outcomes        finops.RunOutcomes
		OutcomesRefused string
		ActionsNote     string
		FromFeed        bool
		BasisRefused    string
		Cache           finops.CacheShare
		CacheRefused    string
		WarnRefused     string
	}{s.shellFor(r, "AI spend", "ai"), rows, total, thousands(tokens), len(list), sp,
		crewCost, crewTasks, month, real, hasOutcomes, agentRows, mixedNote, exportNote, blockedBy, warn, basis, pii,
		outcomes, outcomesRefused, table.ActionsNote(), fromFeed, basisRefused, cache, cacheRefused, warnRefused})
}

// runsShown is how many runs /ai/runs lists, largest spend first; the rest are
// counted, with their spend, in one line.
const runsShown = 200

// aiRuns is the run grain (invariant 101): every run the gateway's rows name,
// with every model it called and each model's share of its spend, and how it
// ended as far as the rows show.
func (s *Server) aiRuns(w http.ResponseWriter, r *http.Request) {
	if s.guard(w, r) == nil {
		return
	}
	month, real, err := finops.LatestRealAIMonth(s.db)
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	var runs []finops.RunRow
	var doors []finops.DoorSpend
	var outcomes finops.RunOutcomes
	var outcomesRefused, runsRefused string
	if real {
		outcomes, err = finops.Outcomes(s.db, month)
		if outcomesRefused = finops.OutcomesRefusal(err); err != nil && outcomesRefused == "" {
			http.Error(w, "store unavailable", http.StatusInternalServerError)
			return
		}
		if runs, err = finops.AIRuns(s.db, month); errors.Is(err, finops.ErrTooLarge) {
			runsRefused = err.Error()
		} else if err != nil {
			http.Error(w, "store unavailable", http.StatusInternalServerError)
			return
		}
		// The doors add up the same calls, so they do not fit either.
		if doors, err = finops.AIDoors(s.db, month); err != nil && runsRefused == "" {
			http.Error(w, "store unavailable", http.StatusInternalServerError)
			return
		}
	}
	var models []finops.ModelOutcomeRow
	modelsMore := 0
	if real && outcomesRefused == "" {
		all, err := finops.OutcomesByModel(s.db, month)
		if outcomesRefused = finops.OutcomesRefusal(err); err != nil && outcomesRefused == "" {
			http.Error(w, "store unavailable", http.StatusInternalServerError)
			return
		}
		models, modelsMore = finops.ModelTable(all)
	}
	sum := finops.SummarizeRuns(runs)
	cloud, err := s.cloudBill()
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	var restCost, restFallback money.Micros
	rest := 0
	if len(runs) > runsShown {
		for _, x := range runs[runsShown:] {
			restCost += x.Cost
			restFallback += x.FallbackCost
		}
		rest = len(runs) - runsShown
		runs = runs[:runsShown]
	}
	s.render(w, tplAIRuns, struct {
		shell
		Month    string
		Real     bool
		Runs     []finops.RunRow
		Sum      finops.RunsSummary
		Rest     int
		RestCost money.Micros
		Doors    []finops.DoorSpend

		RestFallback money.Micros

		Outcomes        finops.RunOutcomes
		OutcomeRows     []finops.OutcomeRow
		OutcomesRefused string
		Models          []finops.ModelOutcomeRow
		ModelsMore      int

		Cloud       cloudBillView
		RunsRefused string
	}{s.shellFor(r, "Runs", "ai"), month, real, runs, sum, rest, restCost, doors, restFallback,
		outcomes, outcomes.Table(), outcomesRefused, models, modelsMore, cloud, runsRefused})
}

// thousands groups a large count so a reader can tell a million from ten.
func thousands(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ' ')
		}
		out = append(out, c)
	}
	return string(out)
}

// resultsExportTemplate is the downloadable report. It is html/template, not a
// string written with fmt.Fprintf, and that is the whole point of this file's
// shape: the anomaly rows carry a service name and an agent id that arrive from
// an imported FOCUS file (connectors/tokenfusefocus.go: ServiceName, x_agent_id),
// the page is saved and opened in a browser with no console around it, and a
// service named <script>... was written into it raw. Here every value is
// escaped by the context it lands in, and TestResultsExportHasNoHandWritten-
// HTMLWriter refuses a Fprintf, a Sprintf or a Write coming back into the
// function that executes it.
//
// Self-contained matters: a report that needs a running server to be read is
// one that cannot be attached to an email, and the person who most needs it is
// the one least likely to have the console open.
var resultsExportTemplate = template.Must(template.New("results-export").Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>CostCrew results, {{.Period}}</title><style>
:root{--ink:#1a2029;--ink2:#4d5762;--ink3:#78828d;--line:#d8dde2;--bg:#fff;--up:#a4472c}
@media(prefers-color-scheme:dark){:root{--ink:#e1e7ed;--ink2:#a6b2be;--ink3:#7b8794;--line:#2c3742;--bg:#11161c;--up:#e08a6b}}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--ink);
font:16px/1.6 system-ui,-apple-system,"Segoe UI",sans-serif;padding:0 20px 60px}
main{max-width:70ch;margin:0 auto}h1{font-size:30px;letter-spacing:-.02em;margin:44px 0 6px}
h2{font-size:19px;margin:34px 0 10px}p{margin:0 0 14px;color:var(--ink2)}
.lede{font-size:18px}table{border-collapse:collapse;width:100%;font-size:14px;margin:0 0 18px}
th{text-align:left;font-size:11px;letter-spacing:.08em;text-transform:uppercase;
color:var(--ink3);padding:8px 10px;border-bottom:1px solid var(--line)}
td{padding:8px 10px;border-bottom:1px solid var(--line);color:var(--ink2)}
td.n{text-align:right;font-variant-numeric:tabular-nums;font-family:ui-monospace,monospace}
strong{color:var(--ink)}footer{margin-top:40px;padding-top:16px;border-top:1px solid var(--line);
color:var(--ink3);font-size:13px}
</style></head><body><main>
<h1>CostCrew results</h1>
<p class="lede">{{.Period}}. Money below is <strong>found</strong>, never saved: nothing is saved until somebody acts on it.</p>
<h2>The headline</h2>
<table><tbody>
<tr><td>Found this period</td><td class="n"><strong>{{.Found}}</strong></td></tr>
<tr><td>What the crew cost to run</td><td class="n">{{.CrewSpend}}</td></tr>
<tr><td>The estate</td><td class="n">{{.Estate}}</td></tr>
<tr><td>Cost with no owner</td><td class="n">{{.Unallocated}}</td></tr>
</tbody></table><h2>Still unexplained</h2>
<p>{{.OpenAnomalies}} anomalies worth {{.OpenMoney}} have not been looked at{{if .OldestOpen}}, the oldest from {{.OldestOpen}}{{end}}. An anomaly nobody has looked at says more about a practice than one that closed.</p>
{{if .Open}}<table><thead><tr><th>Money</th><th>Where</th><th>Day</th><th>Whose spend</th></tr></thead><tbody>
{{range .Open}}<tr><td class="n">{{.Excess}}</td><td>{{.Source}}, {{.Service}}</td><td>{{.Day}}</td><td>{{.CausedBy}} ({{.CausedByKind}})</td></tr>
{{end}}</tbody></table>{{end}}
<h2>By desk</h2><table><thead><tr><th>Desk</th><th>Cost</th></tr></thead><tbody>
{{range .Desks}}<tr><td>{{.Name}}</td><td class="n">{{.Cost}}</td></tr>
{{end}}</tbody></table>
<h2>Decisions needed</h2>
<p><strong>{{.AwaitingDecision}}</strong> anomalies have an answer and need accepting or rejecting.
<strong>{{.AwaitingStamp}}</strong> deliverables are written and awaiting a stamp.</p>
<footer>Generated by CostCrew on {{.Generated}}. No figure here is an estimate: each is a sum
over rows the console holds, and each is reproducible from the exports beside it.</footer>
</main></body></html>`))

type resultsExportDesk struct {
	Name string
	Cost money.Cents
}

type resultsExportPage struct {
	Period                                string
	Found, CrewSpend, Estate, Unallocated money.Cents
	OpenAnomalies                         int
	OpenMoney                             money.Cents
	OldestOpen                            string
	Open                                  []anomaly.Anomaly
	Desks                                 []resultsExportDesk
	AwaitingDecision, AwaitingStamp       int
	Generated                             string
}

func (s *Server) exportResultsHTML(w http.ResponseWriter, r *http.Request) {
	if s.guard(w, r) == nil {
		return
	}
	p, _ := s.period(r)
	res, err := finops.Compute(s.db, p)
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	a, _ := finops.Allocate(s.db, p)
	open, _ := anomaly.List(s.db, anomaly.Filter{State: anomaly.Open})
	totals, _ := estate.Totals(s.db, p)

	var desks []resultsExportDesk
	for _, d := range world.Desks {
		desks = append(desks, resultsExportDesk{d.Name, totals[d.Name]})
	}
	if len(open) > 10 {
		open = open[:10]
	}

	// Built into a buffer first, like every page (render): a template that
	// fails halfway must not leave a download that stops mid-document.
	var buf bytes.Buffer
	if err := resultsExportTemplate.Execute(&buf, resultsExportPage{
		Period: p, Found: res.FoundMonthly, CrewSpend: res.CrewSpend, Estate: res.Estate,
		Unallocated: a.Unallocated, OpenAnomalies: res.OpenAnomalies, OpenMoney: res.OpenMoney,
		OldestOpen: res.OldestOpen, Open: open, Desks: desks,
		AwaitingDecision: res.AwaitingDecision, AwaitingStamp: res.AwaitingStamp,
		Generated: time.Now().UTC().Format("2006-01-02"),
	}); err != nil {
		log.Printf("costcrew: rendering the results export: %v", err)
		http.Error(w, "this report could not be built. The error is in the server log.",
			http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// The period comes from the store, and a store is not a place to trust
	// for header syntax: setDisposition quotes it (download.go, invariant 78).
	setDisposition(w, "attachment", "costcrew-results-"+p+".html")
	_, _ = buf.WriteTo(w)
}

// outsideRunsShown and unrunShown are how many rows of the cloud bill that no
// run holds /ai/runs and a run's page list, newest first.
const (
	outsideRunsShown = 100
	unrunShown       = 20
)

// cloudBillView is where the bill's mapped money went, as /ai/runs prints it.
type cloudBillView struct {
	finops.CloudMoney
	Refused     bool
	Outside     []finops.CloudLine
	OutsideRest int
	LongRows    []finops.LongLine
	LongRest    int
}

// newest is the first n of lines, latest day first, and how many are left out.
func newest(lines []finops.CloudLine, n int) ([]finops.CloudLine, int) {
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].Day > lines[j].Day })
	if len(lines) > n {
		return lines[:n], len(lines) - n
	}
	return lines, 0
}

// cloudBill is the cloud bill beside the runs. Refused is true when it cannot
// be added up (invariant 99), and the page says so.
func (s *Server) cloudBill() (v cloudBillView, err error) {
	split, err := finops.AllocateCloud(s.db)
	if errors.Is(err, finops.ErrTooLarge) {
		return cloudBillView{Refused: true}, nil
	}
	if err != nil {
		return v, err
	}
	v.CloudMoney, v.LongRows = split.Money, split.Long
	v.Outside, v.OutsideRest = newest(split.Unallocated, outsideRunsShown)
	if len(v.LongRows) > outsideRunsShown {
		v.LongRest, v.LongRows = len(v.LongRows)-outsideRunsShown, v.LongRows[:outsideRunsShown]
	}
	return v, nil
}

// componentRow is one model component as the run page prints it.
type componentRow struct {
	Name, Tokens   string
	Cost, Fallback componentCell
}

// componentCell is an amount, and what it covers when that is not everything.
type componentCell struct{ Text, Covers string }

// cellOf is a component's amount in one column. Money that is not known by kind
// of token is said to be not split, never zero, and an amount known for some of
// the tokens says for how many (invariant 123).
func cellOf(cost money.Micros, c finops.Covered) componentCell {
	switch {
	case c.Tokens == 0 && cost == 0:
		return componentCell{}
	case c.Tokens > 0 && c.Known == 0:
		return componentCell{Text: "not split"}
	case c.Known < c.Tokens:
		// The note breaks between its words on a narrow screen, never inside a number.
		whole := func(n int64) string { return strings.ReplaceAll(thousands(n), " ", "\u00a0") }
		return componentCell{cost.Exact(), "covers " + whole(c.Known) + " of " + whole(c.Tokens) + " tokens"}
	}
	return componentCell{Text: cost.Exact()}
}

// aiRun is one run by component (invariant 123).
func (s *Server) aiRun(w http.ResponseWriter, r *http.Request) {
	if s.guard(w, r) == nil {
		return
	}
	id := r.PathValue("run")
	// A run named "." or ".." cannot be asked for in the path (RunRow.Href).
	if q := r.URL.Query().Get("run"); q != "" {
		id = q
	}
	run, found, err := finops.RunBreakdown(s.db, id)
	if errors.Is(err, finops.ErrTooLarge) {
		http.Error(w, "this run's amounts are too large to add up in 64 bits", http.StatusUnprocessableEntity)
		return
	}
	if err != nil {
		http.Error(w, "store unavailable", http.StatusInternalServerError)
		return
	}
	if !found {
		http.NotFound(w, r)
		return
	}
	var rows []componentRow
	for _, c := range run.Components {
		if c.Cost == 0 && c.Fallback == 0 && c.Tokens == 0 {
			continue
		}
		row := componentRow{Name: c.Name, Cost: cellOf(c.Cost, c.Measured), Fallback: cellOf(c.Fallback, c.Estimated)}
		if c.HasTokens() && c.Key != "unsplit" {
			row.Tokens = thousands(c.Tokens)
		}
		rows = append(rows, row)
	}
	count := func(n *int64) string {
		if n == nil {
			return "unknown"
		}
		return thousands(*n)
	}
	tools := struct{ Tokens, New, Resent, Results, Cost string }{
		Tokens: count(run.Tools.Tokens), New: count(run.Tools.New), Resent: count(run.Tools.Resent),
		Results: count(run.Tools.Results),
	}
	if run.Tools.Cost != nil {
		tools.Cost = money.Micros(*run.Tools.Cost).String()
	}
	unsplit := run.Component("unsplit")
	unrun, unrunRest := newest(run.Unrun, unrunShown)
	s.render(w, tplAIRun, struct {
		shell
		Run        finops.RunCost
		Components []componentRow
		Tools      struct{ Tokens, New, Resent, Results, Cost string }
		Unsplit    bool
		Unrun      []finops.CloudLine
		UnrunRest  int
	}{s.shellFor(r, "Run", "ai"), run, rows, tools, unsplit.Cost != 0 || unsplit.Fallback != 0, unrun, unrunRest})
}
