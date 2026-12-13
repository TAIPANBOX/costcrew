package world

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/money"
)

// The meridian estate: a bank's AI agents, on the same scenario two other
// consoles of the stack are filled from.
//
// meridian.json is that scenario, copied in whole rather than re-typed: the
// units, people, business agents, the closed chargeback months and the two
// AI-desk anomalies are the scenario's own figures, and the tests in
// meridian_test.go hold this estate to them (every team's December AI spend
// is the sum of its agents' month-to-date spend, every closed month's unit
// spend is the scenario's, CC-A-1207 is found and attributed to the agent
// that caused it). What the scenario does not say (the cloud desks' service
// mix, the long history before October, the analyst crew) is generated here
// the same deterministic way as the default estate.

//go:embed meridian.json
var meridianJSON []byte

// Unit is a business unit chargeback rolls up to.
type Unit struct {
	ID, Label, CostCentre string
	MonthlyAIBudget       money.Cents
	MTD                   money.Cents
	Teams                 []string
}

// Person is somebody at the organisation who answers for something.
type Person struct{ Handle, Name, Role, Team, Unit string }

// BizAgent is one of the organisation's own business agents: the spend the
// AI desk watches, not an analyst of this console.
type BizAgent struct {
	ID, Team, Unit, Name, Model, Description, Owner, Status string
	MonthlyBudget, MTD                                      money.Cents
	PerRunCap, AvgRunCost, FirstPass, CacheHitRate          float64
	Runs, Calls, OnboardedDaysAgo                           int
	InputTokens, OutputTokens, CacheRead, CacheWrite        int64
	CacheSaved                                              money.Cents
}

// Service is the AI-desk service the agent's calls are billed under, the
// name the gateway's FOCUS reader gives them (provider + " API").
func (a BizAgent) Service() string { return ServiceOfModel(a.Model) }

// Provider is the provider half of Service.
func (a BizAgent) Provider() string { return strings.TrimSuffix(a.Service(), " API") }

// ServiceOfModel maps a model to its provider's API.
func ServiceOfModel(model string) string {
	if strings.HasPrefix(model, "gpt") {
		return "OpenAI API"
	}
	return "Anthropic API"
}

// ChargebackRow is one unit's line of a chargeback or showback month.
type ChargebackRow struct {
	Unit, CostCentre                              string
	AISpend, Budget, Shared, Chargeback, Forecast money.Cents
	ShowbackOnly                                  bool
}

// ChargebackMonth is one month of the organisation's own AI chargeback.
type ChargebackMonth struct {
	Month, Status string
	Rows          []ChargebackRow
}

// UnitEconomics is a unit's cost per business outcome, with and without
// agents.
type UnitEconomics struct {
	Unit, Outcome   string
	OutcomesMTD     int
	AIPer, HumanPer float64
}

// Routine is a FinOps routine an agent runs on a cadence.
type Routine struct {
	Task, Agent, Cadence, LastRun, Findings string
	CostPerRun                              float64
}

// Incident is a behaviour or security incident with an agent in it. This
// console is the money side of the stack: it names what an incident cost
// or saved, never builds a security page of its own.
type Incident struct {
	ID, At, Agent, Kind, What, Response, Outcome, Severity string
}

// Profile is the organisation's records beside the generated ledger.
type Profile struct {
	Org, OrgName, AsOf string
	Units              []Unit
	People             []Person
	Agents             []BizAgent
	Chargeback         []ChargebackMonth
	UnitEconomics      []UnitEconomics
	Routines           []Routine
	Incidents          []Incident
	HeroID             string
	CacheSavedMTD      money.Cents
	// Owners is every account the estate seeds, in a fixed order;
	// DeskOwner is who answers for each desk's analysts; TeamOwner is the
	// head of each team, the person an anomaly on that team goes to.
	Owners    []string
	DeskOwner map[string]string
	TeamOwner map[string]string
}

// UnitOf is the unit a team rolls up to.
func (p *Profile) UnitOf(team string) (Unit, bool) {
	for _, u := range p.Units {
		for _, t := range u.Teams {
			if t == team {
				return u, true
			}
		}
	}
	return Unit{}, false
}

// AIBudget is a team's monthly AI budget: its unit's budget, split between
// the unit's teams by their agents' own budgets. Every unit's teams' shares
// add up to the unit's budget to the cent.
func (p *Profile) AIBudget(team string) (money.Cents, bool) {
	u, ok := p.UnitOf(team)
	if !ok {
		return 0, false
	}
	var unitSum, teamSum money.Cents
	shares := map[string]money.Cents{}
	for _, a := range p.Agents {
		if a.Unit == u.ID {
			unitSum += a.MonthlyBudget
			shares[a.Team] += a.MonthlyBudget
		}
	}
	teamSum = shares[team]
	if unitSum == 0 {
		return 0, false
	}
	// The last team in the unit's own order takes the remainder, so the
	// split never loses or invents a cent.
	var placed money.Cents
	for i, t := range u.Teams {
		part := money.Cents(int64(u.MonthlyAIBudget) * int64(shares[t]) / int64(unitSum))
		if i == len(u.Teams)-1 {
			part = u.MonthlyAIBudget - placed
		}
		if t == team {
			return part, true
		}
		placed += part
	}
	_ = teamSum
	return 0, false
}

// TeamMTD is the sum of a team's agents' month-to-date spend.
func (p *Profile) TeamMTD(team string) money.Cents {
	var t money.Cents
	for _, a := range p.Agents {
		if a.Team == team {
			t += a.MTD
		}
	}
	return t
}

// Agent looks a business agent up by id or by name.
func (p *Profile) Agent(idOrName string) (BizAgent, bool) {
	for _, a := range p.Agents {
		if a.ID == idOrName || a.Name == idOrName {
			return a, true
		}
	}
	return BizAgent{}, false
}

