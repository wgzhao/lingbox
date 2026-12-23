package ipcalc

import (
	"fmt"
	"math/big"
	"net/netip"
	"strings"
)

// IPv6Info holds the parsed and computed properties of an IPv6 CIDR block.
type IPv6Info struct {
	Address  string `json:"address"`
	Expanded string `json:"expanded"`
	Prefix   int    `json:"prefix"`
	Netmask  string `json:"netmask"`
	Network  string `json:"network"`
	First    string `json:"first"`
	Last     string `json:"last"`
	Total    string `json:"total"`
	TotalPow string `json:"total_pow"`
	Scope    string `json:"scope"`
}

// IsIPv6Spec reports whether s looks like an IPv6 address or CIDR.
func IsIPv6Spec(s string) bool {
	return strings.Contains(s, ":")
}

// CalcIPv6 parses an IPv6 address or CIDR (defaulting to /64 when no prefix
// length is given) and computes its subnet boundaries and metadata.
func CalcIPv6(spec string) (*IPv6Info, error) {
	s := strings.TrimSpace(spec)
	var addr netip.Addr
	var bits int
	if strings.Contains(s, "/") {
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return nil, fmt.Errorf("invalid IPv6 CIDR %q: %w", spec, err)
		}
		if !p.Addr().Is6() || p.Addr().Is4In6() {
			return nil, fmt.Errorf("%q is not an IPv6 CIDR", spec)
		}
		addr = p.Addr()
		bits = p.Bits()
	} else {
		a, err := netip.ParseAddr(s)
		if err != nil {
			return nil, fmt.Errorf("invalid IPv6 address %q: %w", spec, err)
		}
		if !a.Is6() || a.Is4In6() {
			return nil, fmt.Errorf("%q is not an IPv6 address", spec)
		}
		addr = a
		bits = 64
	}

	prefix := netip.PrefixFrom(addr, bits).Masked()
	first := prefix.Addr()
	last := prefixLastAddr(prefix)
	mask := ipv6MaskAddr(bits)

	hostBits := 128 - bits
	total := new(big.Int).Lsh(big.NewInt(1), uint(hostBits))

	return &IPv6Info{
		Address:  addr.String(),
		Expanded: expandIPv6(addr),
		Prefix:   bits,
		Netmask:  expandIPv6(mask),
		Network:  prefix.String(),
		First:    first.String(),
		Last:     last.String(),
		Total:    total.String(),
		TotalPow: fmt.Sprintf("2^%d", hostBits),
		Scope:    ipv6Scope(addr),
	}, nil
}

// Render formats IPv6Info as an aligned key-value summary.
func (v *IPv6Info) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Address:   %s\n", v.Address)
	fmt.Fprintf(&b, "Expanded:  %s\n", v.Expanded)
	fmt.Fprintf(&b, "Netmask:   %s = %d\n", v.Netmask, v.Prefix)
	fmt.Fprintf(&b, "Network:   %s\n", v.Network)
	fmt.Fprintf(&b, "First:     %s\n", v.First)
	fmt.Fprintf(&b, "Last:      %s\n", v.Last)
	fmt.Fprintf(&b, "Addresses: %s (%s)\n", v.Total, v.TotalPow)
	if v.Scope != "" {
		fmt.Fprintf(&b, "Scope:     %s\n", v.Scope)
	}
	return b.String()
}

// Contains checks whether targetSpec (an IP address or CIDR) is completely
// contained within cidrSpec (an IPv4 or IPv6 CIDR).
func Contains(cidrSpec, targetSpec string) (bool, netip.Prefix, netip.Prefix, error) {
	parent, err := parseCIDRStrict(cidrSpec)
	if err != nil {
		return false, netip.Prefix{}, netip.Prefix{}, fmt.Errorf("parent CIDR: %w", err)
	}
	child, err := parseAddrOrCIDR(targetSpec)
	if err != nil {
		return false, netip.Prefix{}, netip.Prefix{}, fmt.Errorf("target: %w", err)
	}
	if parent.Addr().Is4() != child.Addr().Is4() {
		return false, parent, child, nil
	}
	contained := parent.Contains(child.Addr()) && child.Bits() >= parent.Bits()
	return contained, parent, child, nil
}

// OverlapPair describes two CIDRs that share at least one address.
type OverlapPair struct {
	A        string `json:"a"`
	B        string `json:"b"`
	Relation string `json:"relation"` // "equal", "contains", "contained_by", "overlap"
}

// FindOverlaps checks all pairs of CIDRs/IPs for overlapping address ranges.
func FindOverlaps(specs []string) ([]OverlapPair, error) {
	if len(specs) < 2 {
		return nil, fmt.Errorf("overlap check requires at least 2 CIDR/IP arguments")
	}
	prefixes := make([]netip.Prefix, len(specs))
	for i, s := range specs {
		p, err := parseAddrOrCIDR(s)
		if err != nil {
			return nil, fmt.Errorf("argument %q: %w", s, err)
		}
		prefixes[i] = p.Masked()
	}

	var pairs []OverlapPair
	for i := 0; i < len(prefixes); i++ {
		for j := i + 1; j < len(prefixes); j++ {
			a, b := prefixes[i], prefixes[j]
			if !a.Overlaps(b) {
				continue
			}
			rel := "overlap"
			switch {
			case a == b:
				rel = "equal"
			case a.Contains(b.Addr()) && b.Bits() > a.Bits():
				rel = "contains"
			case b.Contains(a.Addr()) && a.Bits() > b.Bits():
				rel = "contained_by"
			}
			pairs = append(pairs, OverlapPair{
				A:        a.String(),
				B:        b.String(),
				Relation: rel,
			})
		}
	}
	return pairs, nil
}

