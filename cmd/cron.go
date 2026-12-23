package cmd

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/wgzhao/lingbox/internal/cronx"
)

var cronCmd = &cobra.Command{
	Use:     "cron <expression>",
	Aliases: []string{"crontab", "schedule"},
	Short:   "Explain a cron expression and show its next runs",
	Long: `Parse a cron expression, explain every field, and list upcoming run times.

Accepts standard 5-field expressions, 6-field expressions with a leading
seconds field, 7-field Quartz expressions (with trailing year), and macros:
@yearly, @annually, @monthly, @weekly, @daily, @midnight, @hourly.
Month and weekday names (JAN-DEC, SUN-SAT) and Quartz day modifiers
(L, L-n, nW, dowL, dow#n) are supported.

Subcommands:
  overlap   Detect colliding trigger times across multiple cron expressions

Examples:
  lingbox cron '*/5 * * * *'
  lingbox cron '0 9 * * MON-FRI' -n 10
  lingbox cron '0 0 L * *' -n 3
  lingbox cron '0 10 ? * MON#3' -n 3
  lingbox cron '0 0 12 * * ? 2027'
  lingbox cron overlap '*/15 * * * *' '*/20 * * * *' --window 24h`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		count, _ := cmd.Flags().GetInt("count")
		fromRaw, _ := cmd.Flags().GetString("from")
		tzName, _ := cmd.Flags().GetString("tz")
		asJSON, _ := cmd.Flags().GetBool("json")

		if count <= 0 {
			reportCronError(cmd, asJSON, fmt.Errorf("--count must be positive"))
			return
		}

		loc := time.Local
		if tzName != "" {
			var err error
			loc, err = time.LoadLocation(tzName)
			if err != nil {
				reportCronError(cmd, asJSON, fmt.Errorf("unknown timezone %q: %w", tzName, err))
				return
			}
		}

		from := time.Now()
		if fromRaw != "" {
			parsed, err := parseCronFrom(fromRaw)
			if err != nil {
				reportCronError(cmd, asJSON, err)
				return
			}
			from = parsed
		}

		sched, err := cronx.Parse(args[0], loc)
		if err != nil {
			reportCronError(cmd, asJSON, err)
			return
		}
		runs, err := sched.Next(from, count)
		if err != nil {
			reportCronError(cmd, asJSON, err)
			return
		}

		times := make([]string, len(runs))
		for i, run := range runs {
			times[i] = run.Format(time.RFC3339)
		}

		mode := "5 fields (minute-level)"
		if sched.HasYear {
			mode = "7 fields (Quartz second-level + year)"
		} else if sched.Seconds {
			mode = "6 fields (second-level)"
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Expression  : %s\n", sched.Expr)
		fmt.Fprintf(&b, "Mode        : %s\n", mode)
		for _, line := range sched.Explain() {
			b.WriteString(line + "\n")
		}
		fmt.Fprintf(&b, "Next run    : %s\n", times[0])
		b.WriteString("Upcoming    :\n")
		for _, t := range times {
			b.WriteString("  " + t + "\n")
		}
		text := strings.TrimRight(b.String(), "\n")

		if asJSON {
			extra := struct {
				Expression string   `json:"expression"`
				Seconds    bool     `json:"seconds"`
				Fields     []string `json:"fields"`
				NextRuns   []string `json:"next_runs"`
			}{
				Expression: sched.Expr,
				Seconds:    sched.Seconds,
				Fields:     sched.Explain(),
				NextRuns:   times,
			}
			_ = writeResult(cmd.OutOrStdout(), "cron", text, times[0], extra)
			return
		}
		fmt.Fprintln(cmd.OutOrStdout(), text)
	},
}

func parseCronFrom(s string) (time.Time, error) {
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return time.Unix(n, 0), nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("invalid --from value %q (use Unix seconds or RFC3339)", s)
}

func reportCronError(cmd *cobra.Command, asJSON bool, err error) {
	if asJSON {
		_ = writeErrorResult(cmd.OutOrStdout(), "cron", err)
		return
	}
	fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
}

