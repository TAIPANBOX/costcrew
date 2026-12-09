package web

// The reconciliation page and its CSV: the provider's own cost per model per
// day beside the sum of the gateway's rows for the same model and day, the
// gap as its own column, and a status. Read-only: it has no form, and it
// reads the store without creating a table, so a GET changes nothing.

import (
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
)

var tplReconciliation = page("reconciliation.html")

// reconView is one row as the page prints it: every amount with all six
// decimals, because a reconciliation rounded to cents hides the drift it
// exists to show.
type reconView struct {
	Day, Model, Provider, Gateway, Gap, Status, Chip string
	ProviderIn, GatewayIn, ProviderOut, GatewayOut   string
	// Fallback is the part of Gateway priced at the gateway's fallback rate,
	// "" when none was (invariant 103).
	Fallback string
}

func statusChip(s string) string {
	switch s {
	case connectors.StatusMatched:
		return "explained"
	case connectors.StatusProviderMissing:
		return "triaged"
	}
	return "open"
}

func (s *Server) reconcileFor(w http.ResponseWriter, r *http.Request) (connectors.Reconciliation, connectors.Connector, bool) {
	id := r.URL.Query().Get("connector")
	if id == "" {
		id = "anthropic-usage"
	}
	var c connectors.Connector
	found := false
	for _, rc := range connectors.ReconcileConnectors() {
		if rc.ID == id {
			c, found = rc, true
		}
	}
	if !found {
		http.Error(w, "no reconciliation for that connector", http.StatusNotFound)
		return connectors.Reconciliation{}, c, false
	}
	rec, err := connectors.Reconcile(s.db, id, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		http.Error(w, "cannot reconcile: "+err.Error(), http.StatusBadRequest)
		return rec, c, false
	}
	return rec, c, true
}

func tokens(n int64, covered bool) string {
	if !covered && n == 0 {
		return ""
	}
	return strconv.FormatInt(n, 10)
}

// fallbackPart is the fallback-priced part of a gateway sum, or "" for none.
func fallbackPart(micros int64) string {
	if micros == 0 {
		return ""
	}
	return connectors.MicrosExact(micros)
}

func (s *Server) reconciliation(w http.ResponseWriter, r *http.Request) {
	if s.guard(w, r) == nil {
		return
	}
	rec, c, ok := s.reconcileFor(w, r)
	if !ok {
		return
	}
	rows := make([]reconView, 0, len(rec.Rows))
	for _, x := range rec.Rows {
		rows = append(rows, reconView{
			Day: x.Day, Model: modelLabel(x.Model),
			Provider: connectors.MicrosExact(x.ProviderMicros), Gateway: connectors.MicrosExact(x.GatewayMicros),
			Gap: connectors.MicrosExact(x.GapMicros), Status: x.Status, Chip: statusChip(x.Status),
			ProviderIn: tokens(x.ProviderIn, x.UsageCovered), GatewayIn: strconv.FormatInt(x.GatewayIn, 10),
			ProviderOut: tokens(x.ProviderOut, x.UsageCovered), GatewayOut: strconv.FormatInt(x.GatewayOut, 10),
			Fallback: fallbackPart(x.GatewayFallbackMicros),
		})
	}
	s.render(w, tplReconciliation, struct {
		shell
		C                             connectors.Connector
		All                           []connectors.Connector
		Rec                           connectors.Reconciliation
		Rows                          []reconView
		Provider, Gateway, Gap        string
		Matched, Under, Over, Missing int
		CSV                           string
	}{s.shellFor(r, "Reconciliation", "ai"), c, connectors.ReconcileConnectors(), rec, rows,
		connectors.MicrosExact(rec.ProviderMicros), connectors.MicrosExact(rec.GatewayMicros),
		connectors.MicrosExact(rec.GapMicros),
		rec.Counts[connectors.StatusMatched], rec.Counts[connectors.StatusGatewayUnder],
		rec.Counts[connectors.StatusGatewayOver], rec.Counts[connectors.StatusProviderMissing],
		"/export/reconciliation.csv?connector=" + c.ID + "&from=" + rec.From + "&to=" + rec.To})
}

