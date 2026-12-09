package finops_test

// Invariant 116, after review: the signals must not cry wolf on the ordinary
// shapes of a crew (a shared key, a recently hired agent, a model priced at
// the fallback rate, longer answers at the same price), and must still see a
// new agent in a loop and a blocked call on a known key.

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/finops"
)

func dayBefore(n int) string {
	d0, _ := time.Parse("2006-01-02", sigDay)
	return d0.AddDate(0, 0, -n).Format("2006-01-02")
}

func TestANewAgentOnAKeyTheCrewAlreadySharesIsNotAKeyFromANewSource(t *testing.T) {
	// key-a was used by runner-a and runner-b through the Bedrock door: a
	// crew key. A newly hired runner-c on it through the same door is a hire.
	b := ordinary()
	b.day, b.agent = dayBefore(3), "agent://lab.example/costcrew/runner-b"
	c := ordinary()
	c.agent = "agent://lab.example/costcrew/runner-c"
	s := signals(t, signalsDB(t, append(times(5, b), times(10, c)...)))
	if len(s.KeysFromNewSource) != 0 {
		t.Errorf("a new agent on a key two agents already shared read as a stolen key: %+v", s.KeysFromNewSource)
	}
}

func TestAnAgentHiredThreeDaysAgoAtAnEvenPaceIsNotARunaway(t *testing.T) {
	var day []sigCall
	for i := 3; i >= 1; i-- {
		c := ordinary()
		c.day, c.agent, c.key = dayBefore(i), "agent://lab.example/costcrew/hired", "key-h"
		day = append(day, times(10, c)...)
	}
	c := ordinary()
	c.agent, c.key = "agent://lab.example/costcrew/hired", "key-h"
	day = append(day, times(10, c)...)
	s := signals(t, signalsDB(t, day))
	for _, a := range s.AgentsAboveBaseline {
		if strings.HasSuffix(a.Agent, "/hired") {
			t.Errorf("an agent at ten calls a day since it was hired three days ago read as a runaway: %+v", a)
		}
	}
}

func TestOneCallTodayAfterOneCallAMonthAgoIsNotARunaway(t *testing.T) {
	old := ordinary()
	old.day, old.agent, old.key = dayBefore(27), "agent://lab.example/costcrew/rare", "key-r"
	now := ordinary()
	now.agent, now.key = "agent://lab.example/costcrew/rare", "key-r"
	s := signals(t, signalsDB(t, []sigCall{old, now}))
	for _, a := range s.AgentsAboveBaseline {
		if strings.HasSuffix(a.Agent, "/rare") {
			t.Errorf("one call today after one call a month ago read as a runaway: %+v", a)
		}
	}
}

func TestFallbackPricedCallsAreLeftOutAsTheSeriesLeavesThemOut(t *testing.T) {
	// The anomaly's series (deriveCharges) carries no fallback-priced call, so
	// neither do the volume figures beside it.
	f := ordinary()
	f.fallback, f.micros = true, 15_000
	s := signals(t, signalsDB(t, append(times(10, ordinary()), times(200, f)...)))
	if s.Calls != 10 {
		t.Errorf("calls on the day: %d; want 10, the fallback-priced 200 apart", s.Calls)
	}
	if s.FallbackCalls != 200 {
		t.Errorf("fallback-priced calls: %d, want 200 counted apart", s.FallbackCalls)
	}
	if len(s.AgentsAboveBaseline) != 0 {
		t.Errorf("calls whose money is not in the series made a runaway: %+v", s.AgentsAboveBaseline)
	}
}

func TestANewAgentInALoopCarriesItsVolume(t *testing.T) {
	c := ordinary()
	c.agent, c.key = "agent://lab.example/costcrew/looping", "key-l"
	s := signals(t, signalsDB(t, append(times(10, ordinary()), times(400, c)...)))
	if len(s.NewAgents) != 1 || s.NewAgents[0].Calls != 400 || s.NewAgents[0].SpendMicros != 400*500 {
		t.Fatalf("new agents: %+v; want the looping agent with its 400 calls and their spend", s.NewAgents)
	}
	if sum := s.Summary(); !strings.Contains(sum, "1 agent new on the day (400 calls)") {
		t.Errorf("the summary does not carry the new agent's volume:\n%s", sum)
	}
}