// ClosedMonths is the scenario's closed chargeback months, oldest first.
func (p *Profile) ClosedMonths() []string {
	var out []string
	for _, m := range p.Chargeback {
		if m.Status == "closed" {
			out = append(out, m.Month)
		}
	}
	sort.Strings(out)
	return out
}

func usd(x float64) money.Cents { return money.Cents(math.Round(x * 100)) }

type rawScenario struct {
	Org, OrgName string `json:"-"`
	OrgID        string `json:"org"`
	OrgLabel     string `json:"org_name"`
	AsOf         string `json:"as_of"`
	Units        []struct {
		ID         string   `json:"id"`
		Label      string   `json:"label"`
		CostCentre string   `json:"cost_centre"`
		Budget     float64  `json:"monthly_ai_budget_usd"`
		MTD        float64  `json:"mtd_spend_usd"`
		Teams      []string `json:"teams"`
	} `json:"units"`
	People []struct {
		Handle string `json:"handle"`
		Name   string `json:"name"`
		Role   string `json:"role"`
		Team   string `json:"team"`
		Unit   string `json:"unit"`
	} `json:"people"`
	Agents []struct {
		ID          string  `json:"id"`
		Team        string  `json:"team"`
		Unit        string  `json:"unit"`
		Name        string  `json:"name"`
		Model       string  `json:"model"`
		Description string  `json:"description"`
		Owner       string  `json:"owner"`
		Budget      float64 `json:"monthly_budget_usd"`
		Cap         float64 `json:"per_run_cap_usd"`
		MTD         float64 `json:"mtd_spend_usd"`
		Runs        int     `json:"runs_mtd"`
		Calls       int     `json:"calls_mtd"`
		AvgRun      float64 `json:"avg_run_cost_usd"`
		Onboarded   int     `json:"onboarded_days_ago"`
		Status      string  `json:"status"`
		FirstPass   float64 `json:"first_pass_quality"`
		HitRate     float64 `json:"cache_hit_rate"`
		In          int64   `json:"input_tokens_mtd"`
		Out         int64   `json:"output_tokens_mtd"`
		CacheRead   int64   `json:"cache_read_tokens_mtd"`
		CacheWrite  int64   `json:"cache_write_tokens_mtd"`
		CacheSaved  float64 `json:"cache_saved_usd"`
	} `json:"agents"`
	Hero struct {
		ID string `json:"id"`
	} `json:"hero"`
	Anomaly struct {
		ID          string  `json:"id"`
		Team        string  `json:"team"`
		Service     string  `json:"service"`
		Day         string  `json:"day"`
		Factor      float64 `json:"factor"`
		Excess      float64 `json:"excess_usd_month"`
		CausedBy    string  `json:"caused_by"`
		Explanation string  `json:"explanation"`
	} `json:"anomaly"`
	Cloud   map[string]float64 `json:"cloud_monthly_spend_usd"`
	Caching struct {
		Fleet struct {
			Saved float64 `json:"cache_saved_mtd_usd"`
		} `json:"fleet"`
		Incident struct {
			ID    string  `json:"id"`
			Agent string  `json:"agent"`
			Day   string  `json:"day"`
			What  string  `json:"what"`
			Fix   string  `json:"fix"`
			Cost  float64 `json:"cost_usd"`
		} `json:"cache_incident"`
	} `json:"caching_and_logging"`
	FinOps struct {
		Chargeback []struct {
			Month  string `json:"month"`
			Status string `json:"status"`
			Rows   []struct {
				Unit       string  `json:"unit"`
				CostCentre string  `json:"cost_centre"`
				AISpend    float64 `json:"ai_spend_usd"`
				Budget     float64 `json:"budget_usd"`
				Shared     float64 `json:"shared_platform_allocation_usd"`
				Chargeback float64 `json:"chargeback_usd"`
				Forecast   float64 `json:"forecast_month_end_usd"`
				Showback   bool    `json:"showback_only"`
			} `json:"rows"`
		} `json:"chargeback_showback"`
		UnitEconomics []struct {
			Unit     string  `json:"unit"`
			Outcome  string  `json:"outcome"`
			Outcomes int     `json:"outcomes_mtd"`
			AIPer    float64 `json:"ai_cost_per_outcome_usd"`
			HumanPer float64 `json:"human_cost_per_outcome_usd"`
		} `json:"unit_economics"`
		Routines []struct {
			Task     string  `json:"task"`
			Agent    string  `json:"agent"`
			Cadence  string  `json:"cadence"`
			LastRun  string  `json:"last_run"`
			Cost     float64 `json:"cost_per_run_usd"`
			Findings string  `json:"findings"`
		} `json:"recurring_tasks"`
	} `json:"finops"`
	Incidents []struct {
		ID       string `json:"id"`
		At       string `json:"at"`
		Agent    string `json:"agent"`
		Kind     string `json:"kind"`
		What     string `json:"what"`
		Response string `json:"response"`
		Outcome  string `json:"outcome"`
		Severity string `json:"severity"`
	} `json:"behaviour_incidents"`
}

var meridianRaw rawScenario

// meridianScenario parses the embedded scenario once. A scenario that does
// not parse is a build defect, not a runtime condition, so it panics; the
// tests parse it on every run.
func meridianScenario() *rawScenario {
	if meridianRaw.OrgID == "" {
		if err := json.Unmarshal(meridianJSON, &meridianRaw); err != nil {
			panic(fmt.Sprintf("world: meridian.json does not parse: %v", err))
		}
	}
	return &meridianRaw
}

