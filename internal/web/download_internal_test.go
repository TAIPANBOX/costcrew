package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The boundaries of the CSV rule, cell by cell: what is neutralised in a text
// column, what is left alone in a number column, and that the rule never
// touches a value that does not start a formula.
func TestCSVCellNeutralisesByColumnKind(t *testing.T) {
	cases := []struct {
		kind     csvKind
		in, want string
	}{
		// OWASP's six openers, in a text column.
		{csvText, "=1+1", "'=1+1"},
		{csvText, "+1", "'+1"},
		{csvText, "-1", "'-1"},
		{csvText, "@SUM(A1)", "'@SUM(A1)"},
		{csvText, "\tx", "'\tx"},
		{csvText, "\rx", "'\rx"},
		// Text that merely contains one later is not a formula.
		{csvText, "a=b", "a=b"},
		{csvText, "ml-platform", "ml-platform"},
		{csvText, "", ""},
		// A blank, an invisible character or a quote before the formula is
		// looked past: what a spreadsheet strips on import differs.
		{csvText, " =1", "' =1"},
		{csvText, "\u200b=1", "'\u200b=1"},
		{csvText, "\ufeff@x", "'\ufeff@x"},
		{csvText, `"=1`, `'"=1`},
		{csvText, " x=1", " x=1"},
		{csvText, "\u200b", "\u200b"},
		// The full-width forms are read as the plain ones.
		{csvText, "\uff1d1", "'\uff1d1"},
		{csvText, "\nx", "'\nx"},
		// So is a formula that begins where a spreadsheet splits a cell at
		// something other than a comma.
		{csvText, "a;=1", "a;'=1"},
		{csvText, "a|-1", "a|'-1"},
		{csvText, "a\t+1", "a\t'+1"},
		{csvText, "a\n@x", "a\n'@x"},
		// After a separator the mark stands before the formula, not before the
		// blanks or the rest of the line break.
		{csvText, "a; =1", "a; '=1"},
		{csvText, "a\r\n=1", "a\r\n'=1"},
		{csvText, "a\n\n-1", "a\n\n'-1"},
		{csvText, "\r\n=1", "'\r\n'=1"},
		// Text of several lines is text: a line break or a tab inside opens
		// nothing, and neither does an empty line.
		{csvText, "Line one\r\nLine two", "Line one\r\nLine two"},
		{csvText, "one\n\ntwo\n", "one\n\ntwo\n"},
		{csvText, "a\tb", "a\tb"},
		{csvText, "a;\tb", "a;\tb"},
		// A list in a reason stays a list. After a line break only; at the
		// start of the cell, and after ; | and a tab, the cell itself begins.
		{csvText, "why:\r\n- one\r\n  - two\n+ three", "why:\r\n- one\r\n  - two\n+ three"},
		{csvText, "why:\n-1+2", "why:\n'-1+2"},
		{csvText, "why:\n= 1", "why:\n'= 1"},
		// A line with anything in it a formula needs to do something is marked,
		// list or not; the condition ends with the line.
		{csvText, "why:\n- item one", "why:\n- item one"},
		{csvText, "why:\r\n- cmd|'/c calc'!A1", "why:\r\n'- cmd|'/c calc'!A1"},
		{csvText, "why:\n- HYPERLINK(\"x\")", "why:\n'- HYPERLINK(\"x\")"},
		{csvText, "why:\n+ SUM(1)", "why:\n'+ SUM(1)"},
		{csvText, "why:\n- Sheet1!A1", "why:\n'- Sheet1!A1"},
		{csvText, "why:\n- a=1", "why:\n'- a=1"},
		{csvText, "why:\n- ask @team", "why:\n'- ask @team"},
		{csvText, "why:\n- a|b", "why:\n'- a|b"},
		{csvText, "why:\n- one\r\nsee (two)", "why:\n- one\r\nsee (two)"},
		{csvText, "- one", "'- one"},
		{csvText, "a;- one", "a;'- one"},
		{csvText, "a;b|c", "a;b|c"},
		{csvText, "a\xff;b", "a\xff;b"},
		// Every character of a unit's own name stays.
		{csvText, "команда;платформа", "команда;платформа"},
		{csvNumber, "1;=1", "1;'=1"},
		// A number column keeps a plain number, the negative ones included.
		{csvNumber, "-1234.56", "-1234.56"},
		{csvNumber, "-0.01", "-0.01"},
		{csvNumber, "0", "0"},
		{csvNumber, "-7", "-7"},
		{csvNumber, "", ""},
		// ...and anything else in it gets the text rule.
		{csvNumber, "-1+1", "'-1+1"},
		{csvNumber, "=1", "'=1"},
		{csvNumber, "-", "'-"},
		{csvNumber, "-1.", "'-1."},
		{csvNumber, "+5", "'+5"},
		{csvNumber, "@1", "'@1"},
	}
	for _, c := range cases {
		if got := csvCell(c.kind, c.in); got != c.want {
			t.Errorf("csvCell(%v, %q) = %q, want %q", c.kind, c.in, got, c.want)
		}
	}
}

func TestMDTextKeepsAValueReadableAndInert(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Amazon EC2", "Amazon EC2"},
		{"a|b", `a\|b`},
		{"line\nbreak\r\nend", "line break  end"},
		{"sep\u2028para\u2029", "sep para "},
		{"<script>alert(1)</script>", "&lt;script&gt;alert\\(1\\)&lt;/script&gt;"},
		{"R&D", "R&amp;D"},
		{"[x](javascript:alert(1))", `\[x\]\(javascript:alert\(1\)\)`},
		{"![img](http://x)", `\!\[img\]\(http://x\)`},
		{"*bold* _it_ `code` ~s~ #h", `\*bold\* \_it\_ \` + "`" + `code\` + "`" + ` \~s\~ \#h`},
		{`back\slash`, `back\\slash`},
		{"zero\u200bwidth\u202eflip", "zerowidthflip"},
		{"\x00nul\x1b[31m", "nul\\[31m"},
		{"Київ-東京", "Київ-東京"},
		{"", ""},
	}
	for _, c := range cases {
		if got := mdText(c.in); got != c.want {
			t.Errorf("mdText(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// One place names a download. A second, concatenated Content-Disposition
// anywhere in this package is the defect this file exists to stop, so the
// literal header name may appear in exactly one non-test file, the helper's.
func TestEveryDownloadIsNamedThroughOneHelper(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var where []string
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(b), `"Content-Disposition"`); n > 0 {
			where = append(where, f+" x"+string(rune('0'+n)))
		}
	}
	if len(where) != 1 || where[0] != "download.go x1" {
		t.Errorf("the Content-Disposition header is set in %v; want only download.go, "+
			"once, inside setDisposition", where)
	}
}
