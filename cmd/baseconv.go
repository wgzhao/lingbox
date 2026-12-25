package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/wgzhao/lingbox/internal/baseconv"
)

var baseCmd = &cobra.Command{
	Use:   "base",
	Short: "Number base conversion tool",
	Long: `Convert numbers between binary, octal, decimal, and hexadecimal.

Outputs all representations for the given input.
Use --from to specify the input base (default: auto-detect).

Auto-detection rules:
  0x...  → hex
  0b...  → binary
  0o...  → octal
  0...   → octal (if all digits 0-7)
  ABC    → hex (if contains A-F)
  123    → decimal

Examples:
  lingbox base 255
  lingbox base 255 --from 10 --to 16
  lingbox base FF --from hex
  lingbox base 0xFF
  lingbox base 0b1010
  lingbox base 1010 -f bin`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		input := args[0]
		fromBaseStr, _ := cmd.Flags().GetString("from")
		toBaseStr, _ := cmd.Flags().GetString("to")

		var fromBase baseconv.Base
		var err error

		if fromBaseStr != "" {
			fromBase, err = baseconv.ParseBase(fromBaseStr)
			if err != nil {
				fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
				return
			}
		} else {
			fromBase, err = baseconv.AutoDetect(input)
			if err != nil {
				fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
				return
			}
		}

		var toBase baseconv.Base
		if toBaseStr != "" {
			toBase, err = baseconv.ParseBase(toBaseStr)
			if err != nil {
				fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
				return
			}
		}

		result, err := baseconv.Convert(input, fromBase)
		if err != nil {
			fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
			return
		}

		if toBase != 0 {
			switch toBase {
			case baseconv.Bin:
				fmt.Fprintln(cmd.OutOrStdout(), result.Binary)
			case baseconv.Oct:
				fmt.Fprintln(cmd.OutOrStdout(), result.Octal)
			case baseconv.Dec:
				fmt.Fprintln(cmd.OutOrStdout(), result.Decimal)
			case baseconv.Hex:
				fmt.Fprintln(cmd.OutOrStdout(), result.Hex)
			}
			return
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Input : %s (%s)\n", result.Input, baseName(fromBase))
		fmt.Fprintf(cmd.OutOrStdout(), "Bin   : %s\n", result.Binary)
		fmt.Fprintf(cmd.OutOrStdout(), "Oct   : %s\n", result.Octal)
		fmt.Fprintf(cmd.OutOrStdout(), "Dec   : %s\n", result.Decimal)
		fmt.Fprintf(cmd.OutOrStdout(), "Hex   : %s\n", result.Hex)
	},
}

func baseName(b baseconv.Base) string {
	switch b {
	case baseconv.Bin:
		return "binary"
	case baseconv.Oct:
		return "octal"
	case baseconv.Dec:
		return "decimal"
	case baseconv.Hex:
		return "hexadecimal"
	default:
		return fmt.Sprintf("base-%d", b)
	}
}

func init() {
	baseCmd.Flags().StringP("from", "f", "", "Input base: bin/2, oct/8, dec/10, hex/16 (default: auto-detect)")
	baseCmd.Flags().StringP("to", "t", "", "Output only the target base: bin/2, oct/8, dec/10, hex/16 (default: show all)")
	rootCmd.AddCommand(baseCmd)
}