func meridianProfile() *Profile {
	r := meridianScenario()
	p := &Profile{Org: r.OrgID, OrgName: r.OrgLabel, AsOf: r.AsOf, HeroID: r.Hero.ID,
		CacheSavedMTD: usd(r.Caching.Fleet.Saved)}
	for _, u := range r.Units {
		p.Units = append(p.Units, Unit{ID: u.ID, Label: u.Label, CostCentre: u.CostCentre,
			MonthlyAIBudget: usd(u.Budget), MTD: usd(u.MTD), Teams: append([]string(nil), u.Teams...)})
	}
	sort.Slice(p.Units, func(i, j int) bool { return p.Units[i].ID < p.Units[j].ID })
	for _, x := range r.People {
		p.People = append(p.People, Person{x.Handle, x.Name, x.Role, x.Team, x.Unit})
	}
	for _, a := range r.Agents {
		p.Agents = append(p.Agents, BizAgent{
			ID: a.ID, Team: a.Team, Unit: a.Unit, Name: a.Name, Model: a.Model,
			Description: a.Description, Owner: a.Owner, Status: a.Status,
			MonthlyBudget: usd(a.Budget), MTD: usd(a.MTD), PerRunCap: a.Cap,
			AvgRunCost: a.AvgRun, FirstPass: a.FirstPass, CacheHitRate: a.HitRate,
			Runs: a.Runs, Calls: a.Calls, OnboardedDaysAgo: a.Onboarded,
			InputTokens: a.In, OutputTokens: a.Out, CacheRead: a.CacheRead, CacheWrite: a.CacheWrite,
			CacheSaved: usd(a.CacheSaved),
		})
	}
	sort.Slice(p.Agents, func(i, j int) bool { return p.Agents[i].ID < p.Agents[j].ID })
	for _, m := range r.FinOps.Chargeback {
		cm := ChargebackMonth{Month: m.Month, Status: m.Status}
		for _, x := range m.Rows {
			cm.Rows = append(cm.Rows, ChargebackRow{Unit: x.Unit, CostCentre: x.CostCentre,
				AISpend: usd(x.AISpend), Budget: usd(x.Budget), Shared: usd(x.Shared),
				Chargeback: usd(x.Chargeback), Forecast: usd(x.Forecast), ShowbackOnly: x.Showback})
		}
		p.Chargeback = append(p.Chargeback, cm)
	}
	for _, u := range r.FinOps.UnitEconomics {
		p.UnitEconomics = append(p.UnitEconomics, UnitEconomics{u.Unit, u.Outcome, u.Outcomes, u.AIPer, u.HumanPer})
	}
	for _, t := range r.FinOps.Routines {
		p.Routines = append(p.Routines, Routine{Task: t.Task, Agent: t.Agent, Cadence: t.Cadence,
			LastRun: t.LastRun, Findings: t.Findings, CostPerRun: t.Cost})
	}
	for _, i := range r.Incidents {
		p.Incidents = append(p.Incidents, Incident{i.ID, i.At, i.Agent, i.Kind, i.What, i.Response, i.Outcome, i.Severity})
	}

	// The head of each team answers for its anomalies. "Head of", "Chief"
	// or "Lead" in the role, first such person in the scenario's order; a
	// team with none falls back to its first person, so no team is ever
	// without an owner.
	p.TeamOwner = map[string]string{}
	for _, u := range p.Units {
		for _, t := range u.Teams {
			for _, x := range p.People {
				if x.Team != t {
					continue
				}
				if _, have := p.TeamOwner[t]; !have {
					p.TeamOwner[t] = x.Handle
				}
				if isHead(x.Role) {
					p.TeamOwner[t] = x.Handle
					break
				}
			}
		}
	}
	p.DeskOwner = map[string]string{
		"management": "n.foster", "ai": "n.foster", "aws": p.TeamOwner["platform"],
		"gcp": p.TeamOwner["data"], "azure": p.TeamOwner["security"],
		"onprem": p.TeamOwner["sre"], "saas": "w.zhang",
	}
	seen := map[string]bool{}
	add := func(h string) {
		if h != "" && !seen[h] {
			seen[h] = true
			p.Owners = append(p.Owners, h)
		}
	}
	add("n.foster")
	add("w.zhang")
	teams := make([]string, 0, len(p.TeamOwner))
	for t := range p.TeamOwner {
		teams = append(teams, t)
	}
	sort.Strings(teams)
	for _, t := range teams {
		add(p.TeamOwner[t])
	}
	return p
}

func isHead(role string) bool {
	return strings.HasPrefix(role, "Head of") || strings.Contains(role, "Head of") ||
		strings.HasPrefix(role, "Chief") || strings.HasSuffix(role, " Lead") && !strings.Contains(role, "Team Lead")
}

// meridianFirstDay is about fourteen and a half months before the
// scenario's day, so a year-on-year comparison and a twelve-month
// commitment's expiry both still fall inside the window.
const meridianFirstDay = "2025-10-01"

// sharedAIRate is the scenario's shared AI platform (gateway, observability)
// share, allocated by usage: 6.2% of each unit's AI spend.
const sharedAIRate = 0.062

// SharedAIService is the shared AI platform's line on the AI desk.
const SharedAIService = "Shared AI platform"

