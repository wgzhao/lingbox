package cmd

import (
	"fmt"
	"os"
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
netstat on Windows.`,
	Example: `  lingbox ports                  # list all listening ports
  lingbox ports 8080             # check what is listening on port 8080
  lingbox ports -p nginx         # filter by process name
  lingbox ports --tcp --json`,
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

func reportPortsError(cmd *cobra.Command, asJSON bool, err error) {
	if asJSON {
		_ = writeErrorResult(cmd.OutOrStdout(), "ports", err)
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
	rootCmd.AddCommand(portsCmd)
}
