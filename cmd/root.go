package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

// version is overridden at build time via
// -ldflags "-X github.com/wgzhao/lingbox/cmd.version=<ver>".
var version = "dev"

// helpTemplate places the author and repository info right after the
// root command description, before the usage block, without repeating
// it on subcommands.
const helpTemplate = `{{with (or .Long .Short)}}{{. | trimTrailingWhitespaces}}

{{end}}{{if not .HasParent}}Author: wgzhao
Repository: https://github.com/wgzhao/lingbox

{{end}}{{if or .Runnable .HasSubCommands}}{{.UsageString}}{{end}}`

// usageTemplate follows the modern Linux CLI layout (gh / kubectl / GNU):
// Usage -> Aliases -> Available Commands -> Flags -> Examples.
const usageTemplate = `Usage:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasAvailableSubCommands}}{{$cmds := .Commands}}{{if eq (len .Groups) 0}}

Available Commands:{{range $cmds}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{else}}{{range $group := .Groups}}

{{.Title}}{{range $cmds}}{{if (and (eq .GroupID $group.ID) (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if not .AllChildCommandsHaveGroup}}

Additional Commands:{{range $cmds}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Global Flags:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasExample}}

Examples:
{{.Example | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

Additional help topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`

func init() {
	rootCmd.SetHelpTemplate(helpTemplate)
	rootCmd.SetUsageTemplate(usageTemplate)
}

var rootCmd = &cobra.Command{
	Use:     "lingbox",
	Version: version,
	Short:   "玲珑盒 - A collection of useful utility tools",
	Long:    "lingbox (玲珑盒) is a cross-platform CLI toolbox for developers.",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() {
	normalizeHelpLayout(rootCmd)
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// normalizeHelpLayout extracts inline "Examples:" sections from cmd.Long into
// cmd.Example so every command renders in a consistent order:
// Description -> Usage -> Aliases/Commands -> Flags -> Examples.
func normalizeHelpLayout(cmd *cobra.Command) {
	if cmd.Example == "" && cmd.Long != "" {
		if long, ex, ok := splitInlineExamples(cmd.Long); ok {
			cmd.Long = long
			cmd.Example = ex
		}
	}
	for _, sub := range cmd.Commands() {
		normalizeHelpLayout(sub)
	}
}

func splitInlineExamples(long string) (string, string, bool) {
	lines := strings.Split(long, "\n")
	headerIdx := -1
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if t == "Examples:" || t == "Example:" {
			headerIdx = i
			break
		}
	}
	if headerIdx < 0 {
		return long, "", false
	}

	// Collect indented example lines (and blank lines between them).
	endIdx := headerIdx + 1
	for endIdx < len(lines) {
		line := lines[endIdx]
		if line == "" || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			endIdx++
			continue
		}
		break
	}
	// Trim trailing blank lines from the example block.
	exEnd := endIdx
	for exEnd > headerIdx+1 && strings.TrimSpace(lines[exEnd-1]) == "" {
		exEnd--
	}
	if exEnd <= headerIdx+1 {
		return long, "", false
	}

	ex := strings.Join(lines[headerIdx+1:exEnd], "\n")
	before := strings.TrimRight(strings.Join(lines[:headerIdx], "\n"), "\n ")
	after := strings.TrimLeft(strings.Join(lines[endIdx:], "\n"), "\n")
	newLong := before
	if after != "" {
		if newLong != "" {
			newLong += "\n\n"
		}
		newLong += after
	}
	return newLong, ex, true
}

// readStdin reads all data from standard input.
func readStdin() ([]byte, error) {
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		return nil, nil
	}
	input := make([]byte, 0)
	buf := make([]byte, 4096)
	for {
		n, err := os.Stdin.Read(buf)
		if n > 0 {
			input = append(input, buf[:n]...)
		}
		if err != nil {
			break
		}
	}
	return input, nil
}
