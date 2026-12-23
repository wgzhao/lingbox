package shell

import (
	"fmt"
	"strings"
)

// Alias maps a short shell alias name to a lingbox subcommand.
type Alias struct {
	Name    string
	Command string
}

// SubcommandAliases defines the short aliases installed for lingbox's
// functional subcommands. All names carry the `lb` prefix to avoid shadowing
// system commands (date, base64, convert, hash, etc.).
var SubcommandAliases = []Alias{
	{Name: "lbbase", Command: "base"},
	{Name: "lbb64", Command: "base64"},
	{Name: "lbbc", Command: "bcrypt"},
	{Name: "lbbmi", Command: "bmi"},
	{Name: "lbcn", Command: "cnnum"},
	{Name: "lbcol", Command: "color"},
	{Name: "lbconv", Command: "convert"},
	{Name: "lbcp", Command: "copy"},
	{Name: "lbcron", Command: "cron"},
	{Name: "lbdate", Command: "date"},
	{Name: "lbdbf", Command: "dbf"},
	{Name: "lbdns", Command: "dns"},
	{Name: "lbenv", Command: "envtmpl"},
	{Name: "lbhash", Command: "hash"},
	{Name: "lbbench", Command: "httpbench"},
	{Name: "lbid", Command: "idcard"},
	{Name: "lbimg", Command: "imgcat"},
	{Name: "lbipc", Command: "ipcalc"},
	{Name: "lbip", Command: "ipgeo"},
	{Name: "lbjson", Command: "json"},
	{Name: "lbjwt", Command: "jwt"},
	{Name: "lblog", Command: "logview"},
	{Name: "lbotp", Command: "otp"},
	{Name: "lbpwd", Command: "password"},
	{Name: "lbplate", Command: "plate"},
	{Name: "lbports", Command: "ports"},
	{Name: "lbprobe", Command: "probe"},
	{Name: "lbqr", Command: "qrcode"},
	{Name: "lbqrd", Command: "qrdecode"},
	{Name: "lbsdiff", Command: "sdiff"},
	{Name: "lbssl", Command: "ssl"},
	{Name: "lbtxt", Command: "text"},
	{Name: "lbuni", Command: "unicode"},
	{Name: "lburl", Command: "url"},
	{Name: "lbuuid", Command: "uuid"},
	{Name: "lbws", Command: "webserver"},
}

// RenderAliases renders all subcommand alias definitions for shell.
func RenderAliases(shell string) string {
	var b strings.Builder
	for _, a := range SubcommandAliases {
		switch shell {
		case Fish:
			fmt.Fprintf(&b, "alias %s 'lingbox %s'\n", a.Name, a.Command)
		default:
			fmt.Fprintf(&b, "alias %s='lingbox %s'\n", a.Name, a.Command)
		}
	}
	return b.String()
}

// FormatAliasTable returns a human-readable table of all subcommand aliases.
func FormatAliasTable() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-10s %s\n", "ALIAS", "COMMAND")
	fmt.Fprintf(&b, "%-10s %s\n", "lb", "lingbox")
	for _, a := range SubcommandAliases {
		fmt.Fprintf(&b, "%-10s lingbox %s\n", a.Name, a.Command)
	}
	return b.String()
}
