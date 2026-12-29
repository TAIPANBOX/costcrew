package finops

// How much of the month's input was read from the model's cache (invariant
// 122): weighted by tokens, over the calls that carry cache counts, with the
// calls that carry none counted beside it.

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"sort"

	"github.com/TAIPANBOX/costcrew/internal/connectors"
)

// CacheCounts is the input tokens of calls that carry cache counts, and how
// many calls had input and no counts.
type CacheCounts struct {
	Read, Written, Uncached int64
	Calls, NoData           int
}

// Input is every input token of the calls that carry counts. An export's
// tokens_in is the uncached input alone, so the three add up to it.
func (c CacheCounts) Input() int64 { return c.Read + c.Written + c.Uncached }

// Figure is the share of the input read from the cache, in percent: rounded
// down, so only a month with nothing else reads 100, with one decimal below ten
// and never 0.0 for a sliver. "" with no counts.
func (c CacheCounts) Figure() string {
	if c.Calls == 0 {
		return ""
	}
	return percent(c.Read, c.Input())
}

// Share is Figure as a page prints it.
func (c CacheCounts) Share() string {
	if f := c.Figure(); f != "" {
		return f + "%"
	}
	return ""
}

// percent is part of whole, which is above zero, without leaving 64 bits:
// part*1000 is taken in 128.
func percent(part, whole int64) string {
	hi, lo := bits.Mul64(uint64(part), 1000)
	tenths, _ := bits.Div64(hi, lo, uint64(whole))
	switch {
	case tenths == 0 && part > 0:
		return "<0.1"
	case tenths < 100:
		return fmt.Sprintf("%d.%d", tenths/10, tenths%10)
	}
	return fmt.Sprintf("%d", tenths/10)
}

// Coverage says which calls with input the share was taken over.
func (c CacheCounts) Coverage() string {
	all := c.Calls + c.NoData
	if c.NoData == 0 {
		return fmt.Sprintf("All %d %s with input %s cache counts.", all, plural(all, "call", "calls"), plural(all, "carries", "carry"))
	}
	return fmt.Sprintf("%d of %d %s with input %s no cache counts and %s not in the share.", c.NoData, all,
		plural(all, "call", "calls"), plural(c.NoData, "carries", "carry"), plural(c.NoData, "is", "are"))
}

// CacheRow is one agent's calls to one model.
type CacheRow struct {
	Agent, Model string
	CacheCounts
}

// CacheShare is the month's cache counts, and the same by agent and model, the
// most input first.
type CacheShare struct {
	CacheCounts
	Rows []CacheRow
}

// ErrTooManyTokens is a month whose token counts do not fit in 64 bits
// together (invariant 99).
var ErrTooManyTokens = errors.New("the month's token counts are too large to add up in 64 bits")

// CacheHits reads the month's calls the gateway did not refuse. A call with no
// input at all, one that wrote output alone or was settled with no counts, is
// in neither side: the default export writes 0 for its cache counts and the 1.5
// file leaves them unknown (invariant 120), and the figure must not follow the
// file.
func CacheHits(db *sql.DB, month string) (CacheShare, error) {
	var s CacheShare
	if has, err := aiCallsTableExists(db); err != nil || !has {
		return s, err
	}
	rows, err := db.Query(`SELECT agent, model, tokens_in, cache_read_tokens, cache_write_tokens
		FROM ai_calls WHERE day LIKE ? AND blocked=0 AND `+connectors.CallSQL, month+"%")
	if err != nil {
		return s, err
	}
	defer rows.Close()
	by := map[[2]string]*CacheCounts{}
	var total int64 // every token counted, so no other sum here can wrap
	for rows.Next() {
		var agent, model string
		var in int64
		var read, written sql.NullInt64
		if err := rows.Scan(&agent, &model, &in, &read, &written); err != nil {
			return CacheShare{}, err
		}
		if in <= 0 && read.Int64 <= 0 && written.Int64 <= 0 {
			continue
		}
		r := by[[2]string{agent, model}]
		if r == nil {
			r = &CacheCounts{}
			by[[2]string{agent, model}] = r
		}
		if !read.Valid || !written.Valid {
			s.NoData++
			r.NoData++
			continue
		}
		for _, n := range []int64{in, read.Int64, written.Int64} {
			if n > math.MaxInt64-total {
				return CacheShare{}, ErrTooManyTokens
			}
			total += n
		}
		for _, c := range []*CacheCounts{&s.CacheCounts, r} {
			c.Calls++
			c.Uncached += in
			c.Read += read.Int64
			c.Written += written.Int64
		}
	}
	if err := rows.Err(); err != nil {
		return CacheShare{}, err
	}
	for k, c := range by {
		s.Rows = append(s.Rows, CacheRow{Agent: k[0], Model: k[1], CacheCounts: *c})
	}
	sort.Slice(s.Rows, func(i, j int) bool {
		x, y := s.Rows[i], s.Rows[j]
		if x.Input() != y.Input() {
			return x.Input() > y.Input()
		}
		if x.Agent != y.Agent {
			return x.Agent < y.Agent
		}
		return x.Model < y.Model
	})
	return s, nil
}

// noCacheCounts is the refusal of a month with no share to compute, with where
// the counts come from.
func (s CacheShare) noCacheCounts() string {
	why := "no call of this month has input with cache counts"
	if s.NoData > 0 {
		why = fmt.Sprintf("%d %s with input this month and none carries cache counts", s.NoData,
			plural(s.NoData, "call", "calls"))
	}
	return why + ", so there is no share to compute. TokenFuse writes them into its FOCUS export from version 1.26: " +
		"read an export written by 1.26 or later on the TokenFuse FOCUS export connector (/connectors/tokenfuse-focus)."
}

// cacheHitKPI is the cache hit rate as a KPI. The target has no number: what a
// good share is depends on the work.
func cacheHitKPI(db *sql.DB, period string) (KPI, error) {
	k := KPI{ID: "cache-hit-rate", Name: "Cache hit rate", Group: "Unit economics", Target: "trending up"}
	s, err := CacheHits(db, period)
	switch {
	case errors.Is(err, ErrTooManyTokens):
		k.Blocked = err.Error()
		return k, nil
	case err != nil:
		return k, err
	case s.Calls == 0:
		k.Blocked = s.noCacheCounts()
		return k, nil
	}
	k.HasVal, k.Value, k.Unit = true, s.Figure(), "% of input tokens"
	k.Note = "Input tokens read from the model's cache, over all input tokens (uncached, cache reads and cache writes), " +
		"of the calls the gateway did not refuse. " + s.Coverage()
	return k, nil
}