func modelLabel(m string) string {
	if m == "" {
		return "(no model: not a token cost, or not grouped by model)"
	}
	return m
}

func (s *Server) exportReconciliation(w http.ResponseWriter, r *http.Request) {
	if s.guard(w, r) == nil {
		return
	}
	rec, c, ok := s.reconcileFor(w, r)
	if !ok {
		return
	}
	out := make([][]string, 0, len(rec.Rows)+1)
	for _, x := range rec.Rows {
		// The model comes from a provider's JSON, which this console does not
		// control; writeCSV keeps it from becoming a formula (invariant 78).
		out = append(out, []string{x.Day, x.Model,
			connectors.MicrosExact(x.ProviderMicros), connectors.MicrosExact(x.GatewayMicros),
			connectors.MicrosExact(x.GapMicros), x.Status,
			tokens(x.ProviderIn, x.UsageCovered), strconv.FormatInt(x.GatewayIn, 10),
			tokens(x.ProviderOut, x.UsageCovered), strconv.FormatInt(x.GatewayOut, 10)})
	}
	// The gap over the whole window is a ROW, not a footnote: a file whose
	// lines do not add up to the provider's bill is one somebody reconciles
	// by hand, and the difference has to be there to be found.
	out = append(out, []string{"total", rec.From + " to " + rec.To,
		connectors.MicrosExact(rec.ProviderMicros), connectors.MicrosExact(rec.GatewayMicros),
		connectors.MicrosExact(rec.GapMicros), "", "", "", "", ""})
	writeCSV(w, "reconciliation-"+c.ID+"-"+rec.From+"-"+rec.To+".csv", []csvCol{
		textCol("day"), textCol("model"),
		numberCol("provider_usd"), numberCol("gateway_usd"), numberCol("gap_usd"), textCol("status"),
		numberCol("provider_tokens_in"), numberCol("gateway_tokens_in"),
		numberCol("provider_tokens_out"), numberCol("gateway_tokens_out")}, out)
}

// ------------------------------------------------- the journal against AWS

var tplAWSReconciliation = page("aws_reconciliation.html")

// awsReconView is one agent, model and region as the page prints it.
type awsReconView struct {
	Agent, Basis, Doors, Model, Region    string
	Gateway, Bill, Gap, Status, Chip, Lag string
	GatewayLast, BillLast, Fallback       string
	NotYet                                string
}

func awsStatusChip(s string) string {
	switch s {
	case connectors.StatusMatched:
		return "explained"
	case connectors.StatusNotBilledYet:
		return "triaged"
	}
	return "open"
}

func agentLabel(a string) string {
	if a == "" {
		return "(no agent in the bill)"
	}
	return a
}

func (s *Server) awsRecon(w http.ResponseWriter, r *http.Request) (connectors.AWSReconciliation, bool) {
	rec, err := connectors.ReconcileAWS(s.db, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		http.Error(w, "cannot reconcile: "+err.Error(), http.StatusBadRequest)
		return rec, false
	}
	return rec, true
}

