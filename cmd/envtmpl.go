package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/wgzhao/lingbox/internal/envtmpl"
)

var envtmplCmd = &cobra.Command{
	Use:     "envtmpl",
	Aliases: []string{"dotenv", "envsubst"},
	Short:   "Template variable expansion, .env diffing, and secret-masked env display",
	Long: `Environment variable and .env utilities for DevOps and container workflows.

Subcommands:
  render    Expand $VAR / ${VAR:-default} / ${VAR:?error} in a template (enhanced envsubst)
  diff      Compare two .env files for missing, extra, and changed keys
  show      Display process or .env variables with automatic secret masking`,
}

var envtmplRenderCmd = &cobra.Command{
	Use:   "render [template-file]",
	Short: "Render a template with environment variables (enhanced envsubst)",
	Long: `Expand $VAR, ${VAR}, ${VAR:-default}, ${VAR-default}, ${VAR:?error},
and ${VAR?error} expressions (including nested defaults like ${A:-${B}})
in a template file or stdin. Use $$ for a literal '$'.

Variables are resolved in order: -D/--define overrides, -e/--env-file files
(later files win), then the process environment. New output files written
with -o are created atomically with mode 0600.`,
	Example: `  lingbox envtmpl render config.tmpl.yaml -e .env -o config.yaml
  cat deploy.yaml.tmpl | lingbox envtmpl render --strict
  lingbox envtmpl render nginx.conf.tmpl -D PORT=8080`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		envFiles, _ := cmd.Flags().GetStringArray("env-file")
		defines, _ := cmd.Flags().GetStringArray("define")
		strict, _ := cmd.Flags().GetBool("strict")
		outFile, _ := cmd.Flags().GetString("output")

		overrides := make(map[string]string)
		for _, ef := range envFiles {
			data, err := os.ReadFile(ef)
			if err != nil {
				fmt.Fprintf(cmd.OutOrStderr(), "Error: read %s: %v\n", ef, err)
				os.Exit(1)
				return
			}
			m, err := envtmpl.ParseEnvFile(data)
			if err != nil {
				fmt.Fprintf(cmd.OutOrStderr(), "Error: parse %s: %v\n", ef, err)
				os.Exit(1)
				return
			}
			for k, v := range m {
				overrides[k] = v
			}
		}
		for _, d := range defines {
			k, v, ok := strings.Cut(d, "=")
			if !ok || strings.TrimSpace(k) == "" {
				fmt.Fprintf(cmd.OutOrStderr(), "Error: invalid -D value %q (expected KEY=VALUE)\n", d)
				os.Exit(1)
				return
			}
			overrides[strings.TrimSpace(k)] = v
		}

		tmplBytes, err := readInput(args)
		if err != nil {
			fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
			os.Exit(1)
			return
		}

		lookup := func(name string) (string, bool) {
			if v, ok := overrides[name]; ok {
				return v, true
			}
			return os.LookupEnv(name)
		}

		rendered, err := envtmpl.Render(string(tmplBytes), lookup, strict)
		if err != nil {
			fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
			os.Exit(1)
			return
		}

		if outFile != "" && outFile != "-" {
			if err := writeFileAtomicSecure(outFile, []byte(rendered)); err != nil {
				fmt.Fprintf(cmd.OutOrStderr(), "Error: write %s: %v\n", outFile, err)
				os.Exit(1)
				return
			}
			return
		}
		fmt.Fprint(cmd.OutOrStdout(), rendered)
	},
}

func writeFileAtomicSecure(path string, data []byte) error {
	target := path
	if linfo, err := os.Lstat(path); err == nil && linfo.Mode()&os.ModeSymlink != 0 {
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			target = resolved
		} else if linkDest, rerr := os.Readlink(path); rerr == nil {
			if filepath.IsAbs(linkDest) {
				target = linkDest
			} else {
				target = filepath.Join(filepath.Dir(path), linkDest)
			}
		}
	}

	mode := os.FileMode(0o600)
	if info, err := os.Stat(target); err == nil {
		mode = info.Mode().Perm()
	}
	dir := filepath.Dir(target)
	tmp, err := os.CreateTemp(dir, ".lingbox-envtmpl-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		return err
	}
	cleanup = false
	return nil
}

