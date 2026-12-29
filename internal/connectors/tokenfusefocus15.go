package connectors

// The gateway's own FOCUS 1.5 file (`tokenfuse focus-export --spec 1.5`,
// TokenFuse 1.38 and later), invariant 120.
//
// It says of a trace what the default export says, in another shape. A call is
// one row per kind of token it was priced on, up to five, and the call's cost
// is parted between them. BilledCost is 0 on every row: FOCUS has that column
// only from the party that invoices, which the gateway is not. The cost it
// charged its own ledger is in EffectiveCost, and x_cost_source says so.
//
// So this reader joins the rows of a call back into the one row the default
// export would have written and hands it to that export's own parser. There is
// one rule for what a call is, what is refused and what a value may hold, and
// two files of one trace cannot come to differ on it.
//
// What is refused, and how much with it: a VALUE the default export would be
// refused on costs its own call, as there. Anything that says the FILE is not
// the shape described above (another cost source, an amount in BilledCost, a
// kind of token unknown here, a call with a row missing) refuses the file
// whole. A shape read by guess puts a wrong figure on a page, and a refused
// file puts a sentence there.

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/TAIPANBOX/costcrew/internal/money"
)

// CostSourceLedger is x_cost_source of the gateway's 1.5 file: the amount is
// what the gateway charged its own ledger, not what a provider invoiced. It is
// the one source this reader knows.
const CostSourceLedger = "gateway-ledger"

// generation15 is the export generation of a 1.5 row (supersede): one above the
// newest default export, because it says everything that one does and the money
// by token kind as well. exportGenerationSQL counts the same from the row.
const generation15 = 7

// fromCall names, for each column of the default export, the 1.5 column that
// holds the same value on every row of a call.
var fromCall = [][2]string{
	{"BillingCurrency", "BillingCurrency"}, {"ChargePeriodStart", "ChargePeriodStart"},
	{"ProviderName", "ServiceProviderName"}, {"ResourceId", "ResourceId"},
	{"x_agent_id", "PrincipalId"}, {"x_key_id", "CredentialId"},
	{"x_run_id", "x_run_id"}, {"x_parent_run_id", "x_parent_run_id"}, {"x_model", "x_model"},
	{"x_blocked", "x_blocked"}, {"x_block_reason", "x_block_reason"}, {"x_cost_basis", "x_cost_basis"},
	{"x_outcome", "x_outcome"}, {"x_unit", "x_unit"}, {"x_identity_reason", "x_identity_reason"},
	{"x_price_basis", "x_price_basis"}, {"x_pii_findings", "x_pii_findings"}, {"x_step", "x_step"},
	{"x_cost_only", "x_cost_only"}, {"x_price_mode", "x_price_mode"},
}

// onOneRow are the columns that belong to the call and not to a kind of token.
// The gateway writes each on one row of the call, so that a sum over the file
// does not multiply it.
var onOneRow = []string{"x_tool_calls", "x_reasoning_tokens", "x_reasoning_basis",
	"x_tool_result_tokens_est", "x_tool_result_new_tokens_est", "x_tool_result_count"}

// numbers15 are the ones among fromCall and onOneRow that hold a number. The
// gateway marks text cells only, so an apostrophe on one of these is no mark of
// its and the value is refused as it stands.
var numbers15 = map[string]bool{"x_step": true, "x_tool_calls": true, "x_reasoning_tokens": true,
	"x_tool_result_tokens_est": true, "x_tool_result_new_tokens_est": true, "x_tool_result_count": true}

// ofTheRow are the columns read on every row for that row alone.
var ofTheRow = []string{"BilledCost", "EffectiveCost", "ChargeCategory", "ChargeClass", "ConsumedQuantity",
	"ConsumedUnit", "SkuPriceDetails", "x_call_part", "x_call_parts", "x_cost_source"}

