package webserver

import (
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"os"
	"slices"
	"strings"

	goqrcode "github.com/skip2/go-qrcode"
	"github.com/wgzhao/lingbox/internal/imgcat"
	"golang.org/x/term"
)

// virtualIfacePrefixes matches common container, VPN, tunnel, and hypervisor
// interface names whose IPv4 addresses are usually unreachable from other
// devices on the same LAN.
var virtualIfacePrefixes = []string{
	"docker", "veth", "br-", "virbr",
	"utun", "tun", "tap", "wg", "tailscale",
	"vmnet", "vboxnet", "awdl", "llw",
	"bridge", "cni", "flannel", "calico",
}

func isVirtualInterface(name string) bool {
	lower := strings.ToLower(name)
	for _, p := range virtualIfacePrefixes {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	return false
}

func formatURL(host string, port int) string {
	return formatURLWithScheme("http", host, port)
}

func formatURLWithScheme(scheme, host string, port int) string {
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return fmt.Sprintf("%s://%s:%d/", scheme, host, port)
}

// accessURL builds the preferred reachable HTTP URL for display and QR output.
func accessURL(bind string, port int) string {
	primary, _ := accessURLs(bind, port)
	return primary
}

// accessURLs returns the preferred HTTP URL and any additional candidate URLs.
// When bind is empty or a wildcard address ("0.0.0.0", "::"), it ranks local
// IPv4 addresses using default-route lookup and virtual-interface filtering.
func accessURLs(bind string, port int) (string, []string) {
	return accessURLsWithScheme("http", bind, port)
}

func accessURLsWithScheme(scheme, bind string, port int) (string, []string) {
	if bind != "" && bind != "0.0.0.0" && bind != "::" {
		return formatURLWithScheme(scheme, bind, port), nil
	}
	ips := detectLANIPs()
	if len(ips) == 0 {
		return formatURLWithScheme(scheme, "127.0.0.1", port), nil
	}
	primary := formatURLWithScheme(scheme, ips[0], port)
	var others []string
	for _, ip := range ips[1:] {
		others = append(others, formatURLWithScheme(scheme, ip, port))
	}
	return primary, others
}

// defaultRouteIPv4 asks the OS routing table for the outbound local IPv4
// address via a UDP dial (no packets are sent over the network).
func defaultRouteIPv4() string {
	conn, err := net.Dial("udp4", "223.5.5.5:80")
	if err != nil {
		return ""
	}
	defer conn.Close()
	addr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok || addr.IP == nil {
		return ""
	}
	ip := addr.IP.To4()
	if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return ""
	}
	return ip.String()
}

// detectLANIPs returns candidate IPv4 addresses ordered from most likely to be
// reachable on the local network to least likely.
func detectLANIPs() []string {
	type ifaceIP struct {
		ip      net.IP
		virtual bool
	}

	var found []ifaceIP
	virtualByIP := make(map[string]bool)

	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			virt := isVirtualInterface(iface.Name)
			for _, addr := range addrs {
				ipNet, ok := addr.(*net.IPNet)
				if !ok {
					continue
				}
				ip := ipNet.IP.To4()
				if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
					continue
				}
				found = append(found, ifaceIP{ip: ip, virtual: virt})
				virtualByIP[ip.String()] = virt
			}
		}
	}

	// Score: lower is better.
	// 0: default-route IP on a non-virtual interface
	// 1: non-virtual private LAN IP (192.168 / 172.16-31 / 10)
	// 2: non-virtual non-private IP
	// 3: default-route IP on a virtual/tunnel interface
	// 4: other virtual/tunnel IP
	routeIP := defaultRouteIPv4()
	rank := func(c ifaceIP) int {
		s := c.ip.String()
		if !c.virtual {
			if s == routeIP {
				return 0
			}
			if c.ip.IsPrivate() {
				return 1
			}
			return 2
		}
		if s == routeIP {
			return 3
		}
		return 4
	}

	slices.SortStableFunc(found, func(a, b ifaceIP) int {
		return rank(a) - rank(b)
	})

	var result []string
	seen := make(map[string]bool)
	for _, c := range found {
		s := c.ip.String()
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	if len(result) == 0 && routeIP != "" {
		result = append(result, routeIP)
	}
	return result
}

// writeQR prints a QR code for text to w. On terminals that support inline
// images (iTerm2, WezTerm, Kitty, Ghostty, Warp, VS Code, etc.), it renders a
// pixel-exact 1:1 PNG so font metrics and line spacing never distort the
// square aspect ratio. Other terminals fall back to compact Unicode blocks.
func writeQR(w io.Writer, text string) error {
	if supportsInlineImage(w, os.Getenv) {
		if err := renderQRImage(w, text); err == nil {
			return nil
		}
	}
	qrText, err := renderQR(text)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(w, qrText)
	return err
}

// supportsInlineImage reports whether w is a terminal likely to render inline
// images via OSC 1337 or the Kitty graphics protocol.
func supportsInlineImage(w io.Writer, getenv func(string) string) bool {
	f, ok := w.(*os.File)
	if !ok || !term.IsTerminal(int(f.Fd())) {
		return false
	}
	if getenv == nil {
		getenv = os.Getenv
	}
	if getenv("KITTY_WINDOW_ID") != "" ||
		getenv("ITERM_SESSION_ID") != "" ||
		getenv("GHOSTTY_RESOURCES_DIR") != "" ||
		getenv("WEZTERM_EXECUTABLE") != "" {
		return true
	}
	switch getenv("TERM_PROGRAM") {
	case "iTerm.app", "WezTerm", "WarpTerminal", "vscode", "ghostty", "kitty", "kaku":
		return true
	default:
		return false
	}
}

// renderQRImage renders text as a 256x256 PNG inline image.
// For Kitty it delegates to imgcat; for OSC 1337 terminals (iTerm2, WezTerm,
// Ghostty, Warp, VS Code, etc.) it includes explicit name and size metadata so
// terminals do not warn about an "untitled, 0 bytes" file.
func renderQRImage(w io.Writer, text string) error {
	qr, err := goqrcode.New(text, goqrcode.Medium)
	if err != nil {
		return err
	}
	pngData, err := qr.PNG(256)
	if err != nil {
		return err
	}
	if os.Getenv("KITTY_WINDOW_ID") != "" {
		return imgcat.Display(w, pngData, imgcat.Options{Renderer: imgcat.RendererKitty})
	}
	name := base64.StdEncoding.EncodeToString([]byte("qr.png"))
	payload := base64.StdEncoding.EncodeToString(pngData)
	_, err = fmt.Fprintf(w, "\x1b]1337;File=name=%s;size=%d;inline=1:%s\x07\n", name, len(pngData), payload)
	return err
}

// renderQR renders text as a compact Unicode half-block QR code for terminals
// without inline image support.
func renderQR(text string) (string, error) {
	qr, err := goqrcode.New(text, goqrcode.Medium)
	if err != nil {
		return "", err
	}
	return qr.ToSmallString(false), nil
}