var envtmplDiffCmd = &cobra.Command{
	Use:   "diff <file1> <file2>",
	Short: "Compare two .env files for missing, extra, and changed keys",
	Long: `Compare two .env files (for example .env.example vs .env) and report
keys missing in the second file, extra keys, and modified values.
Sensitive values and embedded URL credentials are masked unless --unmask is set.

Exits with status 0 when matching, or 1 when differences exist (in --json mode,
exits 0 and reports status in the JSON envelope).`,
	Example: `  lingbox envtmpl diff .env.example .env
  lingbox envtmpl diff .env.example .env --keys-only
  lingbox envtmpl diff .env.staging .env.prod --json`,
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		keysOnly, _ := cmd.Flags().GetBool("keys-only")
		unmask, _ := cmd.Flags().GetBool("unmask")
		asJSON, _ := cmd.Flags().GetBool("json")

		b1, err := os.ReadFile(args[0])
		if err != nil {
			reportEnvtmplError(cmd, "envtmpl diff", asJSON, err, 2)
			return
		}
		b2, err := os.ReadFile(args[1])
		if err != nil {
			reportEnvtmplError(cmd, "envtmpl diff", asJSON, err, 2)
			return
		}
		m1, err := envtmpl.ParseEnvFile(b1)
		if err != nil {
			reportEnvtmplError(cmd, "envtmpl diff", asJSON, fmt.Errorf("%s: %w", args[0], err), 2)
			return
		}
		m2, err := envtmpl.ParseEnvFile(b2)
		if err != nil {
			reportEnvtmplError(cmd, "envtmpl diff", asJSON, fmt.Errorf("%s: %w", args[1], err), 2)
			return
		}

		d := envtmpl.Diff(m1, m2)
		if keysOnly {
			d.Changed = nil
		} else if !unmask {
			for i := range d.Changed {
				d.Changed[i].Old = envtmpl.MaskValue(d.Changed[i].Key, d.Changed[i].Old)
				d.Changed[i].New = envtmpl.MaskValue(d.Changed[i].Key, d.Changed[i].New)
			}
		}

		var b strings.Builder
		if !d.HasDiff(keysOnly) {
			b.WriteString("no differences")
		} else {
			for _, k := range d.Missing {
				fmt.Fprintf(&b, "- %s (missing in %s)\n", k, args[1])
			}
			for _, k := range d.Extra {
				fmt.Fprintf(&b, "+ %s (extra in %s)\n", k, args[1])
			}
			for _, c := range d.Changed {
				fmt.Fprintf(&b, "~ %s: %q -> %q\n", c.Key, c.Old, c.New)
			}
		}
		text := strings.TrimRight(b.String(), "\n")
		if asJSON {
			_ = writeResult(cmd.OutOrStdout(), "envtmpl diff", text, text, d)
			return
		}
		fmt.Fprintln(cmd.OutOrStdout(), text)
		if d.HasDiff(keysOnly) {
			os.Exit(1)
		}
	},
}

var envtmplShowCmd = &cobra.Command{
	Use:   "show [env-file]",
	Short: "Print environment variables with automatic secret masking",
	Long: `Print the current process environment (or a .env file) sorted by key,
automatically masking values whose keys look like secrets (SECRET, TOKEN,
PASSWORD, API_KEY, AUTH, DSN, CONNECTION_STRING, etc.) and redacting embedded
URL credentials (e.g. DATABASE_URL=postgres://user:pass@host/db).`,
	Example: `  lingbox envtmpl show
  lingbox envtmpl show -g DB_
  lingbox envtmpl show .env --unmask
  lingbox envtmpl show --json`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		grepStr, _ := cmd.Flags().GetString("grep")
		unmask, _ := cmd.Flags().GetBool("unmask")
		asJSON, _ := cmd.Flags().GetBool("json")

		vars := make(map[string]string)
		if len(args) == 1 {
			data, err := os.ReadFile(args[0])
			if err != nil {
				reportEnvtmplError(cmd, "envtmpl show", asJSON, err, 1)
				return
			}
			vars, err = envtmpl.ParseEnvFile(data)
			if err != nil {
				reportEnvtmplError(cmd, "envtmpl show", asJSON, err, 1)
				return
			}
		} else {
			for _, kv := range os.Environ() {
				if k, v, ok := strings.Cut(kv, "="); ok {
					vars[k] = v
				}
			}
		}

		grepLower := strings.ToLower(grepStr)
		keys := make([]string, 0, len(vars))
		for k := range vars {
			if grepLower != "" && !strings.Contains(strings.ToLower(k), grepLower) {
				continue
			}
			keys = append(keys, k)
		}
		slices.Sort(keys)

		outMap := make(map[string]string, len(keys))
		var b strings.Builder
		for _, k := range keys {
			v := vars[k]
			if !unmask {
				v = envtmpl.MaskValue(k, v)
			}
			outMap[k] = v
			fmt.Fprintf(&b, "%s=%s\n", k, v)
		}
		text := strings.TrimRight(b.String(), "\n")
		if asJSON {
			_ = writeResult(cmd.OutOrStdout(), "envtmpl show", text, text, outMap)
			return
		}
		if text != "" {
			fmt.Fprintln(cmd.OutOrStdout(), text)
		}
	},
}

func reportEnvtmplError(cmd *cobra.Command, tool string, asJSON bool, err error, code int) {
	if asJSON {
		_ = writeErrorResult(cmd.OutOrStdout(), tool, err)
		return
	}
	fmt.Fprintf(cmd.OutOrStderr(), "Error: %v\n", err)
	os.Exit(code)
}

func init() {
	envtmplRenderCmd.Flags().StringArrayP("env-file", "e", nil, "Load variables from a .env file (repeatable)")
	envtmplRenderCmd.Flags().StringArrayP("define", "D", nil, "Define or override a variable as KEY=VALUE (repeatable)")
	envtmplRenderCmd.Flags().Bool("strict", false, "Fail if any referenced variable is unset")
	envtmplRenderCmd.Flags().StringP("output", "o", "", "Write rendered output atomically to file (mode 0600 for new files)")

	envtmplDiffCmd.Flags().Bool("keys-only", false, "Only check missing/extra keys; ignore value changes")
	envtmplDiffCmd.Flags().Bool("unmask", false, "Show unmasked secret values in diff output")
	envtmplDiffCmd.Flags().Bool("json", false, "Output a machine-readable JSON result envelope")

	envtmplShowCmd.Flags().StringP("grep", "g", "", "Filter keys by case-insensitive substring")
	envtmplShowCmd.Flags().Bool("unmask", false, "Do not mask sensitive variable values")
	envtmplShowCmd.Flags().Bool("json", false, "Output a machine-readable JSON result envelope")

	envtmplCmd.AddCommand(envtmplRenderCmd)
	envtmplCmd.AddCommand(envtmplDiffCmd)
	envtmplCmd.AddCommand(envtmplShowCmd)
	rootCmd.AddCommand(envtmplCmd)
}