func TestLongerAnswersAtTheSamePriceAreNotAChangeOfPrice(t *testing.T) {
	// Output costs five times input: 1000 in at 0.25 and 200 out at 1.25 is 500
	// micros. The same rates over 1000 in and 600 out are 1000 micros: the
	// blended rate per token rose 25%, and no price changed.
	c := ordinary()
	c.out, c.micros = 600, 1000
	if s := signals(t, signalsDB(t, times(10, c))); len(s.PriceMoves) != 0 {
		t.Errorf("a longer answer at unchanged rates read as a change of price: %+v", s.PriceMoves)
	}
}

func TestAModelThatWasFreeAndNowCostsIsAChangeOfPrice(t *testing.T) {
	var day []sigCall
	for i := 3; i >= 1; i-- {
		c := ordinary()
		c.day, c.model, c.micros = dayBefore(i), "free-model", 0
		day = append(day, c)
	}
	c := ordinary()
	c.model = "free-model"
	s := signals(t, signalsDB(t, append(day, times(10, c)...)))
	found := false
	for _, p := range s.PriceMoves {
		if p.Model == "free-model" && p.FromZero && p.BaselineMicrosPerM == 0 {
			found = true
		}
	}
	if !found {
		t.Errorf("a model priced at nothing in the baseline and at a price on the day is not a price move: %+v", s.PriceMoves)
	}
}

func TestABlockedCallOnAKnownKeyFromANewSourceIsNamed(t *testing.T) {
	// Under identity enforce the stolen key's calls are refused, and they are
	// the evidence.
	stolen := ordinary()
	stolen.agent, stolen.door, stolen.blocked, stolen.micros = "agent://lab.example/costcrew/intruder", "openai-wire", true, 0
	stolen.identity = "agent_id_not_allowed"
	s := signals(t, signalsDB(t, append(times(10, ordinary()), times(30, stolen)...)))
	if len(s.KeysFromNewSource) != 1 || s.KeysFromNewSource[0].Calls != 30 || s.KeysFromNewSource[0].Blocked != 30 {
		t.Errorf("a known key refused for an agent it was never used by: %+v; want one new source, 30 calls, all blocked", s.KeysFromNewSource)
	}
}

func TestABaselineFromAnExportWithoutKeysNamesNoKeyAsNew(t *testing.T) {
	var day []sigCall
	for i := 28; i >= 1; i-- {
		c := ordinary()
		c.day, c.noKeyColumn = dayBefore(i), true
		day = append(day, c)
	}
	// signalsDB's own baseline carries key-a; use another agent and key so
	// the only baseline that could know the key is the pre-1.7.0 one.
	for i := range day {
		day[i].agent, day[i].key = "agent://lab.example/costcrew/old", "key-o"
	}
	c := ordinary()
	c.agent, c.key = "agent://lab.example/costcrew/old", "key-o"
	s := signals(t, signalsDB(t, append(day, times(10, c)...)))
	for _, k := range s.NewKeys {
		if k == "key-o" {
			t.Errorf("a key whose agent's baseline came from an export without keys read as new: %v", s.NewKeys)
		}
	}
}

func TestTheSignalListsAreBounded(t *testing.T) {
	var day []sigCall
	for i := 0; i < 15; i++ {
		m := fmt.Sprintf("model-%02d", i)
		b := ordinary()
		b.day, b.model = dayBefore(2), m
		c := ordinary()
		c.model, c.micros = m, 1000
		day = append(day, b, c)
	}
	s := signals(t, signalsDB(t, day))
	if len(s.PriceMoves) != 15 {
		t.Fatalf("price moves %d; want all 15 counted", len(s.PriceMoves))
	}
	sum := s.Summary()
	if strings.Count(sum, "%") != finops.SignalListMax || !strings.Contains(sum, "and 5 more") {
		t.Errorf("the summary gives every price move, want the first %d and the rest counted: %s", finops.SignalListMax, sum)
	}
}
