package finops_test

// Invariant 116: the triage of an AI-desk anomaly carries the gateway's own
// signals, so a runaway agent, a change of price, a misconfiguration and a key
// used from a new source can be told apart. Every name here is synthetic.

import (
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/anomaly"
	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/finops"
)

const (
	sigDay   = "2026-12-10"
	sigAgent = "agent://lab.example/costcrew/runner-a"
	sigNova  = "amazon.nova-2-lite-v1:0"
)

var sigAnomaly = anomaly.Anomaly{ID: "A-sig", Source: "ai", Team: "lab", Service: "AWS API", Day: sigDay}

type sigCall struct {
	day, agent, model, key, door, team, identity string
	in, out, micros                              int64
	blocked                                      bool
	fallback                                     bool // priced at the gateway's fallback rate
	noKeyColumn                                  bool // from an export written before x_key_id
}

// signalsDB is 28 ordinary days: runner-a, ten calls a day on nova through the
// Bedrock door with its own key, 1000 tokens in and 200 out at 500 micros,
// then the day given.
func signalsDB(t *testing.T, day []sigCall) *sql.DB {
	t.Helper()
	db := bareDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	d0, _ := time.Parse("2006-01-02", sigDay)
	var calls []sigCall
	for i := 28; i >= 1; i-- {
		d := d0.AddDate(0, 0, -i).Format("2006-01-02")
		for n := 0; n < 10; n++ {
			c := ordinary()
			c.day = d
			calls = append(calls, c)
		}
	}
	calls = append(calls, day...)
	for i, c := range calls {
		blocked := 0
		if c.blocked {
			blocked = 1
		}
		basis := "known"
		if c.fallback {
			basis = "fallback"
		}
		var key any = c.key
		if c.noKeyColumn {
			key = nil
		}
		if _, err := db.Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,team,agent,run_id,provider,model,
			tokens_in,tokens_out,billed_microusd,blocked,basis,key_id,door,identity_reason,price_basis)
			VALUES('s',?,?,?,?,?,'r','AWS',?,?,?,?,?,'settled',?,?,?,?)`,
			i+1, c.day+"T10:00:00Z", c.day, c.team, c.agent, c.model, c.in, c.out, c.micros, blocked,
			key, c.door, c.identity, basis); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func times(n int, c sigCall) []sigCall {
	out := make([]sigCall, n)
	for i := range out {
		out[i] = c
	}
	return out
}

func ordinary() sigCall {
	return sigCall{day: sigDay, agent: sigAgent, model: sigNova, key: "key-a", door: "bedrock", team: "lab",
		in: 1000, out: 200, micros: 500}
}

func signals(t *testing.T, db *sql.DB) finops.SpendSignals {
	t.Helper()
	s, ok, err := finops.SignalsFor(db, sigAnomaly)
	if err != nil || !ok {
		t.Fatalf("SignalsFor: ok %v, err %v", ok, err)
	}
	return s
}

func TestARunawayAgentIsAboveItsOwnBaselineAtTheSamePrice(t *testing.T) {
	s := signals(t, signalsDB(t, times(200, ordinary())))
	if s.Calls != 200 || s.BaselineCalls != 280 || s.BaselineDays != 28 {
		t.Errorf("calls %d against %d over %d days; want 200 against 280 over 28", s.Calls, s.BaselineCalls, s.BaselineDays)
	}
	if len(s.AgentsAboveBaseline) != 1 || s.AgentsAboveBaseline[0].Agent != sigAgent ||
		s.AgentsAboveBaseline[0].Calls != 200 || s.AgentsAboveBaseline[0].BaselineCalls != 280 {
		t.Errorf("agents above their baseline: %+v; want runner-a, 200 calls against 280 over the baseline", s.AgentsAboveBaseline)
	}
	if len(s.PriceMoves) != 0 || len(s.NewModels) != 0 || len(s.KeysFromNewSource) != 0 {
		t.Errorf("a runaway at the same price on the same key reads as more than a runaway: %+v", s)
	}
}

func TestAnAgentJustUnderThreeTimesItsBaselineIsNotFlagged(t *testing.T) {
	// 29 calls against ten a day is under three times its own day; 30 is at it.
	if s := signals(t, signalsDB(t, times(29, ordinary()))); len(s.AgentsAboveBaseline) != 0 {
		t.Errorf("29 calls against 10 a day flagged as a runaway: %+v", s.AgentsAboveBaseline)
	}
	if s := signals(t, signalsDB(t, times(30, ordinary()))); len(s.AgentsAboveBaseline) != 1 {
		t.Errorf("30 calls against 10 a day is three times its own day and was not flagged")
	}
}

func TestAChangeOfPriceIsFlatVolumeAtAnotherUnitPrice(t *testing.T) {
	c := ordinary()
	c.micros = 1000
	s := signals(t, signalsDB(t, times(10, c)))
	if len(s.PriceMoves) != 1 {
		t.Fatalf("price moves: %+v; want nova's", s.PriceMoves)
	}
	p := s.PriceMoves[0]
	// 500 micros for 1200 tokens is 416 666 micros per million; 1000 is 833 333.
	if p.Model != sigNova || p.MicrosPerM != 833_333 || p.BaselineMicrosPerM != 416_666 || p.ChangeBP != 10_000 {
		t.Errorf("nova's price move: %+v; want 833333 against 416666 micros per million tokens, +10000 bp", p)
	}
	if len(s.AgentsAboveBaseline) != 0 {
		t.Errorf("flat volume reads as a runaway: %+v", s.AgentsAboveBaseline)
	}
}

func TestAPriceMoveUnderTenPercentIsNotFlagged(t *testing.T) {
	c := ordinary()
	c.micros = 545 // +9%
	if s := signals(t, signalsDB(t, times(10, c))); len(s.PriceMoves) != 0 {
		t.Errorf("a 9%% move read as a change of price: %+v", s.PriceMoves)
	}
	c.micros = 550 // +10%
	if s := signals(t, signalsDB(t, times(10, c))); len(s.PriceMoves) != 1 {
		t.Errorf("a 10%% move was not flagged")
	}
}

func TestAMisconfigurationIsANewModelOrFarMoreTokensPerCall(t *testing.T) {
	c := ordinary()
	c.model, c.in, c.micros = "amazon.nova-pro-v1:0", 20_000, 8000
	s := signals(t, signalsDB(t, times(10, c)))
	if strings.Join(s.NewModels, ",") != "amazon.nova-pro-v1:0" {
		t.Errorf("models new on the day: %v; want the one nobody called in the 28 days before", s.NewModels)
	}
	if s.TokensPerCall != 20_200 || s.BaselineTokensPerCall != 1200 {
		t.Errorf("tokens per call %d against %d; want 20200 against 1200", s.TokensPerCall, s.BaselineTokensPerCall)
	}
}

func TestAKeyUsedFromANewSourceIsNamed(t *testing.T) {
	stolen := ordinary()
	stolen.agent, stolen.door, stolen.identity = "agent://lab.example/costcrew/intruder", "openai-wire", "agent_id_not_allowed"
	s := signals(t, signalsDB(t, append(times(10, ordinary()), times(30, stolen)...)))
	if len(s.KeysFromNewSource) != 1 {
		t.Fatalf("keys from a new source: %+v; want key-a from the intruder", s.KeysFromNewSource)
	}
	k := s.KeysFromNewSource[0]
	if k.Key != "key-a" || k.Agent != stolen.agent || k.Door != "openai-wire" || k.Calls != 30 {
		t.Errorf("the new source: %+v; want key-a, the intruder, through openai-wire, 30 calls", k)
	}
	if s.IdentityFindings != 30 {
		t.Errorf("identity findings: %d, want 30", s.IdentityFindings)
	}
}

func TestTheKeysOwnAgentThroughANewDoorIsANewSource(t *testing.T) {
	c := ordinary()
	c.door = "main"
	s := signals(t, signalsDB(t, times(10, c)))
	if len(s.KeysFromNewSource) != 1 || s.KeysFromNewSource[0].Door != "main" {
		t.Errorf("key-a through a door it never used: %+v; want one new source through main", s.KeysFromNewSource)
	}
}

func TestAKeyNeverSeenBeforeIsNotAKeyFromANewSource(t *testing.T) {
	c := ordinary()
	c.key, c.agent = "key-new", "agent://lab.example/costcrew/runner-new"
	s := signals(t, signalsDB(t, times(10, c)))
	if len(s.KeysFromNewSource) != 0 {
		t.Errorf("a key with no history read as a known key used from a new source: %+v", s.KeysFromNewSource)
	}
	if len(s.NewKeys) != 1 || s.NewKeys[0] != "key-new" {
		t.Errorf("new keys: %v; want key-new named as a key with no history", s.NewKeys)
	}
}

func TestSignalsReadOnlyTheAnomalysTeamAndServiceAndLeaveBlockedCallsOut(t *testing.T) {
	other := ordinary()
	other.team = "elsewhere"
	blocked := ordinary()
	blocked.blocked, blocked.micros = true, 0
	s := signals(t, signalsDB(t, append(append(times(10, ordinary()), times(500, other)...), times(7, blocked)...)))
	if s.Calls != 10 {
		t.Errorf("calls on the day: %d; want the anomaly's team's 10, blocked and other teams' calls apart", s.Calls)
	}
	if s.BlockedCalls != 7 {
		t.Errorf("blocked calls: %d, want 7", s.BlockedCalls)
	}
}

func TestNoGatewayRowsIsNoSignals(t *testing.T) {
	db := bareDB(t)
	if _, ok, err := finops.SignalsFor(db, sigAnomaly); ok || err != nil {
		t.Errorf("a store with no ai_calls gave signals (ok %v, err %v)", ok, err)
	}
	if _, ok, _ := finops.SignalsFor(signalsDB(t, nil), anomaly.Anomaly{Source: "aws", Team: "lab", Service: "AWS API", Day: sigDay}); ok {
		t.Errorf("a cloud anomaly gave the AI desk's signals")
	}
}

func TestTheSummaryCountsAndNamesNobody(t *testing.T) {
	stolen := ordinary()
	stolen.agent, stolen.door = "agent://lab.example/costcrew/intruder", "openai-wire"
	s := signals(t, signalsDB(t, append(times(200, ordinary()), times(30, stolen)...)))
	sum := s.Summary()
	for _, want := range []string{"230 calls against 10.0 a day", "1 agent far above its own baseline",
		"1 key used from a new source"} {
		if !strings.Contains(sum, want) {
			t.Errorf("the summary does not say %q:\n%s", want, sum)
		}
	}
	for _, name := range []string{"runner-a", "intruder", "key-a", "lab", "nova", "openai-wire", "bedrock"} {
		if strings.Contains(sum, name) {
			t.Errorf("the summary names %q, and it is sent where names are not: %s", name, sum)
		}
	}
}

// The share of output is a product before it is a share. A day of enough tokens
// wrapped it, the share no longer matched, and a real change of price was left
// out in silence.
func TestAChangeOfPriceOnAVeryLargeDayIsStillNamed(t *testing.T) {
	c := ordinary()
	c.in, c.out, c.micros = 5_000_000_000_000_000, 1_000_000_000_000_000, 9_000_000_000_000
	s := signals(t, signalsDB(t, []sigCall{c}))
	if len(s.PriceMoves) != 1 {
		t.Fatalf("price moves on a very large day: %+v; want nova's", s.PriceMoves)
	}
	if p := s.PriceMoves[0]; p.MicrosPerM != 1500 || p.ChangeBP != -9963 {
		t.Errorf("nova's price move on a very large day: %+v; want 1500 micros per million tokens, -9963 bp", p)
	}
}

func TestAVeryLargeRiseInPriceKeepsItsSize(t *testing.T) {
	c := ordinary()
	c.in, c.out, c.micros = 5, 1, 9_000_000_000_000
	s := signals(t, signalsDB(t, []sigCall{c}))
	if len(s.PriceMoves) != 1 {
		t.Fatalf("price moves on a very dear day: %+v; want nova's", s.PriceMoves)
	}
	// (1.5e18 - 416 666) * 10 000 / 416 666, in whole numbers.
	if p := s.PriceMoves[0]; p.MicrosPerM != 1_500_000_000_000_000_000 || p.ChangeBP != 36000057600082160 {
		t.Errorf("nova's price move on a very dear day: %+v; want 36000057600082160 bp", p)
	}
}
