package deliver

// Invariant 116: an AI-desk anomaly's triage packet carries the gateway's own
// signals; under -prompt-data aggregates only their counts.

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/anomaly"
	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/crew"
	"github.com/TAIPANBOX/costcrew/internal/finops"
	"github.com/TAIPANBOX/costcrew/internal/money"
)

const sigRunner = "agent://lab.example/costcrew/runner-a"

// signalsPacket plants an AI-desk anomaly over 28 ordinary days of runner-a
// and a day on which runner-a made 200 calls and a known key was used from an
// agent and a door it never was.
func signalsPacket(t *testing.T) (*sql.DB, func() string) {
	t.Helper()
	db := deliverTestDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	day := "2026-12-10"
	d0, _ := time.Parse("2006-01-02", day)
	row := 0
	ins := func(d, agent, door, identity string, n int) {
		for i := 0; i < n; i++ {
			row++
			if _, err := db.Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,team,agent,run_id,provider,model,
				tokens_in,tokens_out,billed_microusd,blocked,basis,key_id,door,identity_reason)
				VALUES('s',?,?,?,'lab',?,'r','AWS','amazon.nova-2-lite-v1:0',1000,200,500,0,'settled','key-a',?,?)`,
				row, d+"T10:00:00Z", d, agent, door, identity); err != nil {
				t.Fatal(err)
			}
		}
	}
	for i := 28; i >= 1; i-- {
		ins(d0.AddDate(0, 0, -i).Format("2006-01-02"), sigRunner, "bedrock", "", 10)
	}
	ins(day, sigRunner, "bedrock", "", 200)
	ins(day, "agent://lab.example/costcrew/intruder", "openai-wire", "agent_id_not_allowed", 30)

	an := anomaly.Anomaly{ID: "A-ai-sig", Source: "ai", Team: "lab", Service: "AWS API", Day: day,
		Direction: "up", Amount: money.Cents(12), Baseline: money.Cents(1), Excess: money.Cents(11), Z: 9.1,
		RuleVer: anomaly.RuleVersion, State: anomaly.Open, DetectedAt: "2026-12-11T00:00:00Z"}
	plantAnomaly(t, db, an)
	task, err := crew.GetTask(db, plantFixtureDriverTask(t, db, an.ID, "ai"))
	if err != nil {
		t.Fatal(err)
	}
	a := crew.Analyst{Name: "triage-ai", Desk: "ai", State: "active",
		Skills: []string{"anomaly-triage", "driver-classification"}}
	return db, func() string { return Packet(db, task, a, false) }
}

func TestAnAIAnomalysPacketCarriesTheGatewaysSignals(t *testing.T) {
	_, packet := signalsPacket(t)
	got := packet()
	for _, want := range []string{
		"The gateway's signals for this anomaly",
		"230 calls against 10.0 a day",
		sigRunner + ": 200 calls against 10.0 a day",
		"key key-a used by agent://lab.example/costcrew/intruder through the openai-wire door, 30 calls",
		"30 calls with an identity finding",
		"runaway_agent", "price_change", "misconfiguration",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the packet is missing %q:\n%s", want, got)
		}
	}
	if i, j := strings.Index(got, "The anomaly\n"), strings.Index(got, "The gateway's signals"); i < 0 || j < i {
		t.Errorf("the signals come before the anomaly they are about")
	}
}

func TestUnderAggregatesTheSignalsAreCountsAlone(t *testing.T) {
	db, packet := signalsPacket(t)
	p, err := NewPolicy(PromptAggregates, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p.Bind(db)
	t.Cleanup(SetActivePolicy(p))
	got := packet()
	if !strings.Contains(got, "1 agent far above its own baseline") || !strings.Contains(got, "1 key used from a new source") {
		t.Errorf("the aggregates packet lost the signals' counts:\n%s", got)
	}
	for _, name := range []string{"runner-a", "intruder", "key-a", "openai-wire"} {
		if strings.Contains(got, name) {
			t.Errorf("the aggregates packet names %q:\n%s", name, got)
		}
	}
}

func TestACloudAnomalysPacketCarriesNoGatewaySignals(t *testing.T) {
	_, _, packet, _ := hintPacketFixture(t)
	if got := packet(false); strings.Contains(got, "The gateway's signals") {
		t.Errorf("a cloud anomaly's packet carries the gateway's signals:\n%s", got)
	}
}

func TestThePacketsSignalListsAreBoundedAndANewAgentCarriesItsVolume(t *testing.T) {
	db, packet := signalsPacket(t)
	for i := 0; i < 25; i++ {
		agent := fmt.Sprintf("agent://lab.example/costcrew/new-%02d", i)
		if _, err := db.Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,team,agent,run_id,provider,model,
			tokens_in,tokens_out,billed_microusd,blocked,basis,key_id,door)
			VALUES('n',?,'2026-12-10T11:00:00Z','2026-12-10','lab',?,'r','AWS','amazon.nova-2-lite-v1:0',1000,200,500,0,'settled',?,'bedrock')`,
			i+1, agent, fmt.Sprintf("key-n%02d", i)); err != nil {
			t.Fatal(err)
		}
	}
	got := packet()
	if !strings.Contains(got, "  and 16 more\n") { // 25 and the intruder
		t.Errorf("26 new agents are not bounded to %d with the rest counted:\n%s", finops.SignalListMax, got)
	}
	if !strings.Contains(got, "keys new on the day: ") || !strings.Contains(got, " and 15 more\n") {
		t.Errorf("25 new keys are not bounded:\n%s", got)
	}
	if !strings.Contains(got, "agent://lab.example/costcrew/new-00: 1 calls, spend") {
		t.Errorf("a new agent's line does not carry its calls and spend:\n%s", got)
	}
}

func TestAnAnomalysSignalsThatDoNotFitAreSaidToBeRefused(t *testing.T) {
	db, packet := signalsPacket(t)
	if _, err := db.Exec(`UPDATE ai_calls SET billed_microusd=9223372036854775807 WHERE rowid IN (SELECT MIN(rowid) FROM ai_calls WHERE day='2026-12-10' GROUP BY agent)`); err != nil {
		t.Fatal(err)
	}
	if got := packet(); !strings.Contains(got, "The gateway's signals for this anomaly (its calls on 2026-12-10)\n  refused, ") {
		t.Errorf("the packet does not say the signals are refused:\n%s", got)
	}
}
