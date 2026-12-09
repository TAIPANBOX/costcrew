package typryx

// Invariant 116: the triage.anomaly_class template reads the anomaly field,
// so an AI-desk anomaly's anomaly line carries the gateway's signals as
// counts, with no agent, key, team or door named.

import (
	"strings"
	"testing"
	"time"

	"github.com/TAIPANBOX/costcrew/internal/anomaly"
	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/money"
)

func TestAnAIAnomalysLineCarriesTheSignalCountsAndNoNames(t *testing.T) {
	db := testDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	day := "2026-12-10"
	d0, _ := time.Parse("2006-01-02", day)
	row := 0
	ins := func(d, agent, door string, n int) {
		for i := 0; i < n; i++ {
			row++
			if _, err := db.Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,team,agent,run_id,provider,model,
				tokens_in,tokens_out,billed_microusd,blocked,basis,key_id,door)
				VALUES('s',?,?,?,'lab',?,'r','AWS','amazon.nova-2-lite-v1:0',1000,200,500,0,'settled','key-a',?)`,
				row, d+"T10:00:00Z", d, agent, door); err != nil {
				t.Fatal(err)
			}
		}
	}
	for i := 28; i >= 1; i-- {
		ins(d0.AddDate(0, 0, -i).Format("2006-01-02"), "agent://lab.example/costcrew/runner-a", "bedrock", 10)
	}
	ins(day, "agent://lab.example/costcrew/intruder", "openai-wire", 30)
	an := anomaly.Anomaly{ID: "A-ai", Source: "ai", Team: "lab", Service: "AWS API", Day: day,
		Direction: "up", Amount: money.Cents(2), Baseline: money.Cents(1), Excess: money.Cents(1), Z: 5}
	line := State(db, an)["anomaly"]
	if !strings.Contains(line, "1 key used from a new source") || !strings.Contains(line, "1 agent new on the day") {
		t.Errorf("the anomaly line does not carry the gateway's signals: %s", line)
	}
	for _, name := range []string{"intruder", "runner-a", "key-a", "openai-wire", "bedrock"} {
		if strings.Contains(line, name) {
			t.Errorf("the anomaly line names %q: %s", name, line)
		}
	}
	// A cloud anomaly's line is what it always was.
	cloud := anomaly.Anomaly{ID: "A-c", Source: "aws", Team: "lab", Service: "Amazon EC2", Day: day,
		Direction: "up", Amount: money.Cents(2), Baseline: money.Cents(1), Excess: money.Cents(1), Z: 5}
	if l := State(db, cloud)["anomaly"]; strings.Contains(l, "signals") {
		t.Errorf("a cloud anomaly's line carries the AI desk's signals: %s", l)
	}
}
