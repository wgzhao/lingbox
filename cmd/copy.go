package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/wgzhao/lingbox/internal/clip"
)

var copyCmd = &cobra.Command{
	Use:     "copy [file ...]",
	Aliases: []string{"clip"},
	Short:   "Copy text or files to the clipboard (works over SSH via OSC 52)",
	Long: `Copy input from files or standard input to your system clipboard.

Works both locally and over SSH:
  - In an SSH session, emits an OSC 52 terminal escape sequence (like iTerm2's
    it2copy) so your local terminal writes the data straight to your local
    clipboard. Supports iTerm2, WezTerm, Kitty, Ghostty, Warp, Alacritty,
    VS Code terminal, and tmux / GNU screen passthrough.
  - Locally, uses the native OS clipboard tool (pbcopy, wl-copy, xclip, xsel,
    or clip.exe) and falls back to OSC 52 on headless machines.

Note: In iTerm2, enable "Prefs > General > Selection > Applications in terminal
may access clipboard". In tmux, enable "set -g allow-passthrough on".`,
	Example: `  cat app.yaml | lingbox copy
  lingbox copy ~/.ssh/id_ed25519.pub
  pwd | lingbox copy -t
  lingbox copy -m osc52 report.txt
  lingbox copy part1.txt part2.txt`,
	SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		methodStr, _ := cmd.Flags().GetString("method")
		ptStr, _ := cmd.Flags().GetString("passthrough")
		target, _ := cmd.Flags().GetString("target")
		trim, _ := cmd.Flags().GetBool("trim")
		verbose, _ := cmd.Flags().GetBool("verbose")

		method, err := clip.ParseMethod(methodStr)
		if err != nil {
			return err
		}
		pt, err := clip.ParsePassthrough(ptStr)
		if err != nil {
			return err
		}

		data, err := readCopyInput(cmd, args)
		if err != nil {
			return err
		}

		res, err := clip.Copy(cmd.OutOrStdout(), data, clip.Options{
			Method:      method,
			Passthrough: pt,
			Target:      target,
			Trim:        trim,
		})
		if err != nil {
			return err
		}

		if verbose {
			fmt.Fprintf(cmd.ErrOrStderr(), "Copied %s to clipboard (%s)\n", clip.FormatBytes(res.Bytes), res.Backend)
		}
		if res.Warning != "" {
			fmt.Fprintf(cmd.ErrOrStderr(), "Warning: %s\n", res.Warning)
		}
		return nil
	},
}

func readCopyInput(cmd *cobra.Command, args []string) ([]byte, error) {
	if len(args) == 0 {
		if f, ok := cmd.InOrStdin().(*os.File); ok {
			if stat, err := f.Stat(); err == nil && (stat.Mode()&os.ModeCharDevice) != 0 {
				return nil, errors.New("no input: provide a file path or pipe data via stdin")
			}
		}
		return io.ReadAll(cmd.InOrStdin())
	}

	var buf bytes.Buffer
	for _, arg := range args {
		if arg == "-" {
			if _, err := io.Copy(&buf, cmd.InOrStdin()); err != nil {
				return nil, fmt.Errorf("read stdin: %w", err)
			}
			continue
		}
		content, err := os.ReadFile(arg)
		if err != nil {
			return nil, err
		}
		buf.Write(content)
	}
	return buf.Bytes(), nil
}

func init() {
	copyCmd.Flags().StringP("method", "m", "auto", "Clipboard method: auto, osc52, or native")
	copyCmd.Flags().String("passthrough", "auto", "Multiplexer passthrough for OSC 52: auto, tmux, screen, or none")
	copyCmd.Flags().String("target", "c", "OSC 52 clipboard selection target (e.g. c for clipboard, p for primary)")
	copyCmd.Flags().BoolP("trim", "t", false, "Trim trailing newline characters before copying")
	copyCmd.Flags().BoolP("verbose", "v", false, "Print copied byte count and backend to stderr")
	rootCmd.AddCommand(copyCmd)
}


