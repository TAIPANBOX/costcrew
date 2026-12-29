package web_test

import (
	"strings"
	"testing"
)

// Invariant 119 on the page: the charge is in the month and in the agent's
// cost, the calls are the calls, and the panel says what the charge is.
func TestTheAIPageShowsAChargeWithNoCallAsSpendAndNotAsACall(t *testing.T) {
	h := start(t)
	h.signUp(t, "boss", "boss-password-2026")
	admin := h.as(t, "boss", "boss-password-2026")
	importExportsWeb(t, admin, nil, "tokenfuse-focus-step-2026-12-29.csv")

	_, body, _ := admin.get(t, "/ai")
	if row := agentRow(t, body, "agent://home.example/lab/caseworker"); !strings.Contains(row, `<td class="num">4</td>`) || !strings.Contains(row, "0.03") {
		t.Errorf("the agent's row does not read 4 calls at 0.03:\n%s", row)
	}
	panel := section(t, body, "price-basis")
	for _, want := range []string{"Priced from the book: 3 calls, 0.02.",
		"Charges with no call of their own: 1, 0.01. A guardrail's charge is one: it is counted as spend and not as a call."} {
		if !strings.Contains(panel, want) {
			t.Errorf("the price basis panel does not contain %q:\n%s", want, panel)
		}
	}
	if strings.Contains(panel, "no basis on the row") {
		t.Errorf("the panel reads the charge as a call with no price basis:\n%s", panel)
	}

	// An export that names no such charge says nothing of one.
	h = start(t)
	h.signUp(t, "boss", "boss-password-2026")
	admin = h.as(t, "boss", "boss-password-2026")
	importExportsWeb(t, admin, nil, "tokenfuse-focus-before-step-2026-12-29.csv")
	if _, body, _ = admin.get(t, "/ai"); strings.Contains(body, "Charges with no call of their own") {
		t.Error("an older export's page speaks of charges with no call")
	}
}
