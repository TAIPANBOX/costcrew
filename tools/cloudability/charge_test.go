package main

// Invariant 119 in the drop: a charge with no call of its own is in the month's
// money and in no count of calls, and a group that holds nothing else still has
// its row, because a drop that leaves out money reads as the whole month.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAChargeWithNoCallIsInTheDropsMoneyAndNotInItsCalls(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "internal", "connectors", "testdata", "tokenfuse-focus-step-2026-12-29.csv"))
	if err != nil {
		t.Fatal(err)
	}
	const agent, model, alone = "agent://home.example/lab/caseworker", "amazon.nova-2-lite-v1:0", "agent://home.example/lab/charged-only"
	when := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	drop := func(body string) (result, dropFiles) {
		in, out := t.TempDir(), t.TempDir()
		writeRaw(t, in, "focus.csv", body)
		r := dropAt(t, in, out, when, "-month", "2026-12")
		return r, readDropAt(t, out, "", "TokenFuse", "20261201-20270101", "costcrew", when)
	}
	check := func(what string, row map[string]string, want map[string]string) {
		t.Helper()
		for k, v := range want {
			if row[k] != v {
				t.Errorf("%s: %s = %q, want %q", what, k, row[k], v)
			}
		}
	}

	r, d := drop(string(data))
	check("the charge beside its calls", rowFor(t, d, "2026-12-29", agent, model), map[string]string{
		"BilledCost": "0.028000", "ConsumedQuantity": "3", "ConsumedUnit": "Requests", "x_Calls": "3",
		"x_BlockedCalls": "1", "x_EstimatedCalls": "0", "PricingQuantity": "2210"})
	if !strings.Contains(r.stdout, "3 calls, 0.028000 USD.") {
		t.Errorf("the tool counts the charge as a call, or leaves out its money:\n%s", r.stdout)
	}

	// The charge filed under an agent with no call that day: its reservation,
	// reported as an estimate, is no estimated call either.
	var lines []string
	for _, l := range strings.Split(string(data), "\n") {
		if strings.Contains(l, "Amazon Bedrock Guardrails") {
			l = strings.ReplaceAll(strings.Replace(l, ",settled,", ",estimated,", 1), agent, alone)
		}
		lines = append(lines, l)
	}
	r, d = drop(strings.Join(lines, "\n"))
	check("a charge alone in its group", rowFor(t, d, "2026-12-29", alone, model), map[string]string{
		"BilledCost": "0.010000", "ConsumedQuantity": "1", "ConsumedUnit": "Charges", "x_Calls": "0",
		"x_EstimatedCalls": "0", "PricingQuantity": "0"})
	if !strings.Contains(r.stdout, "3 calls, 0.028000 USD.") {
		t.Errorf("the month's money is not whole:\n%s", r.stdout)
	}
}
