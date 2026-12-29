package finops_test

// Invariant 122: the cache hit rate is weighted by tokens, over the calls that
// carry cache counts, and says how many do not.

import (
	"database/sql"
	"errors"
	"math"
	"os"
	"reflect"
	"testing"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
	"github.com/TAIPANBOX/costcrew/internal/finops"
)

// cacheCall is one call's tokens as an export stated them; nil is a count the
// export did not carry.
type cacheCall struct {
	agent, model    string
	in, out         int64
	read, written   any
	blocked, charge bool
	day             string
}

func plantCache(t *testing.T, db *sql.DB, calls ...cacheCall) {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COALESCE(MAX(row_no),0) FROM ai_calls`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	for _, c := range calls {
		n++
		day, agent, model := c.day, c.agent, c.model
		if day == "" {
			day = dec + "-05"
		}
		if agent == "" {
			agent = "a1"
		}
		if model == "" {
			model = "m1"
		}
		if _, err := db.Exec(`INSERT INTO ai_calls(file_sha256,row_no,ts,day,agent,model,tokens_in,tokens_out,cache_read_tokens,
			cache_write_tokens,billed_microusd,blocked,basis,cost_only) VALUES('c',?,?,?,?,?,?,?,?,?,1,?,'settled',?)`,
			n, day+"T09:00:00Z", day, agent, model, c.in, c.out, c.read, c.written, c.blocked, c.charge); err != nil {
			t.Fatal(err)
		}
	}
}

// cacheDB is a store the KPI library reads, with the gateway's table.
func cacheDB(t *testing.T) *sql.DB {
	t.Helper()
	db := kpiDB(t)
	if err := connectors.EnsureFocusSchema(db); err != nil {
		t.Fatal(err)
	}
	return db
}

func kpiByID(t *testing.T, db *sql.DB, month, id string) finops.KPI {
	t.Helper()
	ks, err := finops.KPIs(db, month)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range ks {
		if k.ID == id {
			return k
		}
	}
	t.Fatalf("no %s KPI", id)
	return finops.KPI{}
}

func cacheHits(t *testing.T, db *sql.DB, month string) finops.CacheShare {
	t.Helper()
	c, err := finops.CacheHits(db, month)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCacheHitRateCountsOnlyCallsThatCarryCacheColumns(t *testing.T) {
	db := cacheDB(t)
	plantCache(t, db,
		cacheCall{in: 100, out: 5, read: 300, written: 0},
		cacheCall{agent: "a2", model: "m2", in: 100, out: 5, read: 0, written: 100},
		cacheCall{in: 0, out: 5, read: 500, written: 0},                  // cache alone is input
		cacheCall{in: 1000, out: 5},                                      // no counts: named, not in the share
		cacheCall{in: 50, out: 5, read: 5000, written: 0, blocked: true}, // refused
		cacheCall{read: 7000, written: 0, charge: true},                  // a charge is not a call
		cacheCall{in: 50, read: 5000, written: 0, day: "2026-11-30"},     // another month
	)
	c := cacheHits(t, db, dec)
	if c.Read != 800 || c.Written != 100 || c.Uncached != 200 || c.Calls != 3 || c.NoData != 1 || c.Share() != "72%" {
		t.Errorf("read %d written %d uncached %d over %d calls, %d without, share %q; want 800, 100, 200, 3, 1, 72%%",
			c.Read, c.Written, c.Uncached, c.Calls, c.NoData, c.Share())
	}
	if len(c.Rows) != 2 || c.Rows[0].Agent != "a1" || c.Rows[0].Model != "m1" || c.Rows[0].Share() != "88%" ||
		c.Rows[0].NoData != 1 || c.Rows[1].Agent != "a2" || c.Rows[1].Share() != "0.0%" {
		t.Errorf("by agent and model: %+v", c.Rows)
	}
	k := kpiByID(t, db, dec, "cache-hit-rate")
	if k.Value != "72" || !k.HasVal || k.Unit != "% of input tokens" || k.Blocked != "" {
		t.Errorf("the KPI reads %q %q, refusal %q", k.Value, k.Unit, k.Blocked)
	}
	has(t, "the note", k.Note, "1 of 4 calls with input carries no cache counts")
}

// An output-only call reads as zero cached in the default export and as unknown
// in the 1.5 file, and has no input either way: it is in neither count.
func TestACallWithOutputAloneIsInNeitherSideOfTheCacheShare(t *testing.T) {
	for name, zero := range map[string]any{"default": 0, "1.5": nil} {
		db := cacheDB(t)
		plantCache(t, db,
			cacheCall{in: 100, read: 100, written: 0},
			cacheCall{out: 50, read: zero, written: zero},
		)
		c := cacheHits(t, db, dec)
		if c.Calls != 1 || c.NoData != 0 || c.Share() != "50%" {
			t.Errorf("%s: %d calls, %d without, %q; want 1, 0, 50%%", name, c.Calls, c.NoData, c.Share())
		}
		has(t, name+" note", kpiByID(t, db, dec, "cache-hit-rate").Note, "All 1 call with input carries cache counts")
	}
}

func TestAMonthWithNoCacheCountsRefusesTheCacheHitRate(t *testing.T) {
	db := cacheDB(t)
	plantCache(t, db, cacheCall{in: 100, out: 5})
	k := kpiByID(t, db, dec, "cache-hit-rate")
	if k.HasVal || k.Value != "" || k.Unit != "" {
		t.Errorf("a figure from no counts: %q %q", k.Value, k.Unit)
	}
	has(t, "the refusal", k.Blocked, "1 call with input", "none carries cache counts", "1.26", "/connectors/tokenfuse-focus")
	// And with no calls at all.
	has(t, "the refusal of an empty month", kpiByID(t, cacheDB(t), dec, "cache-hit-rate").Blocked, "no call", "1.26")
}

func TestAMonthOfTooManyTokensIsRefusedNeverWrapped(t *testing.T) {
	db := cacheDB(t)
	plantCache(t, db, cacheCall{in: math.MaxInt64 - 5, read: 0, written: 0}, cacheCall{in: 10, read: 0, written: 0})
	if _, err := finops.CacheHits(db, dec); !errors.Is(err, finops.ErrTooManyTokens) {
		t.Errorf("a sum past 64 bits reads as %v", err)
	}
	k := kpiByID(t, db, dec, "cache-hit-rate")
	if k.HasVal {
		t.Errorf("a wrapped figure: %q", k.Value)
	}
	has(t, "the refusal", k.Blocked, "too large to add up")
}

// The published pair of one trace gives the same figure and the same coverage
// from either file, the output-only call included.
func TestTheCacheFigureIsTheSameFromEitherShapeOfTheExport(t *testing.T) {
	read := func(path string) []byte {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for name, pair := range map[string][2]string{
		"published outcomes": {"testdata/parity/export-default.csv", "testdata/parity/export-1.5.csv"},
		"both shapes": {"../connectors/testdata/tokenfuse-focus-both-shapes-default.csv",
			"../connectors/testdata/tokenfuse-focus-both-shapes-1.5.csv"},
	} {
		var got [2]finops.CacheShare
		var month string
		for i, path := range pair {
			db := bareDB(t)
			importFolder(t, db, map[string][]byte{"export.csv": read(path)})
			m, ok, err := finops.LatestRealAIMonth(db)
			if err != nil || !ok {
				t.Fatal(path, ok, err)
			}
			month, got[i] = m, cacheHits(t, db, m)
		}
		if !reflect.DeepEqual(got[0], got[1]) {
			t.Errorf("%s, %s: the default file gives %+v and the 1.5 file %+v", name, month, got[0], got[1])
		}
		if got[0].Calls == 0 {
			t.Errorf("%s: no call with cache counts, so nothing was compared", name)
		}
	}
}