// joined is the header of the row a call is joined into: the default export's
// names for everything above, the cost and the counts.
var joined = func() map[string]int {
	names := []string{"BilledCost", "x_tokens_in", "x_tokens_out", "x_cache_read_tokens", "x_cache_write_tokens",
		"x_cache_write_1h_tokens"}
	for _, c := range fromCall {
		names = append(names, c[0])
	}
	names = append(names, onOneRow...)
	col := map[string]int{}
	for i, n := range names {
		col[n] = i
	}
	return col
}()

// in15 puts the default parser's refusals into the words of the file read.
var in15 = strings.NewReplacer("BilledCost", "EffectiveCost", "x_agent_id", "PrincipalId",
	"x_key_id", "CredentialId")

// isFocus15 is whether a header is the 1.5 shape: it names the seller the way
// FOCUS 1.5 does, or carries a column only that file has.
func isFocus15(col map[string]int) bool {
	for _, n := range []string{"ServiceProviderName", "x_call_part", "x_call_parts", "x_cost_source"} {
		if _, ok := col[n]; ok {
			return true
		}
	}
	return false
}

// checkHeader15 refuses a header this reader would have to guess at.
func checkHeader15(header []string, col map[string]int) error {
	if _, ok := col["ProviderName"]; ok {
		return errors.New("the header has columns of both shapes of the gateway's export (ProviderName and those of " +
			"FOCUS 1.5), and which one the amounts follow cannot be told")
	}
	if len(col) != len(header) {
		seen := map[string]bool{}
		for _, h := range header {
			if seen[h] {
				return fmt.Errorf("the header names %s twice", h)
			}
			seen[h] = true
		}
	}
	has := func(n string) bool { _, ok := col[n]; return ok }
	if has("x_run_id") && !has("x_call_part") && !has("x_call_parts") && !has("x_cost_source") {
		return errors.New("a FOCUS 1.5 export from before TokenFuse 1.38: it does not say which rows are one call, and " +
			"its amounts stand in BilledCost. Export the same period again with TokenFuse 1.38 or later")
	}
	var missing []string
	need := func(n string) {
		if !has(n) {
			missing = append(missing, n)
		}
	}
	for _, c := range ofTheRow {
		need(c)
	}
	for _, c := range fromCall {
		need(c[1])
	}
	for _, c := range onOneRow {
		need(c)
	}
	if len(missing) > 0 {
		return fmt.Errorf("a FOCUS 1.5 file missing required column(s): %s. `tokenfuse focus-export --spec 1.5` "+
			"without --columns writes them all", strings.Join(missing, ", "))
	}
	return nil
}

// kind is what a row of a call is the cost of.
type kind int

const (
	noKind       kind = iota // a cost with no count: a guardrail's charge, a call settled on an estimate
	inputUnknown             // input of a trace from before the cache counts
	inputUncached
	inputRead
	inputWrite5m
	inputWrite1h
	output
	kinds // how many there are
)

var kindNames = [kinds]string{"no kind of token", "input of unknown cache state", "uncached input", "cached input read",
	"a cache write for five minutes", "a cache write for an hour", "output"}

// kindOf reads SkuPriceDetails. Only what the gateway writes is known: a new
// kind of token has its own price and its own count, and there is no column
// here it could be added to without saying something false.
func kindOf(details string) (kind, error) {
	if details == "" {
		return noKind, nil
	}
	var d map[string]any
	if err := json.Unmarshal([]byte(details), &d); err != nil || d == nil {
		return 0, errors.New("SkuPriceDetails is not a JSON object")
	}
	word := func(key string) string {
		v, ok := d[key]
		if !ok {
			return ""
		}
		if s, ok := v.(string); ok && s != "" {
			return s
		}
		return fmt.Sprintf("(%v)", v)
	}
	direction, action, ttl := word("TokenDirection"), word("TokenCacheAction"), word("x_CacheTtl")
	switch [3]string{direction, action, ttl} {
	case [3]string{"Input", "", ""}:
		return inputUnknown, nil
	case [3]string{"Input", "Uncached", ""}:
		return inputUncached, nil
	case [3]string{"Input", "Read", ""}:
		return inputRead, nil
	case [3]string{"Input", "Write", "5m"}:
		return inputWrite5m, nil
	case [3]string{"Input", "Write", "1h"}:
		return inputWrite1h, nil
	case [3]string{"Output", "", ""}:
		return output, nil
	}
	return 0, fmt.Errorf("SkuPriceDetails names a kind of token this reader does not know "+
		"(TokenDirection %q, TokenCacheAction %q, x_CacheTtl %q)", direction, action, ttl)
}

