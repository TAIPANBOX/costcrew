// Package plainname is the one rule for a name this console prints after
// reading it from somewhere it does not control (invariant 87).
//
// A customer unit's name arrives in a file a gateway wrote (x_unit), becomes
// charges.team, and is then listed and linked on /chargeback and /allocation,
// carried into a CSV a spreadsheet opens and named in a statement a team
// reads. Two places judge it: the FOCUS reader, before the row is kept, and
// crew.ParseUnitTarget, before a rule for the unit can be stamped. Each used to
// carry its own copy of this check, and two copies of a rule is how a reader
// comes to accept a name the rule then refuses. Both call Check.
package plainname

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// UnitMaxBytes bounds a unit name. A gateway's unit is a short slug; the bound
// is generous and exists so a hostile file cannot make a name that fills a
// statement.
const UnitMaxBytes = 128

// Check says what is wrong with s as a printed name, or "" when nothing is:
// at most max bytes, valid text, no control, format (zero-width, text
// direction) or line-separating character, and not beginning with a character
// a spreadsheet reads as a formula. label begins every reason, so each caller
// names the field the way its own page does.
//
// Whether an empty or padded name is allowed is the caller's to decide before
// calling: a FOCUS row with no unit is a row nobody attributed, and a rule for
// a unit must name one.
//
// It is the rule for a value read IN. A formula after a separator inside the
// name is not refused here, because refusing it would leave the row's money
// out; where the name goes OUT into a file a spreadsheet opens, MarkFormulas
// marks it or CheckCell finds it.
func Check(label, s string, max int) string {
	if len(s) > max {
		return fmt.Sprintf("%s is %d bytes, over the %d byte limit", label, len(s), max)
	}
	if !utf8.ValidString(s) {
		return fmt.Sprintf("%s is not valid text", label)
	}
	for _, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) ||
			unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) {
			return fmt.Sprintf("%s %q carries a control, format or separator character", label, s)
		}
	}
	if s != "" && strings.ContainsRune("=+-@", rune(s[0])) {
		return fmt.Sprintf("%s %q begins with %q, which a spreadsheet opens as a formula", label, s, s[:1])
	}
	return ""
}

// CheckCell is Check for a value written unaltered into a CSV cell: what Check
// refuses, and anything MarkFormulas would have to mark.
func CheckCell(label, s string, max int) string {
	if reason := Check(label, s, max); reason != "" {
		return reason
	}
	if MarkFormulas(s) != s {
		return fmt.Sprintf("%s %q holds a part a spreadsheet would open as a formula", label, s)
	}
	return ""
}

// MarkFormulas puts an apostrophe, the mark that makes a cell text, wherever a
// spreadsheet could begin to read s as a formula: at the start, and after each
// character it may split a cell at when it does not split at commas (; | tab,
// a line break). The rest of the value is kept byte for byte.
//
// At the start the mark goes first, before any blank, and a tab or a line break
// that opens the cell counts as a formula (OWASP). After a separator it goes
// right before the character the formula begins with: a line break or a tab
// inside a text is only text, and two in a row are an empty line.
//
// A "- " or "+ " after a line break is left alone. It is a list, which people
// write in a reason, and marking it shows an apostrophe on every item. A cell
// with a line break in it is always written in quotes, so a spreadsheet reads
// it as one cell and starts nothing at the break. Only a reader that ignores
// the quotes begins a cell there, so the exception holds for a line that could
// do nothing even then: none of ( | ! = @ in it, which a call, a DDE link, a
// reference to another sheet and a formula inside a formula need. A list item
// with brackets in it therefore gets an apostrophe, and that is the accepted
// price. After ; or | there is no such exception:
// a cell with only those is written without quotes, and a spreadsheet that
// splits there does begin a new cell.
func MarkFormulas(s string) string {
	var b strings.Builder
	from := 0
	mark := func(at int) {
		b.WriteString(s[from:at])
		b.WriteByte('\'')
		from = at
	}
	for i := 0; i < len(s); i++ {
		switch {
		case i == 0:
			if isSeparator(s[0]) && s[0] != ';' && s[0] != '|' || opensAt(s, 0) >= 0 {
				mark(0)
			}
		case isSeparator(s[i-1]):
			at := opensAt(s, i)
			if at < 0 {
				continue
			}
			broken := s[i-1] == '\n' || s[i-1] == '\r'
			if broken && isListItem(s[at:]) {
				continue
			}
			mark(at)
		}
	}
	if from == 0 && b.Len() == 0 {
		return s
	}
	b.WriteString(s[from:])
	return b.String()
}

// isListItem is whether s begins with a line of a list, "- " or "+ " and then
// text that is no formula even to a program that reads the line as a cell.
func isListItem(s string) bool {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	return (strings.HasPrefix(s, "- ") || strings.HasPrefix(s, "+ ")) && !strings.ContainsAny(s, "(|!=@\uff1d\uff20")
}

func isSeparator(c byte) bool { return strings.IndexByte(";|\t\r\n", c) >= 0 }

// opensAt is where in s, read from i, a formula begins: the first character
// that is seen, when it is one a formula begins with, the full-width forms
// included; or -1. Blanks, invisible characters and a double quote are looked
// past, because what a program strips differs, but not a separator, which
// begins a part of its own.
func opensAt(s string, i int) int {
	for i < len(s) && !isSeparator(s[i]) {
		r, n := utf8.DecodeRuneInString(s[i:])
		if r != '"' && !unicode.IsSpace(r) && !unicode.IsControl(r) && !unicode.Is(unicode.Cf, r) {
			if strings.ContainsRune("=+-@\uff1d\uff0b\uff0d\uff20", r) {
				return i
			}
			return -1
		}
		i += n
	}
	return -1
}
