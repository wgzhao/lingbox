package cmd

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/wgzhao/lingbox/internal/ports"
)

var portsCmd = &cobra.Command{
	Use:   "ports [port]",
	Short: "List local listening TCP/UDP ports and owning processes",
	Long: `Show local listening TCP and UDP ports together with their bound address,
PID, and process name in a consistent cross-platform format.

Uses /proc/net directly on Linux (no ss/netstat/lsof needed in containers;
note that non-root users cannot inspect other users' /proc/<pid>/fd, so PID
and process name may appear as "-" for those sockets), lsof on macOS, and
netstat on Windows.

Use "lingbox ports stats" to inspect TCP connection counts by state and
connected remote IPs for one or more local ports.`,
	Example: `  lingbox ports                          # list all listening ports
  lingbox ports 8080                     # check what is listening on port 8080
  lingbox ports -p nginx                 # filter by process name
  lingbox ports --tcp --json
  lingbox ports stats 80 443             # TCP state counts for ports 80 and 443
  lingbox ports stats 80 --ips           # also list connected remote IPs and counts
  lingbox ports stats 80 -i -s TIME_WAIT # top remote IPs in TIME_WAIT on port 80`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		procFilter, _ := cmd.Flags().GetString("process")
		tcpOnly, _ := cmd.Flags().GetBool("tcp")
		udpOnly, _ := cmd.Flags().GetBool("udp")
		asJSON, _ := cmd.Flags().GetBool("json")

		var portNum int
		if len(args) == 1 {
			p, err := strconv.Atoi(args[0])
			if err != nil || p < 1 || p > 65535 {
				reportPortsError(cmd, asJSON, fmt.Errorf("invalid port %q (expected 1-65535)", args[0]))
				return
			}
			portNum = p
		}

		entries, err := ports.List(ports.FilterOptions{
			Port:    portNum,
			Process: procFilter,
			TCPOnly: tcpOnly,
			UDPOnly: udpOnly,
		})
		if err != nil {
			reportPortsError(cmd, asJSON, err)
			return
		}

		var b strings.Builder
		if len(entries) == 0 {
			b.WriteString("no matching listening ports found")
		} else {
			fmt.Fprintf(&b, "%-6s %-24s %-7s %-8s %s\n", "PROTO", "ADDRESS", "PORT", "PID", "PROCESS")
			for _, e := range entries {
				pidStr := "-"
				if e.PID > 0 {
					pidStr = strconv.Itoa(e.PID)
				}
				proc := e.Process
				if proc == "" {
					proc = "-"
				}
				fmt.Fprintf(&b, "%-6s %-24s %-7d %-8s %s\n", e.Proto, e.Address, e.Port, pidStr, proc)
			}
		}
		text := strings.TrimRight(b.String(), "\n")

		if asJSON {
			extra := struct {
				Count   int           `json:"count"`
				Entries []ports.Entry `json:"entries"`
			}{len(entries), entries}
			_ = writeResult(cmd.OutOrStdout(), "ports", text, text, extra)
			return
		}
		fmt.Fprintln(cmd.OutOrStdout(), text)
	},
}

var portsStatsCmd = &cobra.Command{
	Use:     "stats [port...]",
	Aliases: []string{"stat", "st"},
	Short:   "Show TCP connection statistics by state and remote IP",
	Long: `Aggregate active TCP connections by state (ESTABLISHED, TIME_WAIT,
CLOSE_WAIT, LISTEN, etc.) for one or more local ports, or across all local
TCP ports when no port is given.

Ports may be passed as separate arguments (e.g. 80 443) or comma-separated
(e.g. 80,443). Pass --ips / -i to also display connected remote IPs and
per-IP connection counts.`,
	Example: `  lingbox ports stats                     # all local TCP connections by state
  lingbox ports stats 80                  # state counts for local port 80
  lingbox ports stats 80 443 8080         # state counts for multiple ports
  lingbox ports stats 80,443 --ips        # include remote IP list and counts
  lingbox ports stats 80 -i --top 0       # show all remote IPs (no Top-N cap)
  lingbox ports stats 80 -i -s TIME_WAIT  # filter by state (supports EST, TW, CW)
  lingbox ports stats 80 443 -i --json`,
	Args: cobra.ArbitraryArgs,
	Run: func(cmd *cobra.Command, args []string) {
		includeIPs, _ := cmd.Flags().GetBool("ips")
		topIPs, _ := cmd.Flags().GetInt("top")
		stateRaw, _ := cmd.Flags().GetString("state")
		asJSON, _ := cmd.Flags().GetBool("json")

		if topIPs < 0 {
			reportPortsStatsError(cmd, asJSON, fmt.Errorf("invalid --top value %d (expected >= 0)", topIPs))
			return
		}

		portList, err := ports.ParsePorts(args)
		if err != nil {
			reportPortsStatsError(cmd, asJSON, err)
			return
		}
		stateList, err := ports.ParseStates(stateRaw)
		if err != nil {
			reportPortsStatsError(cmd, asJSON, err)
			return
		}

		stats, err := ports.Stats(ports.StatsOptions{
			Ports:      portList,
			States:     stateList,
			IncludeIPs: includeIPs,
			TopIPs:     topIPs,
		})
		if err != nil {
			reportPortsStatsError(cmd, asJSON, err)
			return
		}

		text := formatPortStats(stats, includeIPs, topIPs)
		if asJSON {
			extra := struct {
				Ports []ports.PortStats `json:"ports"`
			}{stats}
			_ = writeResult(cmd.OutOrStdout(), "ports stats", text, text, extra)
			return
		}
		fmt.Fprintln(cmd.OutOrStdout(), text)
	},
}

