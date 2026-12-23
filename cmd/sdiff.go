package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/wgzhao/lingbox/internal/sdiff"
	"golang.org/x/term"
)

var sdiffCmd = &cobra.Command{
	Use:   "sdiff <file1> <file2>",
	Short: "Semantic diff for JSON, YAML, TOML, INI, and .env files",
	Long: `Compare two structured configuration files semantically, ignoring key
ordering, comments, and whitespace formatting. Supports JSON, YAML, TOML,
INI, and .env — and can even compare across formats (e.g. JSON vs YAML).

Exits with status 0 when semantically identical, or 1 when differences exist.`,
	Example: `  lingbox sdiff prod.yaml staging.yaml
  lingbox sdiff config.json config.yaml
  lingbox sdiff .env.example .env
  lingbox sdiff a.toml b.toml --json`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		formatFlag, _ := cmd.Flags().GetString("format")
		quiet, _ := cmd.Flags().GetBool("quiet")
		noColor, _ := cmd.Flags().GetBool("no-color")
		asJSON, _ := cmd.Flags().GetBool("json")

		dataA, err := os.ReadFile(args[0])
		if err != nil {
			reportSDiffError(cmd, asJSON, err)
			os.Exit(2)
			return
		}
		dataB, err := os.ReadFile(args[1])
		if err != nil {
			reportSDiffError(cmd, asJSON, err)
			os.Exit(2)
			return
		}

		fmtA := strings.ToLower(strings.TrimSpace(formatFlag))
		fmtB := fmtA
		if fmtA == "" {
			fmtA, err = sdiff.FormatFromPath(args[0])
			if err != nil {
				reportSDiffError(cmd, asJSON, err)
				os.Exit(2)
				return
			}
			fmtB, err = sdiff.FormatFromPath(args[1])
			if err != nil {
				reportSDiffError(cmd, asJSON, err)
				os.Exit(2)
				return
			}
		}

		changes, err := sdiff.DiffData(fmtA, dataA, fmtB, dataB)
		if err != nil {
			reportSDiffError(cmd, asJSON, err)
			os.Exit(2)
			return
		}

		useColor := !noColor && !asJSON && os.Getenv("NO_COLOR") == "" && term.IsTerminal(int(os.Stdout.Fd()))
		text := sdiff.Render(changes, useColor)

		if asJSON {
			extra := struct {
				Left      string         `json:"left"`
				Right     string         `json:"right"`
				Identical bool           `json:"identical"`
				Changes   []sdiff.Change `json:"changes"`
			}{args[0], args[1], len(changes) == 0, changes}
			_ = writeResult(cmd.OutOrStdout(), "sdiff", text, text, extra)
		} else if !quiet {
			fmt.Fprintln(cmd.OutOrStdout(), text)
		}

		if len(changes) > 0 {
			os.Exit(1)
		}
	},
}

func reportSDiffError(cmd *cobra.Command, asJSON bool, err error) {
	if asJSON {
		_ = writeErrorResult(cmd.OutOrStdout(), "sdiff", err)
		return
	}
	fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
}

func init() {
	sdiffCmd.Flags().StringP("format", "f", "", "Override format for both files: json, yaml, toml, ini, env")
	sdiffCmd.Flags().BoolP("quiet", "q", false, "Suppress output; report result via exit status only")
	sdiffCmd.Flags().Bool("no-color", false, "Disable ANSI colors")
	sdiffCmd.Flags().Bool("json", false, "Output a machine-readable JSON result envelope")
	rootCmd.AddCommand(sdiffCmd)
}
