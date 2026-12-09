package connectors

// Invariant 115: the Bedrock door is a third gateway with its own trace and
// its own export (the gateway-bedrock folder), and every row read from that
// folder is named as the Bedrock door's, exactly as invariant 102 names the
// OpenAI-wire door's.

import (
	"strings"
	"testing"
)

func TestTheBedrockDoorsFolderIsReadAsTheBedrockDoors(t *testing.T) {
	st := openFocusStore(t)
	db := st.DB()
	main := copyIntoDir(t, "testdata/tokenfuse-focus-runs-2026-10-14.csv")
	openai := copyIntoDir(t, "testdata/tokenfuse-focus-openai-door-2026-10-14.csv")
	bedrock := copyIntoDir(t, "testdata/tokenfuse-focus-bedrock-door-2026-12-10.csv")
	if err := Save(db, "tokenfuse-focus", map[string]string{
		"path": main, OpenAIPathInput: openai, BedrockPathInput: bedrock}); err != nil {
		t.Fatal(err)
	}
	msg, err := Import(db, "tokenfuse-focus", false, ImportOptions{})
	if err != nil {
		t.Fatalf("Import: %v (%s)", err, msg)
	}
	for door, want := range map[string]int{DoorMain: 15, DoorOpenAI: 3, DoorBedrock: 4} {
		if n := countWhere(t, db, `door=?`, door); n != want {
			t.Errorf("%d row(s) named as door %q, want %d", n, door, want)
		}
	}
	want := "By door: 15 rows through the main gateway, 3 through the OpenAI-wire door, 4 through the Bedrock door."
	if !strings.Contains(msg, want) {
		t.Errorf("the import's sentence does not count the rows by door, want %q:\n%s", want, msg)
	}
}

func TestTheBedrockDoorAloneBesideTheMainFolderIsNamed(t *testing.T) {
	st := openFocusStore(t)
	db := st.DB()
	main := copyIntoDir(t, "testdata/tokenfuse-focus-runs-2026-10-14.csv")
	bedrock := copyIntoDir(t, "testdata/tokenfuse-focus-bedrock-door-2026-12-10.csv")
	if err := Save(db, "tokenfuse-focus", map[string]string{"path": main, BedrockPathInput: bedrock}); err != nil {
		t.Fatal(err)
	}
	msg, err := Import(db, "tokenfuse-focus", false, ImportOptions{})
	if err != nil {
		t.Fatalf("Import: %v (%s)", err, msg)
	}
	if n := countWhere(t, db, `door=?`, DoorBedrock); n != 4 {
		t.Errorf("%d row(s) named as the Bedrock door's, want its folder's 4", n)
	}
	if want := "By door: 15 rows through the main gateway, 4 through the Bedrock door."; !strings.Contains(msg, want) {
		t.Errorf("want %q in:\n%s", want, msg)
	}
}

func TestTheBedrockFolderMayNotBeAnotherDoorsFolder(t *testing.T) {
	main := copyIntoDir(t, "testdata/tokenfuse-focus-runs-2026-10-14.csv")
	openai := copyIntoDir(t, "testdata/tokenfuse-focus-openai-door-2026-10-14.csv")
	for name, cfg := range map[string]map[string]string{
		"the main folder":        {"path": main, BedrockPathInput: main},
		"the OpenAI-wire folder": {"path": main, OpenAIPathInput: openai, BedrockPathInput: openai},
	} {
		t.Run(name, func(t *testing.T) {
			st := openFocusStore(t)
			db := st.DB()
			if err := Save(db, "tokenfuse-focus", cfg); err != nil {
				t.Fatal(err)
			}
			msg, err := Import(db, "tokenfuse-focus", false, ImportOptions{})
			if err == nil {
				t.Fatalf("one folder set as two doors was imported: %s", msg)
			}
			if !strings.Contains(err.Error(), "Bedrock door's folder") {
				t.Errorf("the refusal does not name the Bedrock door's folder: %v", err)
			}
			if n := countWhere(t, db, `1=1`); n != 0 {
				t.Errorf("%d row(s) imported although the folders were refused", n)
			}
		})
	}
}

func TestTheLauncherSetsTheBedrockDoorsFolder(t *testing.T) {
	main := t.TempDir()
	bedrock := t.TempDir()
	if _, err := CheckFocusInput(FocusInput{Bedrock: bedrock}); err == nil ||
		!strings.Contains(err.Error(), "-focus-dir-bedrock") {
		t.Errorf("a Bedrock folder with no main folder was accepted: %v", err)
	}
	if _, err := CheckFocusInput(FocusInput{Main: main, Bedrock: main}); err == nil ||
		!strings.Contains(err.Error(), "-focus-dir-bedrock is the same folder") {
		t.Errorf("one folder as the main and the Bedrock door was accepted: %v", err)
	}
	if _, err := CheckFocusInput(FocusInput{Main: main, Bedrock: main + "/missing"}); err == nil ||
		!strings.Contains(err.Error(), "-focus-dir-bedrock") {
		t.Errorf("a Bedrock folder that is not there was accepted: %v", err)
	}
	f, err := CheckFocusInput(FocusInput{Main: main, Bedrock: " " + bedrock + " "})
	if err != nil {
		t.Fatal(err)
	}
	st := openFocusStore(t)
	db := st.DB()
	if err := ApplyFocusInput(db, f); err != nil {
		t.Fatal(err)
	}
	c, err := Load(db, "tokenfuse-focus")
	if err != nil {
		t.Fatal(err)
	}
	if c.Config[BedrockPathInput] != bedrock {
		t.Errorf("the connector holds %q as the Bedrock door's folder, want %q", c.Config[BedrockPathInput], bedrock)
	}
}