func formatPortStats(stats []ports.PortStats, includeIPs bool, topIPs int) string {
	var b strings.Builder
	for idx, ps := range stats {
		if idx > 0 {
			b.WriteByte('\n')
		}
		if ps.Port == 0 {
			fmt.Fprintf(&b, "All TCP Ports — Total: %d", ps.Total)
		} else {
			fmt.Fprintf(&b, "Port %d (TCP) — Total: %d", ps.Port, ps.Total)
		}
		if includeIPs && ps.TotalIPs > 0 {
			fmt.Fprintf(&b, " (%d unique IPs)", ps.TotalIPs)
		}
		b.WriteByte('\n')

		if ps.Total == 0 {
			b.WriteString("  (no matching TCP connections)\n")
			continue
		}

		fmt.Fprintf(&b, "  %-14s %s\n", "STATE", "COUNT")
		for _, sc := range ps.States {
			fmt.Fprintf(&b, "  %-14s %d\n", sc.State, sc.Count)
		}

		if includeIPs {
			b.WriteByte('\n')
			if len(ps.IPs) == 0 {
				b.WriteString("  (no connected remote IPs)\n")
				continue
			}
			ipWidth := 18
			for _, ip := range ps.IPs {
				if len(ip.IP)+2 > ipWidth {
					ipWidth = len(ip.IP) + 2
				}
			}
			fmt.Fprintf(&b, "  %-*s %-7s %s\n", ipWidth, "REMOTE IP", "COUNT", "STATES")
			for _, ip := range ps.IPs {
				fmt.Fprintf(&b, "  %-*s %-7d %s\n", ipWidth, ip.IP, ip.Count, formatIPStates(ip.States))
			}
			if topIPs > 0 && ps.TotalIPs > len(ps.IPs) {
				fmt.Fprintf(&b, "  ... (showing top %d of %d IPs; use --top 0 to show all)\n", len(ps.IPs), ps.TotalIPs)
			}
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func formatIPStates(states map[string]int) string {
	if len(states) == 0 {
		return "-"
	}
	pairs := make([]ports.StateCount, 0, len(states))
	for st, cnt := range states {
		pairs = append(pairs, ports.StateCount{State: st, Count: cnt})
	}
	slices.SortFunc(pairs, func(a, b ports.StateCount) int {
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return cmp.Compare(a.State, b.State)
	})
	parts := make([]string, 0, len(pairs))
	for _, p := range pairs {
		parts = append(parts, fmt.Sprintf("%s: %d", p.State, p.Count))
	}
	return strings.Join(parts, ", ")
}

func reportPortsError(cmd *cobra.Command, asJSON bool, err error) {
	if asJSON {
		_ = writeErrorResult(cmd.OutOrStdout(), "ports", err)
		return
	}
	fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
	os.Exit(1)
}

func reportPortsStatsError(cmd *cobra.Command, asJSON bool, err error) {
	if asJSON {
		_ = writeErrorResult(cmd.OutOrStdout(), "ports stats", err)
		return
	}
	fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
	os.Exit(1)
}

func init() {
	portsCmd.Flags().StringP("process", "p", "", "Filter by process name (case-insensitive substring)")
	portsCmd.Flags().Bool("tcp", false, "Show only TCP listening ports (default: both; combine with --udp for both)")
	portsCmd.Flags().Bool("udp", false, "Show only UDP listening ports (default: both; combine with --tcp for both)")
	portsCmd.Flags().Bool("json", false, "Output a machine-readable JSON result envelope")

	portsStatsCmd.Flags().BoolP("ips", "i", false, "Show connected remote IPs and per-IP connection counts")
	portsStatsCmd.Flags().IntP("top", "n", 20, "Maximum number of remote IPs to display with --ips (0 for all)")
	portsStatsCmd.Flags().StringP("state", "s", "", "Filter by TCP state (comma-separated, e.g. EST,TIME_WAIT,CLOSE_WAIT)")
	portsStatsCmd.Flags().Bool("json", false, "Output a machine-readable JSON result envelope")
	portsCmd.AddCommand(portsStatsCmd)

	rootCmd.AddCommand(portsCmd)
}
