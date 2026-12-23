package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/wgzhao/lingbox/internal/ipcalc"
	"golang.org/x/term"
)

var ipcalcCmd = &cobra.Command{
	Use:   "ipcalc [options] <ADDRESS>[[/]<NETMASK>] [NETMASK]",
	Short: "IPv4/IPv6 subnet calculator and CIDR utility",
	Long: `ipcalc takes an IPv4 or IPv6 address and netmask and calculates the
resulting network, broadcast/range, wildcard mask, and host counts.
For IPv4, giving a second netmask designs sub- and supernetworks, and
results include easy-to-understand binary values.

Additional CIDR operations (IPv4 and IPv6):
  --contains    Check whether an IP or CIDR is contained in a parent CIDR
  --overlap     Check whether two or more CIDRs overlap
  --prefix N    Split a CIDR into equal-sized /N subnets

Netmasks for IPv4 may be given in CIDR notation (/25), dotted decimals
(255.255.255.0), or wildcard (inverse) notation (0.0.0.255). Addresses
may also be given in hex (0xC0A80001). Omitting the netmask defaults to
/24 for IPv4 and /64 for IPv6.

Examples:
  lingbox ipcalc 192.168.0.1/24
  lingbox ipcalc 2001:db8::1/64
  lingbox ipcalc 192.168.0.1 255.255.128.0 255.255.192.0
  lingbox ipcalc 192.168.1.10 - 192.168.2.5
  lingbox ipcalc 10.0.0.0/24 -s 100 50 25
  lingbox ipcalc 10.0.0.0/24 --prefix 26
  lingbox ipcalc --contains 10.0.0.0/8 10.1.2.3
  lingbox ipcalc --overlap 10.0.0.0/16 10.0.1.0/24 192.168.0.0/16

Credits:
Go port of ipcalc 0.41 by Krischan Jodies (krischan@jodies.de,
http://jodies.de/ipcalc), licensed under GPL-2.0-or-later. Thanks to
the original's contributors: Bartosz Fenski, Denis A. Hainsworth,
Foxfair Hu, Frank Quotschalla, Hermann J. Beckers, Igor Zozulya,
Kevin Ivory, Lars Mueller, Lutz Pressler, Oliver Seufer, Scott Davis,
Steve Kent, Sven Anderson, Torgen Foertsch.`,
	Args: func(cmd *cobra.Command, args []string) error {
		// --version works without an address, as in the original.
		if v, _ := cmd.Flags().GetBool("version"); v {
			return nil
		}
		if len(args) < 1 {
			return fmt.Errorf("requires at least 1 arg(s), only received 0")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		showVersion, _ := cmd.Flags().GetBool("version")
		asJSON, _ := cmd.Flags().GetBool("json")
		if showVersion {
			if asJSON {
				_ = writeResult(cmd.OutOrStdout(), "ipcalc", "0.41", "0.41", nil)
				return nil
			}
			fmt.Println("0.41")
			return nil
		}
		nocolor, _ := cmd.Flags().GetBool("nocolor")
		nobinary, _ := cmd.Flags().GetBool("nobinary")
		class, _ := cmd.Flags().GetBool("class")
		split, _ := cmd.Flags().GetBool("split")
		rng, _ := cmd.Flags().GetBool("range")
		containsMode, _ := cmd.Flags().GetBool("contains")
		overlapMode, _ := cmd.Flags().GetBool("overlap")
		prefixLen, _ := cmd.Flags().GetInt("prefix")
		limit, _ := cmd.Flags().GetInt("limit")

		if containsMode {
			if len(args) != 2 {
				err := fmt.Errorf("--contains requires 2 arguments: <parent-cidr> <ip-or-cidr>")
				if asJSON {
					_ = writeErrorResult(cmd.OutOrStdout(), "ipcalc", err)
					return nil
				}
				return err
			}
			ok, parent, child, err := ipcalc.Contains(args[0], args[1])
			if err != nil {
				if asJSON {
					_ = writeErrorResult(cmd.OutOrStdout(), "ipcalc", err)
					return nil
				}
				return err
			}
			var msg string
			if ok {
				msg = fmt.Sprintf("yes: %s is contained in %s", child.String(), parent.String())
			} else {
				msg = fmt.Sprintf("no: %s is NOT contained in %s", child.String(), parent.String())
			}
			if asJSON {
				extra := struct {
					Parent    string `json:"parent"`
					Target    string `json:"target"`
					Contained bool   `json:"contained"`
				}{parent.String(), child.String(), ok}
				_ = writeResult(cmd.OutOrStdout(), "ipcalc", msg, fmt.Sprintf("%v", ok), extra)
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), msg)
			}
			if !ok {
				os.Exit(1)
			}
			return nil
		}

		if overlapMode {
			pairs, err := ipcalc.FindOverlaps(args)
			if err != nil {
				if asJSON {
					_ = writeErrorResult(cmd.OutOrStdout(), "ipcalc", err)
					return nil
				}
				return err
			}
			var b strings.Builder
			if len(pairs) == 0 {
				b.WriteString("no overlaps detected")
			} else {
				fmt.Fprintf(&b, "found %d overlap(s):\n", len(pairs))
				for _, p := range pairs {
					fmt.Fprintf(&b, "  %s  <->  %s  (%s)\n", p.A, p.B, p.Relation)
				}
			}
			text := strings.TrimRight(b.String(), "\n")
			if asJSON {
				extra := struct {
					HasOverlap bool                 `json:"has_overlap"`
					Pairs      []ipcalc.OverlapPair `json:"pairs"`
				}{len(pairs) > 0, pairs}
				_ = writeResult(cmd.OutOrStdout(), "ipcalc", text, text, extra)
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), text)
			}
			if len(pairs) > 0 {
				os.Exit(1)
			}
			return nil
		}

		if prefixLen > 0 {
			if len(args) != 1 {
				err := fmt.Errorf("--prefix requires 1 CIDR argument")
				if asJSON {
					_ = writeErrorResult(cmd.OutOrStdout(), "ipcalc", err)
					return nil
				}
				return err
			}
			subnets, total, err := ipcalc.SplitPrefix(args[0], prefixLen, limit)
			if err != nil {
				if asJSON {
					_ = writeErrorResult(cmd.OutOrStdout(), "ipcalc", err)
					return nil
				}
				return err
			}
			var b strings.Builder
			strs := make([]string, len(subnets))
			for i, p := range subnets {
				strs[i] = p.String()
				fmt.Fprintln(&b, p.String())
			}
			if total.IsInt64() && int64(len(subnets)) < total.Int64() || !total.IsInt64() {
				fmt.Fprintf(&b, "... showing %d of %s subnets (use --limit to adjust)\n", len(subnets), total.String())
			}
			text := strings.TrimRight(b.String(), "\n")
			if asJSON {
				extra := struct {
					Parent  string   `json:"parent"`
					Prefix  int      `json:"prefix"`
					Total   string   `json:"total"`
					Subnets []string `json:"subnets"`
				}{args[0], prefixLen, total.String(), strs}
				_ = writeResult(cmd.OutOrStdout(), "ipcalc", text, text, extra)
				return nil
			}
			fmt.Fprintln(cmd.OutOrStdout(), text)
			return nil
		}

		// IPv6 CIDR calculation when the first argument contains a colon.
		if len(args) == 1 && ipcalc.IsIPv6Spec(args[0]) {
			info, err := ipcalc.CalcIPv6(args[0])
			if err != nil {
				if asJSON {
					_ = writeErrorResult(cmd.OutOrStdout(), "ipcalc", err)
					return nil
				}
				return err
			}
			out := info.Render()
			if asJSON {
				text := strings.TrimRight(out, "\n")
				_ = writeResult(cmd.OutOrStdout(), "ipcalc", text, info.Network, info)
				return nil
			}
			fmt.Print(out)
			return nil
		}

		calc, err := ipcalc.Parse(args, split, rng)
		if err != nil {
			if asJSON {
				_ = writeErrorResult(cmd.OutOrStdout(), "ipcalc", err)
				return nil
			}
			return err
		}
		// ipcalc.pl records invalid addresses and masks in Calc.Errors and
		// carries on with defaults. A machine consumer wants the error, not a
		// breakdown of an address the user did not ask about.
		if asJSON && len(calc.Errors) > 0 {
			_ = writeErrorResult(cmd.OutOrStdout(), "ipcalc", errors.New(strings.Join(calc.Errors, "; ")))
			return nil
		}
		// Machine output is never coloured, even on a TTY.
		color := !asJSON && !nocolor && os.Getenv("NO_COLOR") == "" && term.IsTerminal(int(os.Stdout.Fd()))
		out := calc.Render(ipcalc.Options{
			Color:    color,
			NoBinary: nobinary,
			Class:    class,
		})
		if asJSON {
			text := strings.TrimRight(out, "\n")
			_ = writeResult(cmd.OutOrStdout(), "ipcalc", text, text, nil)
			return nil
		}
		fmt.Print(out)
		return nil
	},
}