// amount15 is an amount as the gateway writes it: a plain decimal of at most
// six places, which is a micro-dollar. More places would be rounded on each row
// of a call, and the call would not cost what its rows add up to.
var amount15 = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

func parseAmount15(s string) (money.Micros, error) {
	if !amount15.MatchString(s) {
		return 0, fmt.Errorf("EffectiveCost %q is not a decimal amount", s)
	}
	if _, frac, _ := strings.Cut(s, "."); len(frac) > 6 {
		return 0, fmt.Errorf("EffectiveCost %q has more than six decimals, and a micro-dollar is the smallest amount kept", s)
	}
	m, err := money.ParseMicros(s)
	if err != nil {
		return 0, fmt.Errorf("EffectiveCost %q is too large an amount to hold", s)
	}
	return m, nil
}

// unmark takes off the apostrophes the gateway puts in a text cell so that a
// spreadsheet reads it as text: one at the start, and one after each character
// a spreadsheet may split the cell at. The gateway adds one wherever the value
// had one of its own in such a place, so dropping one there gives back exactly
// the value (tokenfuse crates/gateway/src/focusexport.rs, text_cell).
func unmark(cell string) string {
	if !strings.Contains(cell, "'") {
		return cell
	}
	var b strings.Builder
	b.Grow(len(cell))
	starts := true
	for i := 0; i < len(cell); i++ {
		c := cell[i]
		if starts && c == '\'' {
			starts = false
			continue
		}
		b.WriteByte(c)
		starts = c == ';' || c == '|' || c == '\t' || c == '\r' || c == '\n'
	}
	return b.String()
}

// text15 is a text cell as the default export's reader gets the same value:
// without the marks, and with a line break inside it as encoding/csv gives one,
// which a mark standing in it kept apart.
func text15(cell string) string { return strings.ReplaceAll(unmark(cell), "\r\n", "\n") }

// call15 is one call being put together from its rows.
type call15 struct {
	row         int // of its first row, which names the call
	parts, next int
	first       []string
	once        map[string]string
	seen        [kinds]bool
	tokens      [kinds]int64
	cost        [kinds]money.Micros
	total       money.Micros
	below       bool // some row is under zero
	above       bool // some row is over zero
}

// readFocus15 reads the rows of a 1.5 file. An error refuses the file: the
// caller rolls back what it wrote.
func readFocus15(cr *csv.Reader, name string, header []string, col map[string]int, sum *focusSummary, ins *callWriter) error {
	if err := checkHeader15(header, col); err != nil {
		return err
	}
	sum.generation = generation15
	sum.Files15 = 1
	var c *call15
	rowNo := 0
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("after row %d: %w", rowNo, err)
		}
		rowNo++
		sum.Rows15++
		if len(rec) != len(header) {
			return fmt.Errorf("row %d: %d field(s), header has %d", rowNo, len(rec), len(header))
		}
		if c, err = c.add(rec, col, rowNo); err != nil {
			return fmt.Errorf("row %d: %w", rowNo, err)
		}
		if c.next <= c.parts {
			continue
		}
		sum.Calls15++
		if err := c.finish(name, col, sum, ins); err != nil {
			return err
		}
		c = nil
	}
	if c != nil {
		return fmt.Errorf("the file ends inside a call: row %d is part %d of %d", rowNo, c.next-1, c.parts)
	}
	return nil
}

