package cmd

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/wgzhao/lingbox/internal/probe"
)

var probeCmd = &cobra.Command{
	Use:     "probe <host:port | http(s)://url | host>",
	Aliases: []string{"tcping"},
	Short:   "TCP connectivity ping, port scan, and HTTP timing breakdown",
	Long: `Probe network connectivity without needing nc, telnet, or curl:

  1. HTTP/HTTPS timing breakdown (httpstat-style) when target starts with http:// or https://
  2. Multi-port TCP scan when -p/--ports is given (e.g. -p 80,443,3306,8000-8010)
  3. TCP ping (tcping) when target is host:port (reports min/avg/p95/max RTT & loss)`,
	Example: `  lingbox probe example.com:443 -c 5
  lingbox probe example.com -p 22,80,443,3306,6379
  lingbox probe https://example.com
  lingbox probe https://api.example.com/health -H "Host: example.com" --json`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		target := strings.TrimSpace(args[0])
		portsSpec, _ := cmd.Flags().GetString("ports")
		count, _ := cmd.Flags().GetInt("count")
		interval, _ := cmd.Flags().GetDuration("interval")
		timeout, _ := cmd.Flags().GetDuration("timeout")
		concurrency, _ := cmd.Flags().GetInt("concurrency")
		method, _ := cmd.Flags().GetString("method")
		headersRaw, _ := cmd.Flags().GetStringArray("header")
		insecure, _ := cmd.Flags().GetBool("insecure")
		follow, _ := cmd.Flags().GetBool("follow")
		asJSON, _ := cmd.Flags().GetBool("json")

		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()

		// Mode 1: HTTP/HTTPS timing breakdown.
		if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
			headers := make(http.Header)
			for _, h := range headersRaw {
				k, v, ok := strings.Cut(h, ":")
				if !ok || strings.TrimSpace(k) == "" {
					reportProbeError(cmd, asJSON, fmt.Errorf("invalid header %q (expected Key: Value)", h))
					return
				}
				headers.Add(strings.TrimSpace(k), strings.TrimSpace(v))
			}
			res, err := probe.HTTPTrace(ctx, probe.HTTPTraceOptions{
				URL:         target,
				Method:      method,
				Headers:     headers,
				Timeout:     timeout,
				Insecure:    insecure,
				FollowRedir: follow,
			})
			if err != nil {
				reportProbeError(cmd, asJSON, err)
				return
			}
			var b strings.Builder
			fmt.Fprintf(&b, "URL        : %s %s\n", res.Method, res.URL)
			if res.FinalURL != "" {
				fmt.Fprintf(&b, "Final URL  : %s (%d redirect(s))\n", res.FinalURL, res.Redirects)
			}
			if res.RemoteAddr != "" {
				fmt.Fprintf(&b, "Remote     : %s\n", res.RemoteAddr)
			}
			fmt.Fprintf(&b, "Status     : %s (%s)\n", res.Status, res.Proto)
			if res.TLSVersion != "" {
				fmt.Fprintf(&b, "TLS        : %s\n", res.TLSVersion)
			}
			fmt.Fprintf(&b, "Body Size  : %d bytes\n\n", res.BodyBytes)
			fmt.Fprintf(&b, "DNS Lookup   : %7.2f ms\n", res.DNSMs)
			fmt.Fprintf(&b, "TCP Connect  : %7.2f ms\n", res.TCPMs)
			if res.TLSVersion != "" {
				fmt.Fprintf(&b, "TLS Handshake: %7.2f ms\n", res.TLSMs)
			}
			fmt.Fprintf(&b, "Server TTFB  : %7.2f ms\n", res.TTFBMs)
			fmt.Fprintf(&b, "Transfer     : %7.2f ms\n", res.TransferMs)
			fmt.Fprintf(&b, "Total        : %7.2f ms", res.TotalMs)
			text := b.String()
			if asJSON {
				_ = writeResult(cmd.OutOrStdout(), "probe", text, text, res)
				return
			}
			fmt.Fprintln(cmd.OutOrStdout(), text)
			return
		}

		// Mode 2: Multi-port scan.
		if portsSpec != "" {
			ports, err := probe.ParsePorts(portsSpec)
			if err != nil {
				reportProbeError(cmd, asJSON, err)
				return
			}
			results, err := probe.ScanPorts(ctx, target, ports, timeout, concurrency)
			if err != nil {
				reportProbeError(cmd, asJSON, err)
				return
			}
			openCount := 0
			var b strings.Builder
			fmt.Fprintf(&b, "Target: %s (%d ports scanned)\n\n", target, len(results))
			fmt.Fprintf(&b, "%-8s %-9s %-10s %s\n", "PORT", "STATE", "RTT", "SERVICE")
			for _, r := range results {
				if r.Open {
					openCount++
				}
				fmt.Fprintf(&b, "%-8d %-9s %7.2fms  %s\n", r.Port, r.State, r.RTTMs, r.Service)
			}
			fmt.Fprintf(&b, "\nOpen: %d / %d", openCount, len(results))
			text := b.String()
			if asJSON {
				extra := struct {
					Host    string             `json:"host"`
					Open    int                `json:"open"`
					Total   int                `json:"total"`
					Results []probe.PortResult `json:"results"`
				}{target, openCount, len(results), results}
				_ = writeResult(cmd.OutOrStdout(), "probe", text, text, extra)
				return
			}
			fmt.Fprintln(cmd.OutOrStdout(), text)
			return
		}

		// Mode 3: TCP ping (host:port).
		host, portStr, err := net.SplitHostPort(target)
		if err != nil {
			reportProbeError(cmd, asJSON, fmt.Errorf("expected host:port, http(s)://url, or host with -p/--ports"))
			return
		}
		port, err := strconv.Atoi(portStr)
		if err != nil || port < 1 || port > 65535 {
			reportProbeError(cmd, asJSON, fmt.Errorf("invalid port %q", portStr))
			return
		}
		if count <= 0 {
			reportProbeError(cmd, asJSON, fmt.Errorf("--count must be positive, got %d", count))
			return
		}
		if timeout <= 0 {
			reportProbeError(cmd, asJSON, fmt.Errorf("--timeout must be positive, got %s", timeout))
			return
		}
		if interval < 0 {
			reportProbeError(cmd, asJSON, fmt.Errorf("--interval cannot be negative, got %s", interval))
			return
		}

		if !asJSON {
			fmt.Fprintf(cmd.OutOrStdout(), "TCPING %s:%d (count=%d, timeout=%s)\n", host, port, count, timeout)
		}
		var liveCallback func(probe.TCPSample)
		if !asJSON {
			liveCallback = func(s probe.TCPSample) {
				if s.Success {
					fmt.Fprintf(cmd.OutOrStdout(), "  seq=%d connected to %s time=%.2fms\n", s.Seq, s.Remote, s.RTTMs)
				} else {
					fmt.Fprintf(cmd.OutOrStdout(), "  seq=%d failed: %s (%.2fms)\n", s.Seq, s.Error, s.RTTMs)
				}
			}
		}

		stats, err := probe.TCPing(ctx, probe.TCPingOptions{
			Host:     host,
			Port:     port,
			Count:    count,
			Interval: interval,
			Timeout:  timeout,
			OnSample: liveCallback,
		})
		if err != nil {
			reportProbeError(cmd, asJSON, err)
			return
		}

		summary := fmt.Sprintf("--- %s:%d tcping statistics ---\n%d probes sent, %d succeeded, %.1f%% loss\nrtt min/avg/p95/max = %.2f / %.2f / %.2f / %.2f ms",
			stats.Host, stats.Port, stats.Sent, stats.Received, stats.LossPct,
			stats.MinMs, stats.AvgMs, stats.P95Ms, stats.MaxMs)

		if asJSON {
			_ = writeResult(cmd.OutOrStdout(), "probe", summary, summary, stats)
			return
		}
		fmt.Fprintln(cmd.OutOrStdout(), "\n"+summary)
		if stats.Received == 0 {
			os.Exit(1)
		}
	},
}