func init() {
	ipcalcCmd.Flags().BoolP("nocolor", "n", false, "Don't display ANSI color codes")
	ipcalcCmd.Flags().BoolP("nobinary", "b", false, "Suppress the bitwise output")
	ipcalcCmd.Flags().BoolP("class", "c", false, "Just print bit-count-mask of given address")
	ipcalcCmd.Flags().BoolP("split", "s", false, "Split into networks of size n1, n2, n3 (sizes given as arguments)")
	ipcalcCmd.Flags().BoolP("range", "r", false, "Deaggregate address range (ADDRESS1 - ADDRESS2)")
	ipcalcCmd.Flags().Bool("contains", false, "Check whether <ip-or-cidr> is contained in <parent-cidr> (IPv4/IPv6)")
	ipcalcCmd.Flags().Bool("overlap", false, "Check whether two or more CIDRs overlap (IPv4/IPv6)")
	ipcalcCmd.Flags().Int("prefix", 0, "Split a CIDR into equal-sized /N subnets (IPv4/IPv6)")
	ipcalcCmd.Flags().Int("limit", 256, "Maximum number of subnets to print with --prefix")
	ipcalcCmd.Flags().BoolP("version", "v", false, "Print version")
	ipcalcCmd.Flags().Bool("json", false, "Output a machine-readable JSON result envelope")
	rootCmd.AddCommand(ipcalcCmd)
}
