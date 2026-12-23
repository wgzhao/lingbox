package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/wgzhao/lingbox/internal/httpbench"
)

var httpbenchCmd = &cobra.Command{
	Use:     "httpbench <url>",
	Aliases: []string{"bench"},
	Short:   "Lightweight concurrent HTTP/HTTPS load tester",
	Long: `Run a lightweight HTTP/HTTPS benchmark against a target URL and report
QPS, status code distribution, latency percentiles (P50/P90/P95/P99), and
an ASCII latency histogram.

Specify either a total request count (-n) or a fixed duration (-z).`,
	Example: `  lingbox httpbench https://example.com -n 200 -c 20
  lingbox httpbench http://127.0.0.1:8080/health -z 10s -c 16
  lingbox httpbench https://api.example.com/v1/echo -X POST -H "Content-Type: application/json" -d '{"ok":true}' -n 50`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		conc, _ := cmd.Flags().GetInt("concurrency")
		reqs, _ := cmd.Flags().GetInt("requests")
		dur, _ := cmd.Flags().GetDuration("duration")
		method, _ := cmd.Flags().GetString("method")
		headersRaw, _ := cmd.Flags().GetStringArray("header")
		body, _ := cmd.Flags().GetString("data")
		timeout, _ := cmd.Flags().GetDuration("timeout")
		insecure, _ := cmd.Flags().GetBool("insecure")
		noKeepAlive, _ := cmd.Flags().GetBool("disable-keepalive")
		asJSON, _ := cmd.Flags().GetBool("json")

		headers := make(http.Header)
		for _, h := range headersRaw {
			k, v, ok := strings.Cut(h, ":")
			if !ok || strings.TrimSpace(k) == "" {
				reportBenchError(cmd, asJSON, fmt.Errorf("invalid header %q (expected Key: Value)", h))
				return
			}
			headers.Add(strings.TrimSpace(k), strings.TrimSpace(v))
		}

		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()

		rep, err := httpbench.Run(ctx, httpbench.Options{
			URL:              args[0],
			Method:           method,
			Headers:          headers,
			Body:             []byte(body),
			Concurrency:      conc,
			Requests:         reqs,
			Duration:         dur,
			Timeout:          timeout,
			Insecure:         insecure,
			DisableKeepAlive: noKeepAlive,
		})
		if err != nil {
			reportBenchError(cmd, asJSON, err)
			return
		}
		text := rep.Render()
		if asJSON {
			_ = writeResult(cmd.OutOrStdout(), "httpbench", text, text, rep)
			return
		}
		fmt.Fprintln(cmd.OutOrStdout(), text)
	},
}

func reportBenchError(cmd *cobra.Command, asJSON bool, err error) {
	if asJSON {
		_ = writeErrorResult(cmd.OutOrStdout(), "httpbench", err)
		return
	}
	fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
	os.Exit(1)
}

func init() {
	httpbenchCmd.Flags().IntP("concurrency", "c", 10, "Number of concurrent workers")
	httpbenchCmd.Flags().IntP("requests", "n", 100, "Total number of requests to run (ignored when -z is set)")
	httpbenchCmd.Flags().DurationP("duration", "z", 0, "Duration to run benchmark (e.g. 10s, 1m)")
	httpbenchCmd.Flags().StringP("method", "X", "GET", "HTTP method")
	httpbenchCmd.Flags().StringArrayP("header", "H", nil, "Custom HTTP header (repeatable)")
	httpbenchCmd.Flags().StringP("data", "d", "", "Request body string")
	httpbenchCmd.Flags().DurationP("timeout", "t", 10*time.Second, "Per-request timeout")
	httpbenchCmd.Flags().BoolP("insecure", "k", false, "Skip TLS certificate verification")
	httpbenchCmd.Flags().Bool("disable-keepalive", false, "Disable HTTP keep-alive connections")
	httpbenchCmd.Flags().Bool("json", false, "Output a machine-readable JSON result envelope")
	rootCmd.AddCommand(httpbenchCmd)
}
