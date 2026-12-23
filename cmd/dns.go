package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/wgzhao/lingbox/internal/dnsx"
)

var dnsCmd = &cobra.Command{
	Use:     "dns [@server] <domain|ip> [type]",
	Aliases: []string{"dig"},
	Short:   "Pure-Go DNS lookup, DoH query, and multi-resolver comparison",
	Long: `Query DNS records directly using a pure-Go RFC 1035 client (no dig/nslookup
required). Supports A, AAAA, CNAME, MX, TXT, NS, SOA, PTR, SRV, and CAA
records over UDP, TCP, or DNS-over-HTTPS (DoH).

With --compare, queries multiple public resolvers concurrently (AliDNS,
DNSPod, 114DNS, Cloudflare, Google) to spot DNS propagation delays or
split-horizon / hijacking differences.`,
	Example: `  lingbox dns example.com
  lingbox dns example.com AAAA
  lingbox dns @8.8.8.8 example.com MX
  lingbox dns -t PTR 8.8.8.8
  lingbox dns example.com --doh cloudflare
  lingbox dns example.com --compare`,
	Args: cobra.RangeArgs(1, 3),
	Run: func(cmd *cobra.Command, args []string) {
		serverFlag, _ := cmd.Flags().GetString("server")
		typeFlag, _ := cmd.Flags().GetString("type")
		dohFlag, _ := cmd.Flags().GetString("doh")
		useTCP, _ := cmd.Flags().GetBool("tcp")
		compare, _ := cmd.Flags().GetBool("compare")
		timeout, _ := cmd.Flags().GetDuration("timeout")
		asJSON, _ := cmd.Flags().GetBool("json")

		if timeout <= 0 {
			reportDNSError(cmd, asJSON, fmt.Errorf("--timeout must be positive"))
			return
		}

		// Parse positional args strictly, allowing at most one @server and optional type.
		var rest []string
		for _, a := range args {
			if strings.HasPrefix(a, "@") {
				if serverFlag != "" {
					reportDNSError(cmd, asJSON, fmt.Errorf("DNS server specified more than once (%q)", a))
					return
				}
				srv := strings.TrimPrefix(a, "@")
				if srv == "" {
					reportDNSError(cmd, asJSON, fmt.Errorf("empty DNS server in %q", a))
					return
				}
				serverFlag = srv
				continue
			}
			rest = append(rest, a)
		}
		if len(rest) == 0 {
			reportDNSError(cmd, asJSON, fmt.Errorf("domain or IP argument is required"))
			return
		}
		if len(rest) > 2 {
			reportDNSError(cmd, asJSON, fmt.Errorf("too many positional arguments: expected <domain> [type]"))
			return
		}
		domain := rest[0]
		if len(rest) == 2 {
			if typeFlag != "" {
				reportDNSError(cmd, asJSON, fmt.Errorf("record type specified both via -t (%q) and positional arg (%q)", typeFlag, rest[1]))
				return
			}
			typeFlag = rest[1]
		}
		qtype, err := dnsx.ParseRecordType(typeFlag)
		if err != nil {
			reportDNSError(cmd, asJSON, err)
			return
		}

		ctx := context.Background()

		if compare {
			if serverFlag != "" || dohFlag != "" || useTCP {
				reportDNSError(cmd, asJSON, fmt.Errorf("--compare cannot be combined with --server/@server, --doh, or --tcp"))
				return
			}
			results, consensus := dnsx.Compare(ctx, domain, qtype, nil, timeout)
			var b strings.Builder
			fmt.Fprintf(&b, "Query: %s (%s)\n\n", domain, dnsx.RecordTypeName(qtype))
			fmt.Fprintf(&b, "%-12s %-18s %-10s %-9s %s\n", "RESOLVER", "SERVER", "STATUS", "RTT", "ANSWERS")
			for _, r := range results {
				if r.Error != "" {
					fmt.Fprintf(&b, "%-12s %-18s %-10s %6.1fms  ERROR: %s\n",
						r.Resolver, r.Server, "ERR", r.RTTMs, r.Error)
					continue
				}
				vals := dnsx.CanonicalValues(r.Answers)
				ans := "(none)"
				if len(vals) > 0 {
					ans = strings.Join(vals, ", ")
				}
				fmt.Fprintf(&b, "%-12s %-18s %-10s %6.1fms  %s\n",
					r.Resolver, r.Server, r.Rcode, r.RTTMs, ans)
			}
			switch consensus {
			case dnsx.ConsensusConsistent:
				b.WriteString("\nConsensus: consistent across all responding resolvers")
			case dnsx.ConsensusDiffers:
				b.WriteString("\nConsensus: DIFFERS across resolvers")
			default:
				b.WriteString("\nConsensus: insufficient responses (need at least 2 successful resolvers)")
			}
			text := b.String()
			if asJSON {
				extra := struct {
					Domain     string              `json:"domain"`
					Type       string              `json:"type"`
					Consensus  string              `json:"consensus"`
					Consistent bool                `json:"consistent"`
					Results    []*dnsx.QueryResult `json:"results"`
				}{domain, dnsx.RecordTypeName(qtype), consensus, consensus == dnsx.ConsensusConsistent, results}
				_ = writeResult(cmd.OutOrStdout(), "dns", text, text, extra)
				return
			}
			fmt.Fprintln(cmd.OutOrStdout(), text)
			if consensus == dnsx.ConsensusInsufficient {
				os.Exit(1)
			}
			return
		}

		var dohURL string
		if dohFlag != "" {
			if serverFlag != "" || useTCP {
				reportDNSError(cmd, asJSON, fmt.Errorf("--doh cannot be combined with --server/@server or --tcp"))
				return
			}
			dohURL, err = dnsx.ResolveDoHURL(dohFlag)
			if err != nil {
				reportDNSError(cmd, asJSON, err)
				return
			}
		}

		res := dnsx.Query(ctx, dnsx.QueryOptions{
			Domain:  domain,
			Type:    qtype,
			Server:  serverFlag,
			DoHURL:  dohURL,
			UseTCP:  useTCP,
			Timeout: timeout,
		})
		if res.Error != "" {
			reportDNSError(cmd, asJSON, fmt.Errorf("%s", res.Error))
			return
		}

		var b strings.Builder
		fmt.Fprintf(&b, "Server : %s (%.2f ms)\n", res.Server, res.RTTMs)
		fmt.Fprintf(&b, "Query  : %s  IN  %s\n", res.Domain, res.Type)
		fmt.Fprintf(&b, "Status : %s (%d answer(s))\n", res.Rcode, len(res.Answers))
		if len(res.Answers) > 0 {
			b.WriteByte('\n')
			for _, a := range res.Answers {
				fmt.Fprintf(&b, "%-32s %-6d IN  %-6s %s\n", a.Name, a.TTL, a.Type, a.Value)
			}
		}
		text := strings.TrimRight(b.String(), "\n")
		if asJSON {
			copyVal := strings.Join(dnsx.CanonicalValues(res.Answers), "\n")
			_ = writeResult(cmd.OutOrStdout(), "dns", text, copyVal, res)
			return
		}
		fmt.Fprintln(cmd.OutOrStdout(), text)
	},
}

func reportDNSError(cmd *cobra.Command, asJSON bool, err error) {
	if asJSON {
		_ = writeErrorResult(cmd.OutOrStdout(), "dns", err)
		return
	}
	fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
	os.Exit(1)
}

func init() {
	dnsCmd.Flags().StringP("server", "s", "", "DNS server IP or host:port (or pass @server)")
	dnsCmd.Flags().StringP("type", "t", "", "Record type: A, AAAA, CNAME, MX, TXT, NS, SOA, PTR, SRV, CAA (default: A)")
	dnsCmd.Flags().String("doh", "", "Query over DNS-over-HTTPS (presets: ali, cloudflare, google, quad9; or https:// URL)")
	dnsCmd.Flags().Bool("tcp", false, "Force DNS over TCP")
	dnsCmd.Flags().Bool("compare", false, "Compare answers across multiple public DNS resolvers concurrently")
	dnsCmd.Flags().Duration("timeout", 4*time.Second, "Per-query timeout")
	dnsCmd.Flags().Bool("json", false, "Output a machine-readable JSON result envelope")
	rootCmd.AddCommand(dnsCmd)
}