func reportProbeError(cmd *cobra.Command, asJSON bool, err error) {
	if asJSON {
		_ = writeErrorResult(cmd.OutOrStdout(), "probe", err)
		return
	}
	fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
	os.Exit(1)
}

func init() {
	probeCmd.Flags().StringP("ports", "p", "", "Scan comma-separated TCP ports/ranges (e.g. 80,443,8000-8010)")
	probeCmd.Flags().IntP("count", "c", 4, "Number of TCP ping probes")
	probeCmd.Flags().DurationP("interval", "i", 500*time.Millisecond, "Interval between TCP ping probes")
	probeCmd.Flags().DurationP("timeout", "t", 3*time.Second, "Per-probe or HTTP request timeout")
	probeCmd.Flags().Int("concurrency", 50, "Max concurrent connections for port scan")
	probeCmd.Flags().StringP("method", "X", "GET", "HTTP method for URL timing probe")
	probeCmd.Flags().StringArrayP("header", "H", nil, "Custom HTTP header (repeatable, e.g. 'Host: example.com')")
	probeCmd.Flags().BoolP("insecure", "k", false, "Skip TLS certificate verification for HTTPS URL probe")
	probeCmd.Flags().BoolP("follow", "L", false, "Follow HTTP redirects")
	probeCmd.Flags().Bool("json", false, "Output a machine-readable JSON result envelope")
	rootCmd.AddCommand(probeCmd)
}