// add takes the next row, which begins a call when there is none open.
func (c *call15) add(rec []string, col map[string]int, rowNo int) (*call15, error) {
	at := func(n string) string { return rec[col[n]] }
	if v := at("x_cost_source"); v != CostSourceLedger {
		return nil, fmt.Errorf("x_cost_source %q: this reader knows only %q, an amount from the gateway's own ledger",
			v, CostSourceLedger)
	}
	if v := at("BilledCost"); v != "0" {
		return nil, fmt.Errorf("BilledCost %q is not 0: the gateway invoices nobody, and an amount there belongs to "+
			"another shape of file", v)
	}
	if v := at("BillingCurrency"); v != "USD" {
		return nil, fmt.Errorf("currency %q, this reader is USD only", v)
	}
	if v := at("ChargeCategory"); v != "Usage" {
		return nil, fmt.Errorf("ChargeCategory %q: the gateway's file holds only Usage", v)
	}
	if v := at("ChargeClass"); v != "" {
		return nil, fmt.Errorf("ChargeClass %q: the gateway's file holds no corrections", v)
	}
	for _, n := range []string{"x_blocked", "x_cost_only"} {
		if v := at(n); v != "true" && v != "false" {
			return nil, fmt.Errorf("%s %q is neither true nor false", n, v)
		}
	}

	part, err := strconv.Atoi(at("x_call_part"))
	if err != nil || part < 1 {
		return nil, fmt.Errorf("x_call_part %q is not a whole number from 1", at("x_call_part"))
	}
	parts, err := strconv.Atoi(at("x_call_parts"))
	if err != nil || parts < 1 || parts > int(output-inputUnknown) {
		return nil, fmt.Errorf("x_call_parts %q is not a number of rows a call can have", at("x_call_parts"))
	}
	if c == nil {
		if part != 1 {
			return nil, fmt.Errorf("x_call_part %d of %d where a call begins: a row of it is missing, or stands twice",
				part, parts)
		}
		c = &call15{row: rowNo, parts: parts, next: 1, first: slices.Clone(rec), once: map[string]string{}}
	} else if part != c.next || parts != c.parts {
		return nil, fmt.Errorf("x_call_part %d of %d where %d of %d comes next: a row of the call is missing, or stands "+
			"twice", part, parts, c.next, c.parts)
	}
	for _, f := range fromCall {
		if i := col[f[1]]; rec[i] != c.first[i] {
			return nil, fmt.Errorf("%s is not that of row %d, and the two are rows of one call", f[1], c.row)
		}
	}
	for _, n := range onOneRow {
		if v := at(n); v != "" {
			if c.once[n] != "" {
				return nil, fmt.Errorf("%s is on two rows of one call, and which one counts cannot be told", n)
			}
			c.once[n] = v
		}
	}

	if (at("SkuPriceDetails") == "") != (at("ConsumedQuantity") == "") || (at("ConsumedUnit") == "") != (at("ConsumedQuantity") == "") {
		return nil, errors.New("SkuPriceDetails and ConsumedQuantity with its unit are neither all given nor all empty")
	}
	k, err := kindOf(at("SkuPriceDetails"))
	if err != nil {
		return nil, err
	}
	if c.seen[k] {
		return nil, fmt.Errorf("a second row of %s in one call", kindNames[k])
	}
	c.seen[k] = true
	cost, err := parseAmount15(at("EffectiveCost"))
	if err != nil {
		return nil, err
	}
	var n int64
	if k == noKind {
		if parts != 1 {
			return nil, errors.New("a row with no quantity beside others of one call")
		}
	} else {
		if v := at("ConsumedUnit"); v != "Tokens" {
			return nil, fmt.Errorf("ConsumedUnit %q: this reader counts Tokens", v)
		}
		if n, err = strconv.ParseInt(at("ConsumedQuantity"), 10, 64); err != nil || n < 0 {
			return nil, fmt.Errorf("ConsumedQuantity %q is not a whole number from 0", at("ConsumedQuantity"))
		}
		if at("x_cost_only") == "true" {
			return nil, errors.New("x_cost_only is true and the row counts tokens, which are those of a call")
		}
		// No tokens is said one way, of a call that was never sent.
		if n == 0 && (parts != 1 || k != inputUncached) {
			return nil, fmt.Errorf("ConsumedQuantity 0 of %s: a kind the call did not use has no row", kindNames[k])
		}
		if n == 0 && cost != 0 {
			return nil, fmt.Errorf("no tokens and a cost, EffectiveCost %q", at("EffectiveCost"))
		}
	}
	c.below, c.above = c.below || cost < 0, c.above || cost > 0
	if c.below && c.above {
		return nil, errors.New("a call with an amount below zero and one above: the gateway parts one amount, so all " +
			"its rows have the same sign")
	}
	total, ok := c.total.Plus(cost)
	if !ok {
		return nil, errors.New("the call's cost is too large an amount to hold")
	}
	c.total, c.tokens[k], c.cost[k] = total, n, cost
	c.next++
	return c, nil
}