func (s *Server) awsReconciliation(w http.ResponseWriter, r *http.Request) {
	if s.guard(w, r) == nil {
		return
	}
	rec, ok := s.awsRecon(w, r)
	if !ok {
		return
	}
	rows := make([]awsReconView, 0, len(rec.Rows))
	for _, x := range rec.Rows {
		rows = append(rows, awsReconView{
			Agent: agentLabel(x.Agent), Basis: x.AgentBasis, Doors: strings.Join(x.Doors, ", "),
			Model: modelLabel(x.Model), Region: x.Region,
			Gateway: connectors.MicrosExact(x.GatewayMicros), Bill: connectors.MicrosExact(x.BillMicros),
			Gap: connectors.MicrosExact(x.GapMicros), Status: x.Status, Chip: awsStatusChip(x.Status),
			Lag: strconv.FormatInt(x.LagHours, 10), GatewayLast: x.GatewayLast, BillLast: x.BillLast,
			Fallback: fallbackPart(x.GatewayFallbackMicros), NotYet: fallbackPart(x.NotYetBilledMicros),
		})
	}
	var doors []string
	for _, d := range rec.Doors {
		if reg := rec.DoorRegions[d]; reg != "" {
			doors = append(doors, d+" ("+reg+")")
		} else {
			doors = append(doors, d+" (no region stated)")
		}
	}
	var other []string
	for t, m := range rec.OtherLineTypes {
		other = append(other, t+" "+connectors.MicrosExact(m))
	}
	sort.Strings(other)
	s.render(w, tplAWSReconciliation, struct {
		shell
		Rec                  connectors.AWSReconciliation
		Rows                 []awsReconView
		Gateway, Bill, Gap   string
		NotYetBilled         string
		Doors, Other         string
		Lag                  string
		Matched, Under, Over int
		NotYet               int
		CSV                  string
	}{s.shellFor(r, "AWS reconciliation", "ai"), rec, rows,
		connectors.MicrosExact(rec.GatewayMicros), connectors.MicrosExact(rec.BillMicros),
		connectors.MicrosExact(rec.GapMicros), connectors.MicrosExact(rec.NotYetBilledMicros), strings.Join(doors, ", "), strings.Join(other, ", "),
		strconv.FormatInt(rec.LagHours, 10),
		rec.Counts[connectors.StatusMatched], rec.Counts[connectors.StatusGatewayUnder],
		rec.Counts[connectors.StatusGatewayOver], rec.Counts[connectors.StatusNotBilledYet],
		"/export/reconciliation-aws.csv?from=" + rec.From + "&to=" + rec.To})
}

func (s *Server) exportAWSReconciliation(w http.ResponseWriter, r *http.Request) {
	if s.guard(w, r) == nil {
		return
	}
	rec, ok := s.awsRecon(w, r)
	if !ok {
		return
	}
	out := make([][]string, 0, len(rec.Rows)+1)
	for _, x := range rec.Rows {
		// The agent, the model and the region come from a bill and a gateway
		// export this console does not control; writeCSV keeps each a text cell
		// that cannot become a formula (invariant 78).
		out = append(out, []string{x.Agent, x.AgentBasis, strings.Join(x.Doors, " "), x.Model, x.Region,
			connectors.MicrosExact(x.GatewayMicros), connectors.MicrosExact(x.NotYetBilledMicros),
			connectors.MicrosExact(x.BillMicros), connectors.MicrosExact(x.GapMicros), x.Status,
			x.GatewayLast, x.BillLast, strconv.FormatInt(x.LagHours, 10),
			connectors.MicrosExact(x.GatewayFallbackMicros)})
	}
	out = append(out, []string{"total", "", "", rec.From + " to " + rec.To, "",
		connectors.MicrosExact(rec.GatewayMicros), connectors.MicrosExact(rec.NotYetBilledMicros),
		connectors.MicrosExact(rec.BillMicros), connectors.MicrosExact(rec.GapMicros), "",
		rec.GatewayLatest, rec.BillCoveredThrough, strconv.FormatInt(rec.LagHours, 10), ""})
	writeCSV(w, "reconciliation-aws-"+rec.From+"-"+rec.To+".csv", []csvCol{
		textCol("agent"), textCol("agent_basis"), textCol("doors"), textCol("model"), textCol("region"),
		numberCol("gateway_usd"), numberCol("not_yet_billed_usd"), numberCol("bill_usd"), numberCol("gap_usd"),
		textCol("status"), textCol("gateway_last"), textCol("bill_last"), numberCol("lag_hours"),
		numberCol("gateway_fallback_usd")}, out)
}