func meridianState() *estateState {
	p := meridianProfile()
	r := meridianScenario()
	s := &estateState{
		name: MeridianEstate, desks: append([]Desk(nil), defaultDesks()...),
		firstDay: meridianFirstDay, lastDay: p.AsOf, noiseByModel: true, quietNoise: true, profile: p,
	}
	for _, u := range p.Units {
		for _, t := range u.Teams {
			cad := "weekly"
			if len(u.Teams) > 1 || u.MonthlyAIBudget < usd(70_000) {
				cad = "fortnightly"
			}
			s.teams = append(s.teams, Team{t, u.ID, cad})
		}
	}
	sort.Slice(s.teams, func(i, j int) bool { return s.teams[i].Name < s.teams[j].Name })
	s.crew = meridianCrew()
	s.planted = meridianPlanted(r, p)
	s.catalogue = meridianCatalogue(p)
	s.shared = []Shared{
		{"aws", "Savings Plan", "Purchase", usd(240_000), 1},
		{"aws", "Reserved Instances", "Purchase", usd(110_000), 1},
		{"aws", "Tax", "Tax", usd(74_000), 28},
		{"aws", "Enterprise Discount", "Credit", usd(-96_000), 28},
		{"gcp", "Committed Use Discount", "Purchase", usd(42_000), 1},
		{"gcp", "Tax", "Tax", usd(15_500), 28},
		{"azure", "Reservations", "Purchase", usd(88_000), 1},
		{"azure", "Tax", "Tax", usd(31_000), 28},
		{"onprem", "Depreciation", "Purchase", usd(118_000), 1},
		{"saas", "Annual platform fee", "Purchase", usd(24_000), 15},
	}
	s.seatPrice = map[string]int64{
		"Zendesk": 11_500, "Datadog": 2_300, "GitHub": 2_100,
		"ServiceNow GRC": 15_000, "Bloomberg Terminal": 250_000,
	}
	s.licenceProduct = map[string]string{
		"Zendesk": "Suite Enterprise", "Datadog": "Enterprise", "GitHub": "Enterprise",
		"ServiceNow GRC": "IRM Professional", "Bloomberg Terminal": "Professional",
	}
	s.licenceRenews = map[string]string{
		"Zendesk": "2027-01-31", "Datadog": "2027-04-01", "GitHub": "2027-02-01",
		"ServiceNow GRC": "2027-06-30", "Bloomberg Terminal": "2027-03-31",
	}
	s.commitments = []commitmentRow{
		{"aws", "Compute Savings Plan, 1yr", "savings-plan", "2027-01-31", "1 year",
			"Expires inside 90 days. The commitment analyst's proposal raises coverage from 71% to 78%.", 0.44},
		{"aws", "RDS Reserved, 3yr", "reserved", "2028-03-31", "3 years",
			"Bought for the lending platform's databases. Healthy.", 0.16},
		{"gcp", "Committed Use Discount, 1yr", "cud", "2026-12-28", "1 year",
			"Expires inside 30 days. Renew, resize or let it lapse.", 0.41},
		{"azure", "Reserved VM Instances, 1yr", "reserved", "2027-06-30", "1 year",
			"Just under the line since treasury moved two batch hosts to the mainframe.", 0.37},
	}
	cloud := map[string]money.Cents{}
	for k, v := range r.Cloud {
		cloud[k] = usd(v)
	}
	s.post = func(rows []Row) []Row { return meridianFit(rows, s, p, cloud) }
	return s
}

func defaultDesks() []Desk {
	return []Desk{
		{"aws", "cloud", "USD"}, {"gcp", "cloud", "USD"}, {"azure", "cloud", "USD"},
		{"onprem", "on-premises", "USD"}, {"ai", "ai", "USD"}, {"saas", "saas", "USD"},
	}
}

// meridianCrew is the default analyst crew plus the bank's own FinOps
// routines' analysts and ai-spend-watch, the analyst that explains the AI
// desk's two agent-caused anomalies. FinOps analysts are this console's own
// agents; the routines the scenario names are theirs.
func meridianCrew() []Agent {
	c := append([]Agent(nil), buildCrew()...)
	strong, cheap := "anthropic", "openrouter"
	c = append(c,
		Agent{"ai-spend-watch", "AI spend watch (AI desk)", "ai", Active, "", strong,
			"22.00", "160.00", []string{"ai-spend-analysis", "token-economics"}},
		Agent{"cost-anomaly-detector", "Daily anomaly scan", "management", Active, "", cheap,
			"12.00", "130.00", []string{"anomaly-triage", "driver-classification"}},
		Agent{"chargeback-reporter", "Showback and chargeback journals", "management", Active, "", cheap,
			"16.00", "120.00", []string{"allocation-rules", "period-close", "true-up"}},
		Agent{"tag-compliance-auditor", "Tag compliance audit", "management", Active, "", cheap,
			"12.00", "60.00", []string{"data-quality-checks", "tag-coverage"}},
		Agent{"commitment-planner", "Commitment and savings plan coverage", "management", Active, "", strong,
			"24.00", "110.00", []string{"commitment-modelling", "waterline-tracking"}},
		Agent{"ai-spend-forecaster", "Month-end AI spend forecast per unit", "ai", Active, "", strong,
			"24.00", "130.00", []string{"forecasting-commentary", "forecast-accuracy"}},
		Agent{"invoice-reconciler", "Invoice reconciliation, providers vs gateway", "management", Active, "", cheap,
			"16.00", "90.00", []string{"allocation-rules", "period-close", "true-up"}},
		Agent{"unit-economics-analyst", "Unit economics: AI cost per business outcome", "ai", Active, "", strong,
			"22.00", "120.00", []string{"unit-economics", "cost-per-outcome"}},
	)
	return c
}

