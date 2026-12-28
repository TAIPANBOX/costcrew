package manifest_test

// CLAUDE.md is the index of the invariants, docs/invariants holds their text
// (invariant 118). Three things break that quietly: a file no list names, a
// title that says something else than its file, and the next long rule written
// straight into CLAUDE.md, which every session then reads whole.

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// claudeMDCeiling is how large CLAUDE.md may grow. Raising it is a decision.
const claudeMDCeiling = 40000

var (
	invariantFile     = regexp.MustCompile(`^(\d+)\.md$`)
	invariantOpening  = regexp.MustCompile(`(?s)^(\d+)\. \*\*(.+?)\*\*`)
	invariantEntry    = regexp.MustCompile(`^- (\d+) (.+)$`)
	invariantCitation = regexp.MustCompile(`([A-Za-z0-9-]+ )?CLAUDE\.md(?:'s)?,? (?:hard )?invariants? (\d+)`)
)

func TestTheInvariantsAreIndexed(t *testing.T) {
	r := root(t)

	// The texts.
	entries, err := os.ReadDir(filepath.Join(r, "docs", "invariants"))
	if err != nil {
		t.Fatalf("docs/invariants: %v; with no texts this gate measured nothing", err)
	}
	texts := map[int]string{}
	for _, e := range entries {
		m := invariantFile.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		raw, err := os.ReadFile(filepath.Join(r, "docs", "invariants", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		o := invariantOpening.FindSubmatch(raw)
		if o == nil || string(o[1]) != m[1] {
			t.Errorf("docs/invariants/%s does not open with `%d. **title**`", e.Name(), n)
			continue
		}
		texts[n] = strings.Join(strings.Fields(string(o[2])), " ")
	}

	// The list.
	raw, err := os.ReadFile(filepath.Join(r, "CLAUDE.md"))
	if err != nil {
		t.Fatalf("CLAUDE.md: %v", err)
	}
	if len(raw) > claudeMDCeiling {
		t.Errorf("CLAUDE.md is %d bytes, over its ceiling of %d: a rule's text belongs in docs/invariants", len(raw), claudeMDCeiling)
	}
	_, list, found := strings.Cut(string(raw), "\n## Invariants\n")
	if !found {
		t.Fatal("CLAUDE.md has no `## Invariants` section, so this gate measured nothing")
	}
	list, _, _ = strings.Cut(list, "\n## ")
	listed, area := map[int]bool{}, ""
	for _, line := range strings.Split(list, "\n") {
		if strings.HasPrefix(line, "### ") {
			area = line
		}
		m := invariantEntry.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		title, ok := texts[n]
		switch {
		case listed[n]:
			t.Errorf("CLAUDE.md lists invariant %d twice", n)
		case !ok:
			t.Errorf("CLAUDE.md lists invariant %d and docs/invariants/%d.md does not hold it", n, n)
		case title != m[2]:
			t.Errorf("invariant %d has two titles: CLAUDE.md says %q, its file %q", n, m[2], title)
		}
		if area == "" {
			t.Errorf("invariant %d is listed under no area", n)
		}
		listed[n] = true
	}
	if len(listed) == 0 {
		t.Fatal("CLAUDE.md lists no invariant, so this gate measured nothing")
	}
	for n := range texts {
		if !listed[n] {
			t.Errorf("docs/invariants/%d.md is named by no line of CLAUDE.md: a rule nobody is told to open", n)
		}
	}

	// The citations. One of another repository's CLAUDE.md is that repository's.
	ls := exec.Command("git", "ls-files", "-z")
	ls.Dir = r
	names, err := ls.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	cited := 0
	for _, name := range strings.Split(strings.TrimRight(string(names), "\x00"), "\x00") {
		content, err := os.ReadFile(filepath.Join(r, name))
		if err != nil || bytes.IndexByte(content, 0) >= 0 {
			continue
		}
		for _, m := range invariantCitation.FindAllStringSubmatch(string(content), -1) {
			if strings.TrimSpace(m[1]) == "estate-gates" {
				continue
			}
			cited++
			if n, _ := strconv.Atoi(m[2]); texts[n] == "" {
				t.Errorf("%s cites CLAUDE.md for invariant %s and there is none", name, m[2])
			}
		}
	}
	if cited == 0 {
		t.Error("no tracked file cites an invariant, so the citations were not measured")
	}
	t.Logf("%d invariants, %d citations, %d bytes to spare", len(texts), cited, claudeMDCeiling-len(raw))
}
