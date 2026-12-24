package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/wgzhao/lingbox/internal/logview"
	"golang.org/x/term"
)

var logviewCmd = &cobra.Command{
	Use:     "logview [file]",
	Aliases: []string{"logfmt", "log"},
	Short:   "Pretty-print, filter, and summarize JSON/logfmt logs",
	Long: `Read JSON or logfmt log lines from stdin or a file, colorize log levels
and timestamps, filter by severity or fields, or summarize log statistics
(level counts, HTTP status codes, and top error messages).

Plain unstructured lines are passed through unchanged (with terminal escape
and Unicode bidi control characters sanitized unless --raw is specified).
In default --format auto mode, logfmt auto-detection requires at least one
standard log key (time/level/msg); pass --format logfmt to parse lines with
only custom key=value pairs.`,
	Example: `  kubectl logs -f deploy/api | lingbox logview
  tail -f app.log | lingbox logview --level warn
  lingbox logview app.log -f service=orders -f env!=dev
  lingbox logview app.log --stats
  lingbox logview app.log --stats --json`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		formatFlag, _ := cmd.Flags().GetString("format")
		levelStr, _ := cmd.Flags().GetString("level")
		fieldsRaw, _ := cmd.Flags().GetStringArray("field")
		grepStr, _ := cmd.Flags().GetString("grep")
		statsMode, _ := cmd.Flags().GetBool("stats")
		rawMode, _ := cmd.Flags().GetBool("raw")
		noColor, _ := cmd.Flags().GetBool("no-color")
		asJSON, _ := cmd.Flags().GetBool("json")

		format, err := logview.ParseFormat(formatFlag)
		if err != nil {
			reportLogviewError(cmd, asJSON, err)
			return
		}
		minLevel, err := logview.ParseLevel(levelStr)
		if err != nil {
			reportLogviewError(cmd, asJSON, err)
			return
		}

		filters := make([]logview.FieldFilter, 0, len(fieldsRaw))
		for _, spec := range fieldsRaw {
			f, err := logview.ParseFieldFilter(spec)
			if err != nil {
				reportLogviewError(cmd, asJSON, err)
				return
			}
			filters = append(filters, f)
		}

		var r io.Reader
		if len(args) == 1 {
			f, err := os.Open(args[0])
			if err != nil {
				reportLogviewError(cmd, asJSON, err)
				return
			}
			defer f.Close()
			r = f
		} else {
			stat, _ := os.Stdin.Stat()
			if (stat.Mode() & os.ModeCharDevice) != 0 {
				reportLogviewError(cmd, asJSON, fmt.Errorf("no input provided; pipe logs to stdin or pass a file path"))
				return
			}
			r = os.Stdin
		}

		useColor := !noColor && !asJSON && os.Getenv("NO_COLOR") == "" && term.IsTerminal(int(os.Stdout.Fd()))
		stats, err := logview.Process(r, cmd.OutOrStdout(), logview.Options{
			Format:   format,
			MinLevel: minLevel,
			Fields:   filters,
			Grep:     grepStr,
			Color:    useColor,
			Stats:    statsMode,
			Raw:      rawMode,
			JSONOut:  asJSON && !statsMode,
		})
		if err != nil {
			reportLogviewError(cmd, asJSON, err)
			return
		}

		if statsMode {
			text := logview.RenderStats(stats)
			if asJSON {
				_ = writeResult(cmd.OutOrStdout(), "logview", text, text, stats)
				return
			}
			fmt.Fprintln(cmd.OutOrStdout(), text)
		}
	},
}

func reportLogviewError(cmd *cobra.Command, asJSON bool, err error) {
	if asJSON {
		_ = writeErrorResult(cmd.OutOrStdout(), "logview", err)
		return
	}
	fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
	os.Exit(1)
}

func init() {
	logviewCmd.Flags().String("format", "auto", "Input log format: auto, json, or logfmt")
	logviewCmd.Flags().StringP("level", "l", "", "Minimum log level: trace, debug, info, warn, error, fatal")
	logviewCmd.Flags().StringArrayP("field", "f", nil, "Filter by field (key=value or key!=value, repeatable)")
	logviewCmd.Flags().StringP("grep", "g", "", "Case-insensitive substring filter on raw log lines")
	logviewCmd.Flags().Bool("stats", false, "Print log level, HTTP status, and top error statistics instead of lines")
	logviewCmd.Flags().Bool("raw", false, "Output matching raw lines unchanged (for piping)")
	logviewCmd.Flags().Bool("no-color", false, "Disable ANSI colors")
	logviewCmd.Flags().Bool("json", false, "Output JSONL records (or JSON envelope with --stats)")
	rootCmd.AddCommand(logviewCmd)
}