func meridianPlanted(r *rawScenario, p *Profile) []Event {
	a := r.Anomaly
	ci := r.Caching.Incident
	return []Event{
		{
			ID: a.ID, AnomalyID: a.ID, Source: "ai", Team: a.Team, Service: a.Service,
			Day: a.Day, Shape: Step, Factor: a.Factor, Excess: usd(a.Excess),
			Detect: true, CausedBy: a.CausedBy, Why: a.Explanation,
		},
		{
			ID: ci.ID, AnomalyID: ci.ID, Source: "ai", Team: "support", Service: "Anthropic API",
			Day: ci.Day, Shape: Spike, Factor: 1.65, Excess: usd(ci.Cost),
			Detect: true, CausedBy: ci.Agent,
			Why: ci.What + " " + ci.Fix + ".",
		},
		{
			ID: "E01", Source: "aws", Team: "fraud", Service: "Amazon EC2",
			Day: "2026-11-27", Shape: Spike, Factor: 4.6, Excess: usd(21_400), Detect: true,
			Why: "A load-test fleet sized for Black Friday card volumes stayed up after the test. Nothing in the registry explains it.",
		},
		{
			ID: "E02", Source: "aws", Team: "platform", Service: "Amazon EKS",
			Day: "2026-10-17", Shape: Spike, Factor: 3.9, Excess: usd(13_800), Detect: true,
			Driver: "Planned disaster-recovery failover test",
			Why:    "Real and large, and the registry explains it. Reported and annotated, never hidden.",
		},
		{
			ID: "E03", Source: "azure", Team: "security", Service: "Microsoft Sentinel",
			Day: "2026-10-26", Shape: Drop, Factor: 0.08, Excess: usd(-3_700), Detect: true,
			Why: "The SIEM log connector stopped delivering. A fall this steep is a data-quality incident, not a saving.",
		},
		{
			ID: "E04", Source: "onprem", Team: "treasury", Service: "Mainframe",
			Day: "2026-09-07", Shape: Drop, Factor: 0.4, Excess: usd(-2_400), Detect: true,
			Driver: "Core banking batch moved to the new partition, tranche 1",
			Why:    "A deliberate switch-off. Reported so somebody confirms the saving was intended and stuck.",
		},
		{
			ID: "E05", Source: "ai", Team: "fraud", Service: "OpenAI API",
			Day: "2026-11-05", Shape: Spike, Factor: 5.2, Excess: usd(4_900), Detect: true,
			CausedBy: "agent://meridian.io/fraud/chargeback-drafter",
			Why:      "A retry loop on card-scheme timeouts. The case for a runtime kill-switch.",
		},
		{
			ID: "E06", Source: "aws", Team: "lending", Service: "Amazon S3",
			Day: "2026-10-12", Shape: Step, Factor: 1.7, Excess: usd(19_500), Detect: true,
			Why: "Lifecycle rules were removed from the loan-document archive, so nothing ages out any more.",
		},
		{
			ID: "E07", Source: "gcp", Team: "data", Service: "BigQuery",
			Day: "2026-11-24", Shape: Spike, Factor: 3.8, Excess: usd(9_200), Detect: true,
			Why: "A regulatory-report query lost its partition filter and scanned the whole transaction history, repeatedly.",
		},
		{
			ID: "E08", Source: "saas", Team: "support", Service: "Zendesk",
			Day: "2026-09-01", Shape: Step, Factor: 1.4, Excess: usd(23_000), Detect: true,
			Why: "Seats bought for a contact-centre hiring wave that slipped. Money in unused licences.",
		},
		{
			ID: "E09", Source: "aws", Team: "kyc-aml", Service: "Amazon EC2",
			Day: "2026-07-14", Shape: Spike, Factor: 2.4, Excess: usd(2_600), Detect: true,
			Why: "A sanctions-list re-screening backfill ran on on-demand instances instead of the reserved fleet.",
		},
		{
			ID: "E10", Source: "azure", Team: "data", Service: "Azure Synapse",
			Day: "2026-04-20", Shape: Step, Factor: 1.35, Excess: usd(23_000), Detect: true,
			Why: "A dedicated SQL pool scaled up for quarter-end reporting was never scaled back down.",
		},
		{
			ID: "E11", Source: "gcp", Team: "fraud", Service: "Compute Engine",
			Day: "2026-12-09", Shape: Spike, Factor: 2.1, Excess: usd(1_900), Detect: true,
			Why: "A fraud-model retraining job failed on its last step and retried for nine hours on GPU nodes.",
		},

		// The five that must NOT be reported.
		{
			ID: "N01", Source: "aws", Team: "platform", Service: "Amazon EC2",
			Day: "2026-11-29", Shape: Natural, Factor: 1, Detect: false,
			Why: "A Sunday, with nothing done to it. A detector without a same-day-type baseline reports the weekend rhythm every week.",
		},
		{
			ID: "N02", Source: "gcp", Team: "support", Service: "Cloud Run",
			Day: "2026-08-03", Shape: Ramp, Factor: 1.8, Detect: false,
			Why: "Eighty percent growth over three months as the app moved to the new chat front end. Worth a forecast, not an incident.",
		},
		{
			ID: "N03", Source: "azure", Team: "finops", Service: "Azure Functions",
			Day: "2026-11-18", Shape: Spike, Factor: 4.2, Excess: usd(3.10), Detect: false,
			Why: "Four times a baseline of eighty cents. Statistically loud, worth three dollars, below the money floor.",
		},
		{
			ID: "N04", Source: "onprem", Team: "sre", Service: "Storage array",
			Day: "2026-10-31", Shape: Natural, Factor: 1, Detect: false,
			Driver: "Month-end batch on the storage array",
			Why:    "The month-end batch runs every month; the registry is what makes a monthly rhythm expected.",
		},
		{
			ID: "N05", Source: "onprem", Team: "data", Service: "GPU inference cluster",
			Day: "2026-11-11", Shape: Spike, Factor: 3.1, Excess: usd(1_900), Detect: false,
			Driver: "Scheduled weekly model-validation window",
			Why:    "Large, and on a published weekly schedule. The registry covers it as recurring.",
		},
	}
}