// finish hands the whole call to the default export's parser and keeps it, or
// names why it is refused.
func (c *call15) finish(name string, col map[string]int, sum *focusSummary, ins *callWriter) error {
	in, ok := money.Micros(c.tokens[inputUncached]).Plus(money.Micros(c.tokens[inputUnknown]))
	written, ok2 := money.Micros(c.tokens[inputWrite5m]).Plus(money.Micros(c.tokens[inputWrite1h]))
	if !ok || !ok2 {
		return fmt.Errorf("row %d: more tokens than can be counted", c.row)
	}
	if c.seen[inputUnknown] && (c.seen[inputUncached] || c.seen[inputRead] || written > 0) {
		return fmt.Errorf("row %d: input of unknown cache state in a call that says what was cached", c.row)
	}
	rec := make([]string, len(joined))
	set := func(n, v string) { rec[joined[n]] = v }
	value := func(n, cell string) string {
		if numbers15[n] {
			return cell
		}
		return text15(cell)
	}
	for _, f := range fromCall {
		set(f[0], value(f[1], c.first[col[f[1]]]))
	}
	for _, n := range onOneRow {
		set(n, value(n, c.once[n]))
	}
	set("BilledCost", c.total.Exact())
	set("x_tokens_in", strconv.FormatInt(int64(in), 10))
	set("x_tokens_out", strconv.FormatInt(c.tokens[output], 10))
	// Whether anything was cached is known when the input says it, and of a call
	// that took tokens: a kind with no row was then 0. An output alone does not
	// say, and neither does a call that was never sent.
	cached := c.seen[inputRead] || written > 0 || c.tokens[inputUncached] > 0
	if cached {
		set("x_cache_read_tokens", strconv.FormatInt(c.tokens[inputRead], 10))
		set("x_cache_write_tokens", strconv.FormatInt(int64(written), 10))
		set("x_cache_write_1h_tokens", strconv.FormatInt(c.tokens[inputWrite1h], 10))
	}

	row, err := parseFocusRow(rec, joined)
	var unfiled errUnfiledRefusal
	if errors.As(err, &unfiled) {
		sum.unfiled(unfiled.reason, callID(rec, joined))
		return nil
	}
	if err != nil {
		sum.refuse(fmt.Sprintf("%s row %d: %s", name, c.row, in15.Replace(err.Error())), refusedCost(rec, joined),
			callID(rec, joined))
		return nil
	}
	source := CostSourceLedger
	row.CostSource = &source
	if !c.seen[noKind] {
		at := func(m money.Micros) *int64 { n := int64(m); return &n }
		// The kinds are parts of one total that fits, all of one sign.
		row.InMicros, row.OutMicros = at(c.cost[inputUncached]+c.cost[inputUnknown]), at(c.cost[output])
		if cached {
			row.CacheReadMicros = at(c.cost[inputRead])
			row.CacheWriteMicros = at(c.cost[inputWrite5m] + c.cost[inputWrite1h])
			row.CacheWrite1hMicros = at(c.cost[inputWrite1h])
		}
	}
	sum.accept(row)
	return ins.write(c.row, row)
}
