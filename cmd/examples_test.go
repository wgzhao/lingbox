package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestHelpExamples(t *testing.T) {
	normalizeHelpLayout(rootCmd)
	for _, cmd := range []*cobra.Command{base64Cmd, bcryptCmd, colorCmd, dateAddCmd, dateDiffCmd, unicodeCmd, urlCmd} {
		for _, line := range strings.Split(cmd.Example, "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), cmd.CommandPath()+" ") {
				t.Errorf("unexpected example for %s: %q", cmd.CommandPath(), line)
			}
		}
	}
}

func TestDateAddExamples(t *testing.T) {
	normalizeHelpLayout(rootCmd)
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	defer rootCmd.SetOut(nil)
	defer rootCmd.SetErr(nil)
	defer rootCmd.SetArgs(nil)

	for _, tc := range []struct{ args, want string }{
		{"--help", "lingbox date add 2026-01-01 -- -30"},
		{"-h", "Examples:"},
		{"2026-01-01 -- -30", "2025-12-02"},
		{"2026-01-01 -30", "2025-12-02"},
		{"2026-01-01 10", "2026-01-11"},
	} {
		out.Reset()
		rootCmd.SetArgs(strings.Fields("date add " + tc.args))
		if err := rootCmd.Execute(); err != nil {
			t.Errorf("date add %s: %v", tc.args, err)
		} else if !strings.Contains(out.String(), tc.want) {
			t.Errorf("date add %s: got %q, want %q", tc.args, out.String(), tc.want)
		}
	}
}