// meridianCatalogue: cloud desks in bank terms, bases in a typical day's
// cents (the fit below scales each desk onto the scenario's monthly spend),
// and the AI desk as one series per team, provider and model.
func meridianCatalogue(p *Profile) []Series {
	c := func(src, team, svc string, usdDay, wk, growth, noise float64) Series {
		return Series{src, team, svc, usd(usdDay), wk, growth, noise, "", "", ""}
	}
	s := []Series{
		c("aws", "fraud", "Amazon EC2", 4200, 0.92, 0.16, 0.07),
		c("aws", "fraud", "Amazon Kinesis", 1100, 0.90, 0.20, 0.05),
		c("aws", "kyc-aml", "Amazon EC2", 1300, 0.70, 0.12, 0.08),
		c("aws", "kyc-aml", "Amazon S3", 500, 0.97, 0.18, 0.04),
		c("aws", "lending", "Amazon EC2", 2000, 0.66, 0.14, 0.08),
		c("aws", "lending", "Amazon S3", 1200, 0.96, 0.15, 0.04),
		c("aws", "lending", "Amazon RDS", 1100, 0.90, 0.08, 0.05),
		c("aws", "support", "Amazon Connect", 1700, 0.62, 0.10, 0.07),
		c("aws", "support", "Amazon EC2", 800, 0.75, 0.09, 0.08),
		c("aws", "treasury", "Amazon RDS", 1300, 0.85, 0.06, 0.05),
		c("aws", "treasury", "Amazon EC2", 1000, 0.60, 0.07, 0.08),
		c("aws", "compliance", "Amazon S3", 800, 0.98, 0.22, 0.03),
		c("aws", "compliance", "Amazon OpenSearch", 700, 0.92, 0.12, 0.05),
		c("aws", "data", "Amazon EMR", 2600, 0.70, 0.25, 0.10),
		c("aws", "data", "Amazon S3", 1700, 0.97, 0.24, 0.04),
		c("aws", "data", "Amazon Redshift", 2000, 0.82, 0.18, 0.06),
		c("aws", "platform", "Amazon EKS", 3100, 0.80, 0.20, 0.07),
		c("aws", "platform", "Amazon EC2", 2100, 0.64, 0.10, 0.08),
		c("aws", "platform", "Data Transfer", 900, 0.72, 0.12, 0.12),
		c("aws", "sre", "Amazon EC2", 1400, 0.66, 0.06, 0.08),
		c("aws", "sre", "CloudWatch", 1000, 0.88, 0.20, 0.06),
		c("aws", "devops", "AWS CodeBuild", 600, 0.35, 0.18, 0.12),
		c("aws", "devops", "Amazon EC2", 700, 0.55, 0.10, 0.08),
		c("aws", "security", "Amazon GuardDuty", 600, 0.97, 0.08, 0.04),
		c("aws", "security", "AWS Security Hub", 300, 0.98, 0.06, 0.03),
		c("aws", "finops", "Amazon Athena", 150, 0.40, 0.20, 0.15),

		c("gcp", "data", "BigQuery", 2800, 0.60, 0.30, 0.12),
		c("gcp", "data", "Cloud Storage", 800, 0.96, 0.18, 0.04),
		c("gcp", "fraud", "Compute Engine", 1300, 0.85, 0.14, 0.08),
		c("gcp", "support", "Cloud Run", 900, 0.70, 0.30, 0.08),
		c("gcp", "lending", "GKE", 1100, 0.68, 0.18, 0.08),
		c("gcp", "platform", "GKE", 1200, 0.74, 0.20, 0.08),
		c("gcp", "security", "Secret Manager", 0.60, 0.99, 0.03, 0.26),

		c("azure", "security", "Microsoft Sentinel", 3000, 0.95, 0.12, 0.05),
		c("azure", "compliance", "Azure SQL", 1500, 0.86, 0.06, 0.05),
		c("azure", "treasury", "Virtual Machines", 2500, 0.62, 0.04, 0.07),
		c("azure", "treasury", "Azure SQL", 1200, 0.80, 0.05, 0.05),
		c("azure", "support", "Virtual Machines", 1100, 0.72, 0.08, 0.07),
		c("azure", "data", "Azure Synapse", 2200, 0.66, 0.20, 0.10),
		c("azure", "platform", "AKS", 2600, 0.78, 0.16, 0.07),
		c("azure", "devops", "Azure DevOps", 900, 0.50, 0.10, 0.08),
		c("azure", "sre", "Azure Monitor", 800, 0.90, 0.14, 0.06),
		c("azure", "kyc-aml", "Blob Storage", 700, 0.96, 0.18, 0.04),
		c("azure", "finops", "Azure Functions", 0.80, 0.90, 0.10, 0.22),

		c("onprem", "treasury", "Mainframe", 3200, 0.88, 0.02, 0.03),
		c("onprem", "lending", "Batch cluster", 1200, 0.80, 0.03, 0.05),
		c("onprem", "sre", "Storage array", 1500, 0.99, 0.04, 0.03),
		c("onprem", "sre", "Virtualisation", 1600, 0.98, 0.02, 0.03),
		c("onprem", "security", "Network", 900, 0.99, 0.01, 0.02),
		c("onprem", "data", "GPU inference cluster", 900, 0.85, 0.30, 0.10),
		c("onprem", "compliance", "Backup and DR", 400, 0.99, 0.02, 0.03),

		c("saas", "support", "Zendesk", 1900, 1.0, 0.05, 0.01),
		c("saas", "sre", "Datadog", 1200, 1.0, 0.15, 0.02),
		c("saas", "platform", "GitHub", 700, 1.0, 0.06, 0.01),
		c("saas", "compliance", "ServiceNow GRC", 600, 1.0, 0.04, 0.01),
		c("saas", "treasury", "Bloomberg Terminal", 900, 1.0, 0.03, 0.01),
	}
	// The AI desk: one series per team, provider and model the team's
	// agents use. The base is a placeholder; the fit sets every month the
	// scenario names.
	type tm struct{ team, model string }
	seen := map[tm]bool{}
	for _, a := range p.Agents {
		k := tm{a.Team, a.Model}
		if seen[k] {
			continue
		}
		seen[k] = true
		wk := 0.58
		switch a.Team {
		case "fraud", "support", "sre", "security":
			wk = 0.86 // round the clock
		}
		s = append(s, Series{"ai", a.Team, ServiceOfModel(a.Model), usd(1000), wk, 1.1, 0.12,
			"output-tokens", "tokens", a.Model})
	}
	sort.SliceStable(s, func(i, j int) bool {
		if s[i].Source != s[j].Source {
			return s[i].Source < s[j].Source
		}
		if s[i].Team != s[j].Team {
			return s[i].Team < s[j].Team
		}
		if s[i].Service != s[j].Service {
			return s[i].Service < s[j].Service
		}
		return s[i].Model < s[j].Model
	})
	return s
}