func init() {
	cronCmd.Flags().IntP("count", "n", 5, "Number of upcoming runs to list")
	cronCmd.Flags().String("from", "", "Start time (Unix seconds or RFC3339, default: now)")
	cronCmd.Flags().String("tz", "", "Timezone for scheduling and output (default: local)")
	cronCmd.Flags().Bool("json", false, "Output a machine-readable JSON result envelope")

	cronOverlapCmd.Flags().String("window", "24h", "Lookahead duration (e.g. 24h, 7d, 30m)")
	cronOverlapCmd.Flags().Duration("within", 0, "Treat runs within this duration as colliding (e.g. 1m)")
	cronOverlapCmd.Flags().String("from", "", "Start time (Unix seconds or RFC3339, default: now)")
	cronOverlapCmd.Flags().String("tz", "", "Timezone for scheduling and output (default: local)")
	cronOverlapCmd.Flags().Int("limit", 50, "Maximum number of collisions to display")
	cronOverlapCmd.Flags().Bool("json", false, "Output a machine-readable JSON result envelope")

	cronCmd.AddCommand(cronOverlapCmd)
	rootCmd.AddCommand(cronCmd)
}

var cronOverlapCmd = &cobra.Command{
	Use:   "overlap <expr1> <expr2> [expr3...]",
	Short: "Detect colliding trigger times across multiple cron expressions",
	Long: `Check whether two or more cron expressions fire at the same time
(or within a configurable --within threshold) over a lookahead window.

Useful for staggering batch jobs, backups, and Kubernetes CronJobs.

Examples:
  lingbox cron overlap '*/15 * * * *' '*/20 * * * *'
  lingbox cron overlap '0 * * * *' '1 * * * *' --within 2m --window 12h
  lingbox cron overlap '0 2 * * *' '0 2 * * 0' --window 14d --json`,
	Args: cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		windowRaw, _ := cmd.Flags().GetString("window")
		within, _ := cmd.Flags().GetDuration("within")
		fromRaw, _ := cmd.Flags().GetString("from")
		tzName, _ := cmd.Flags().GetString("tz")
		limit, _ := cmd.Flags().GetInt("limit")
		asJSON, _ := cmd.Flags().GetBool("json")

		window, err := parseWindowDuration(windowRaw)
		if err != nil {
			reportCronError(cmd, asJSON, err)
			return
		}
		loc := time.Local
		if tzName != "" {
			loc, err = time.LoadLocation(tzName)
			if err != nil {
				reportCronError(cmd, asJSON, fmt.Errorf("unknown timezone %q: %w", tzName, err))
				return
			}
		}
		from := time.Now()
		if fromRaw != "" {
			from, err = parseCronFrom(fromRaw)
			if err != nil {
				reportCronError(cmd, asJSON, err)
				return
			}
		}

		rep, err := cronx.FindOverlaps(args, from, window, within, loc, limit)
		if err != nil {
			reportCronError(cmd, asJSON, err)
			return
		}

		var b strings.Builder
		fmt.Fprintf(&b, "Window      : %s ~ %s\n", rep.From.Format(time.RFC3339), rep.Until.Format(time.RFC3339))
		if within > 0 {
			fmt.Fprintf(&b, "Threshold   : within %s\n", within)
		}
		fmt.Fprintf(&b, "Collisions  : %d\n", rep.TotalCollisions)
		if rep.TotalCollisions == 0 {
			b.WriteString("Status      : no overlapping runs detected\n")
		} else {
			for _, c := range rep.Collisions {
				if c.Spread > 0 {
					fmt.Fprintf(&b, "  %s (+%s): %s\n", c.Time.Format(time.RFC3339), c.Spread, strings.Join(c.Expressions, "  |  "))
				} else {
					fmt.Fprintf(&b, "  %s: %s\n", c.Time.Format(time.RFC3339), strings.Join(c.Expressions, "  |  "))
				}
			}
			if rep.Truncated {
				fmt.Fprintf(&b, "  ... showing %d of %d collisions (use --limit to adjust)\n", len(rep.Collisions), rep.TotalCollisions)
			}
		}
		text := strings.TrimRight(b.String(), "\n")
		if asJSON {
			_ = writeResult(cmd.OutOrStdout(), "cron overlap", text, text, rep)
			return
		}
		fmt.Fprintln(cmd.OutOrStdout(), text)
	},
}

func parseWindowDuration(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if daysStr, ok := strings.CutSuffix(s, "d"); ok {
		n, err := strconv.Atoi(daysStr)
		if err != nil || n <= 0 {
			return 0, fmt.Errorf("invalid --window %q", s)
		}
		return time.Duration(n) * 24 * time.Hour, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("invalid --window %q (use e.g. 24h, 7d, 30m)", s)
	}
	return d, nil
}
