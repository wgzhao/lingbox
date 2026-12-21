package shell

import (
	"strings"
	"testing"
)

func TestSubcommandAliasesUnique(t *testing.T) {
	seenName := make(map[string]bool)
	seenCmd := make(map[string]bool)
	for _, a := range SubcommandAliases {
		if a.Name == "" || a.Command == "" {
			t.Fatalf("empty alias entry: %+v", a)
		}
		if a.Name == "lb" {
			t.Fatalf("subcommand alias must not shadow root alias lb: %+v", a)
		}
		if seenName[a.Name] {
			t.Fatalf("duplicate alias name %q", a.Name)
		}
		if seenCmd[a.Command] {
			t.Fatalf("duplicate subcommand %q", a.Command)
		}
		seenName[a.Name] = true
		seenCmd[a.Command] = true
	}
}

func TestBlockIncludesAliasesByDefault(t *testing.T) {
	for _, sh := range Supported {
		block, err := Block(sh, "\n")
		if err != nil {
			t.Fatalf("Block(%s): %v", sh, err)
		}
		if !strings.Contains(block, StartMarker) || !strings.Contains(block, EndMarker) {
			t.Fatalf("Block(%s) missing markers", sh)
		}
		for _, a := range SubcommandAliases {
			want := "alias " + a.Name + "='lingbox " + a.Command + "'"
			if sh == Fish {
				want = "alias " + a.Name + " 'lingbox " + a.Command + "'"
			}
			if !strings.Contains(block, want) {
				t.Errorf("Block(%s) missing %q", sh, want)
			}
		}
	}
}

func TestBlockWithoutAliases(t *testing.T) {
	block, err := BlockWithOptions(Bash, "\n", false)
	if err != nil {
		t.Fatalf("BlockWithOptions: %v", err)
	}
	if !strings.Contains(block, "alias lb='lingbox'") {
		t.Fatal("expected root lb alias")
	}
	if strings.Contains(block, "alias lbcp=") {
		t.Fatal("did not expect subcommand aliases when includeAliases=false")
	}
}

func TestInstallAndUninstallIdempotent(t *testing.T) {
	dir := t.TempDir()
	rc := dir + "/.zshrc"
	env := func(k string) string {
		switch k {
		case "HOME":
			return dir
		case "SHELL":
			return "/bin/zsh"
		default:
			return ""
		}
	}

	res1, err := Install(Options{RC: rc, Env: env})
	if err != nil || !res1.Created || !res1.Changed {
		t.Fatalf("first install: res=%+v err=%v", res1, err)
	}

	res2, err := Install(Options{RC: rc, Env: env})
	if err != nil || res2.Changed {
		t.Fatalf("second install should be no-op: res=%+v err=%v", res2, err)
	}

	res3, err := Install(Options{RC: rc, NoAliases: true, Env: env})
	if err != nil || !res3.Changed {
		t.Fatalf("switching to NoAliases should update block: res=%+v err=%v", res3, err)
	}

	res4, err := Uninstall(Options{RC: rc, Env: env})
	if err != nil || !res4.Changed {
		t.Fatalf("uninstall should remove block: res=%+v err=%v", res4, err)
	}
}