// ---------------------------------------------------------------- the fit

type seriesID struct{ Source, Team, Service, Model string }

func sidOf(r Row) seriesID { return seriesID{r.Source, r.Team, r.Service, r.Model} }

// meridianFit scales the raw generation onto the scenario.
//
//   - Each cloud desk's usage is multiplied by one factor so its last full
//     month (November), shared costs included, is the scenario's monthly
//     spend for the desk. One factor per desk: every planted shape survives.
//   - Each AI series is fitted to three anchors: the October and November
//     unit spend of the closed chargeback months and the December
//     month-to-date spend of the team's agents with that model. The factor
//     is interpolated between the anchors' mid-points, so a series bends
//     smoothly and never steps where the scenario did not put a step.
//   - The shared AI platform line is added, every day, at 6.2% of that
//     day's AI usage, so any period's allocation by usage gives each unit
//     6.2% of its own spend, as the closed months do.
func meridianFit(rows []Row, s *estateState, p *Profile, cloud map[string]money.Cents) []Row {
	const nov = "2026-11"
	// --- cloud desks
	usage := map[string]money.Cents{}
	shared := map[string]money.Cents{}
	for _, r := range rows {
		if r.Source == "ai" || len(r.Day) < 7 || r.Day[:7] != nov {
			continue
		}
		if r.Team == "" {
			shared[r.Source] += r.Billed
		} else if !tinySeries(s, r) {
			usage[r.Source] += r.Billed
		}
	}
	for i := range rows {
		r := &rows[i]
		if r.Source == "ai" || r.Team == "" || tinySeries(s, *r) {
			continue
		}
		t, ok := cloud[r.Source]
		if !ok || usage[r.Source] == 0 {
			continue
		}
		f := float64(t-shared[r.Source]) / float64(usage[r.Source])
		r.Billed = money.Cents(math.Round(float64(r.Billed) * f))
	}

	// --- AI desk
	idx := map[seriesID][]int{}
	var order []seriesID
	for i, r := range rows {
		if r.Source != "ai" || r.Team == "" {
			continue
		}
		k := sidOf(r)
		if _, ok := idx[k]; !ok {
			order = append(order, k)
		}
		idx[k] = append(idx[k], i)
	}
	targets := meridianAITargets(rows, idx, order, p, s.planted)
	for _, k := range order {
		fitSeries(rows, idx[k], targets[k], s.lastDay)
	}

	// --- the shared AI platform, daily
	byDay := map[string]money.Cents{}
	var days []string
	for _, k := range order {
		for _, i := range idx[k] {
			if _, ok := byDay[rows[i].Day]; !ok {
				days = append(days, rows[i].Day)
			}
			byDay[rows[i].Day] += rows[i].Billed
		}
	}
	sort.Strings(days)
	for _, d := range days {
		rows = append(rows, Row{Source: "ai", Day: d, Service: SharedAIService, Category: "Purchase",
			Billed: money.Cents(math.Round(float64(byDay[d]) * sharedAIRate))})
	}
	return rows
}

// tinySeries is the long tail the fit leaves alone: a series worth cents a
// day stays worth cents a day, which is what keeps the money-floor control
// (N03) below the floor in this estate too.
func tinySeries(s *estateState, r Row) bool {
	for _, c := range s.catalogue {
		if c.Source == r.Source && c.Team == r.Team && c.Service == r.Service && c.Model == r.Model {
			return c.Base < money.Cents(500)
		}
	}
	return false
}

type anchors map[string]money.Cents // month -> target (December: month to date)

// meridianAITargets sets every AI series' three anchors.
//
// December is exact per series: the sum of the month-to-date spend of the
// team's agents on that model. October and November are exact per UNIT
// (the closed chargeback months name units, not models); inside a unit each
// series first takes the share its own generated shape gives it, and the
// series carrying a planted step keep that share, so the step is a step
// against the month before it and not one the fit flattened. The remaining
// series share what is left of the unit's month by their December weight.
func meridianAITargets(rows []Row, idx map[seriesID][]int, order []seriesID, p *Profile, planted []Event) map[seriesID]anchors {
	dec := p.AsOf[:7]
	out := map[seriesID]anchors{}
	decT := map[seriesID]money.Cents{}
	for _, a := range p.Agents {
		decT[seriesID{"ai", a.Team, a.Service(), a.Model}] += a.MTD
	}
	stepped := map[string]bool{}
	for _, e := range planted {
		if e.Source == "ai" && e.Shape == Step {
			stepped[e.Team+"|"+e.Service] = true
		}
	}
	raw := func(k seriesID, month string) float64 {
		var t float64
		for _, i := range idx[k] {
			if rows[i].Day[:7] == month && rows[i].Day <= p.AsOf {
				t += float64(rows[i].Billed)
			}
		}
		return t
	}
	unitOf := map[string]string{}
	for _, u := range p.Units {
		for _, t := range u.Teams {
			unitOf[t] = u.ID
		}
	}
	for _, k := range order {
		out[k] = anchors{dec: decT[k]}
	}
	for _, cm := range p.Chargeback {
		if cm.Month == dec {
			continue
		}
		for _, row := range cm.Rows {
			var members []seriesID
			for _, k := range order {
				if unitOf[k.Team] == row.Unit {
					members = append(members, k)
				}
			}
			// Every series of the unit takes its share of the unit's month
			// by its December rate seen through its own raw shape: a series
			// on a stepped line has a December inflated by the step, and
			// raw(month)/raw(December) takes the step back out, so its
			// October and November sit at its level before the step. Each
			// series then follows its unit's month-to-month path, smoothly;
			// giving the stepped line its raw share first and the rest of
			// the unit the remainder made the other series swing 50% in a
			// month and the detector report the seams.
			left := row.AISpend
			var sumW float64
			ws := make([]float64, len(members))
			for j, k := range members {
				ws[j] = float64(decT[k]) * raw(k, cm.Month) / math.Max(raw(k, dec), 1)
				sumW += ws[j]
			}
			var placed money.Cents
			for j, k := range members {
				t := money.Cents(math.Round(float64(left) * ws[j] / math.Max(sumW, 1)))
				if j == len(members)-1 {
					t = left - placed
				}
				out[k][cm.Month] = t
				placed += t
			}
		}
	}
	return out
}