// SplitPrefix splits an IPv4 or IPv6 CIDR into equal-sized subnets of length
// targetBits, returning up to limit subnets along with the total subnet count.
func SplitPrefix(cidrSpec string, targetBits, limit int) ([]netip.Prefix, *big.Int, error) {
	parent, err := parseCIDRStrict(cidrSpec)
	if err != nil {
		return nil, nil, err
	}
	parent = parent.Masked()
	maxBits := parent.Addr().BitLen()
	if targetBits <= parent.Bits() || targetBits > maxBits {
		return nil, nil, fmt.Errorf("target prefix /%d must be greater than /%d and at most /%d", targetBits, parent.Bits(), maxBits)
	}
	if limit <= 0 {
		limit = 256
	}

	diff := targetBits - parent.Bits()
	total := new(big.Int).Lsh(big.NewInt(1), uint(diff))

	count := limit
	if total.IsInt64() && total.Int64() < int64(count) {
		count = int(total.Int64())
	}

	step := new(big.Int).Lsh(big.NewInt(1), uint(maxBits-targetBits))
	cur := addrToBigInt(parent.Addr())
	is6 := parent.Addr().Is6()

	out := make([]netip.Prefix, 0, count)
	for i := 0; i < count; i++ {
		addr := bigIntToAddr(cur, is6)
		out = append(out, netip.PrefixFrom(addr, targetBits))
		cur = new(big.Int).Add(cur, step)
	}
	return out, total, nil
}

func parseCIDRStrict(s string) (netip.Prefix, error) {
	p, err := netip.ParsePrefix(strings.TrimSpace(s))
	if err != nil {
		return netip.Prefix{}, fmt.Errorf("invalid CIDR %q: %w", s, err)
	}
	return p.Masked(), nil
}

func parseAddrOrCIDR(s string) (netip.Prefix, error) {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "/") {
		return parseCIDRStrict(s)
	}
	a, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Prefix{}, fmt.Errorf("invalid IP or CIDR %q: %w", s, err)
	}
	return netip.PrefixFrom(a, a.BitLen()), nil
}

func expandIPv6(a netip.Addr) string {
	b := a.As16()
	return fmt.Sprintf("%02x%02x:%02x%02x:%02x%02x:%02x%02x:%02x%02x:%02x%02x:%02x%02x:%02x%02x",
		b[0], b[1], b[2], b[3], b[4], b[5], b[6], b[7],
		b[8], b[9], b[10], b[11], b[12], b[13], b[14], b[15])
}

func ipv6MaskAddr(bits int) netip.Addr {
	var b [16]byte
	for i := 0; i < bits && i < 128; i++ {
		b[i/8] |= 1 << (7 - uint(i%8))
	}
	return netip.AddrFrom16(b)
}

func prefixLastAddr(p netip.Prefix) netip.Addr {
	p = p.Masked()
	if p.Addr().Is4() {
		b := p.Addr().As4()
		hostBits := 32 - p.Bits()
		v := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
		if hostBits > 0 {
			v |= (uint32(1) << hostBits) - 1
		}
		return netip.AddrFrom4([4]byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)})
	}
	hostBits := 128 - p.Bits()
	first := addrToBigInt(p.Addr())
	mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(hostBits)), big.NewInt(1))
	last := new(big.Int).Or(first, mask)
	return bigIntToAddr(last, true)
}

func addrToBigInt(a netip.Addr) *big.Int {
	if a.Is4() {
		b := a.As4()
		return new(big.Int).SetBytes(b[:])
	}
	b := a.As16()
	return new(big.Int).SetBytes(b[:])
}

func bigIntToAddr(v *big.Int, is6 bool) netip.Addr {
	raw := v.Bytes()
	if !is6 {
		var b [4]byte
		copy(b[4-len(raw):], raw)
		return netip.AddrFrom4(b)
	}
	var b [16]byte
	copy(b[16-len(raw):], raw)
	return netip.AddrFrom16(b)
}

var docPrefix = netip.MustParsePrefix("2001:db8::/32")

func ipv6Scope(a netip.Addr) string {
	switch {
	case a.IsUnspecified():
		return "Unspecified (::)"
	case a.IsLoopback():
		return "Loopback (::1)"
	case a.IsMulticast():
		return "Multicast (ff00::/8)"
	case a.IsLinkLocalUnicast():
		return "Link-Local Unicast (fe80::/10)"
	case a.IsPrivate():
		return "Unique Local (fc00::/7, RFC 4193)"
	case docPrefix.Contains(a):
		return "Documentation (2001:db8::/32, RFC 3849)"
	case a.IsGlobalUnicast():
		return "Global Unicast"
	default:
		return "Special / Reserved"
	}
}