// fitSeries multiplies one series by a factor interpolated between anchor
// mid-points, refined until every anchored month sums to its target, then
// puts the last few cents of rounding on each anchored month's last day.
func fitSeries(rows []Row, ix []int, a anchors, lastDay string) {
	if len(ix) == 0 || len(a) == 0 {
		return
	}
	months := make([]string, 0, len(a))
	for m := range a {
		months = append(months, m)
	}
	sort.Strings(months)
	day := func(s string) time.Time { t, _ := time.Parse("2006-01-02", s); return t }
	last := day(lastDay)
	centre := make([]float64, len(months))
	for j, m := range months {
		first := day(m + "-01")
		end := first.AddDate(0, 1, -1)
		if end.After(last) {
			end = last
		}
		centre[j] = float64(first.Unix()+end.Unix()) / 2
	}
	k := make([]float64, len(months))
	for j := range k {
		k[j] = 1
	}
	base := make([]float64, len(ix))
	for n, i := range ix {
		base[n] = float64(rows[i].Billed)
	}
	// The factor is a polynomial in time with one coefficient per anchored
	// month, solved so each month's sum is its anchor: smooth through the
	// fitted months, with no seam at a month's edge for the detector to
	// read as a change of trend. Before the first fitted month it carries
	// on from that month's start with the same value and slope, the slope
	// fading over a month, so the history joins it without a kink.
	// (Joining month centres by straight lines, or by smoothstep, put a
	// corner or a hump at every centre; with a bank's flat day-to-day
	// variation each one was a finding.)
	t0 := float64(day(months[0] + "-01").Unix())
	const monthSecs = 30 * 86400.0
	const fade = 1.0 // months
	basis := func(q int, t float64) float64 {
		u := (t - t0) / monthSecs
		if u >= 0 {
			return math.Pow(u, float64(q))
		}
		switch q {
		case 0:
			return 1
		case 1:
			return fade * (math.Exp(u/fade) - 1)
		}
		return 0
	}
	factor := func(t float64) float64 {
		var f float64
		for q := range k {
			f += k[q] * basis(q, t)
		}
		return f
	}
	ts := make([]float64, len(ix))
	for n, i := range ix {
		ts[n] = float64(day(rows[i].Day).Unix()) + 43200
	}
	// The month sums are linear in the anchor factors, so they are solved
	// for exactly rather than refined: sum_j = sum_m w[j][m] * k[m].
	nm := len(months)
	w := make([][]float64, nm)
	for j := range w {
		w[j] = make([]float64, nm+1)
	}
	for n, i := range ix {
		m := rows[i].Day[:7]
		j := -1
		for jj := range months {
			if months[jj] == m {
				j = jj
			}
		}
		if j < 0 {
			continue
		}
		for q := range months {
			saved := k[q]
			for qq := range k {
				k[qq] = 0
			}
			k[q] = 1
			w[j][q] += base[n] * factor(ts[n])
			for qq := range k {
				k[qq] = 1
			}
			_ = saved
		}
	}
	for j := range months {
		w[j][nm] = float64(a[months[j]])
	}
	if sol, ok := solve(w); ok {
		copy(k, sol)
	}
	got := map[string]money.Cents{}
	lastIx := map[string]int{}
	for n, i := range ix {
		rows[i].Billed = money.Cents(math.Round(base[n] * factor(ts[n])))
		if rows[i].Unit != "" {
			rows[i].Quantity = math.Round(float64(rows[i].Billed) * unitRate(rows[i].Unit, rows[i].Model))
		}
		m := rows[i].Day[:7]
		got[m] += rows[i].Billed
		lastIx[m] = i
	}
	for m, t := range a {
		if i, ok := lastIx[m]; ok {
			rows[i].Billed += t - got[m]
			if rows[i].Unit != "" {
				rows[i].Quantity = math.Round(float64(rows[i].Billed) * unitRate(rows[i].Unit, rows[i].Model))
			}
		}
	}
}

// solve is Gaussian elimination with partial pivoting on an augmented
// matrix; false when the system is singular.
func solve(a [][]float64) ([]float64, bool) {
	n := len(a)
	for c := 0; c < n; c++ {
		p := c
		for r := c + 1; r < n; r++ {
			if math.Abs(a[r][c]) > math.Abs(a[p][c]) {
				p = r
			}
		}
		if math.Abs(a[p][c]) < 1e-12 {
			return nil, false
		}
		a[c], a[p] = a[p], a[c]
		for r := 0; r < n; r++ {
			if r == c {
				continue
			}
			f := a[r][c] / a[c][c]
			for q := c; q <= n; q++ {
				a[r][q] -= f * a[c][q]
			}
		}
	}
	out := make([]float64, n)
	for i := range out {
		out[i] = a[i][n] / a[i][i]
	}
	return out, true
}
