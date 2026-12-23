// Package dnsx implements a pure-Go DNS client (RFC 1035 wire format over UDP,
// TCP, and DoH) with multi-resolver comparison.
package dnsx

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
)

// DNS record type constants (RFC 1035 / 3596 / 2782 / 8659).
const (
	TypeA     uint16 = 1
	TypeNS    uint16 = 2
	TypeCNAME uint16 = 5
	TypeSOA   uint16 = 6
	TypePTR   uint16 = 12
	TypeMX    uint16 = 15
	TypeTXT   uint16 = 16
	TypeAAAA  uint16 = 28
	TypeSRV   uint16 = 33
	TypeCAA   uint16 = 257
)

var typeByName = map[string]uint16{
	"A":     TypeA,
	"NS":    TypeNS,
	"CNAME": TypeCNAME,
	"SOA":   TypeSOA,
	"PTR":   TypePTR,
	"MX":    TypeMX,
	"TXT":   TypeTXT,
	"AAAA":  TypeAAAA,
	"SRV":   TypeSRV,
	"CAA":   TypeCAA,
}

var nameByType = map[uint16]string{
	TypeA:     "A",
	TypeNS:    "NS",
	TypeCNAME: "CNAME",
	TypeSOA:   "SOA",
	TypePTR:   "PTR",
	TypeMX:    "MX",
	TypeTXT:   "TXT",
	TypeAAAA:  "AAAA",
	TypeSRV:   "SRV",
	TypeCAA:   "CAA",
}

// ParseRecordType converts a record type name (case-insensitive) to its QTYPE.
func ParseRecordType(name string) (uint16, error) {
	u := strings.ToUpper(strings.TrimSpace(name))
	if u == "" {
		return TypeA, nil
	}
	if t, ok := typeByName[u]; ok {
		return t, nil
	}
	return 0, fmt.Errorf("unsupported record type %q (supported: A, AAAA, CNAME, MX, TXT, NS, SOA, PTR, SRV, CAA)", name)
}

// RecordTypeName returns the canonical name for a QTYPE.
func RecordTypeName(t uint16) string {
	if n, ok := nameByType[t]; ok {
		return n
	}
	return fmt.Sprintf("TYPE%d", t)
}

// Record represents a single decoded DNS resource record.
type Record struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	TTL   uint32 `json:"ttl"`
	Value string `json:"value"`
}

// Question is a decoded DNS question entry.
type Question struct {
	Name string
	Type uint16
}

// Message is a decoded DNS response packet.
type Message struct {
	ID         uint16
	IsResponse bool
	Rcode      uint8
	Truncated  bool
	Questions  []Question
	Answers    []Record
	Authority  []Record
}

// RcodeName returns the RFC 1035 status name for a response code.
func RcodeName(rcode uint8) string {
	switch rcode {
	case 0:
		return "NOERROR"
	case 1:
		return "FORMERR"
	case 2:
		return "SERVFAIL"
	case 3:
		return "NXDOMAIN"
	case 4:
		return "NOTIMP"
	case 5:
		return "REFUSED"
	default:
		return fmt.Sprintf("RCODE(%d)", rcode)
	}
}

// ReverseAddr converts an IPv4 or IPv6 address into its in-addr.arpa / ip6.arpa
// PTR domain name. If input is not an IP address, it is returned unchanged.
func ReverseAddr(s string) string {
	addr, err := netip.ParseAddr(strings.TrimSpace(s))
	if err != nil {
		return s
	}
	if addr.Is4() {
		b := addr.As4()
		return fmt.Sprintf("%d.%d.%d.%d.in-addr.arpa", b[3], b[2], b[1], b[0])
	}
	b := addr.As16()
	var parts []string
	for i := len(b) - 1; i >= 0; i-- {
		parts = append(parts, fmt.Sprintf("%x", b[i]&0x0f), fmt.Sprintf("%x", b[i]>>4))
	}
	return strings.Join(parts, ".") + ".ip6.arpa"
}

// buildQuery encodes a single-question DNS query packet with RD=1.
func buildQuery(name string, qtype uint16) ([]byte, uint16, error) {
	var idBuf [2]byte
	_, _ = rand.Read(idBuf[:])
	id := binary.BigEndian.Uint16(idBuf[:])

	qname, err := encodeDomainName(name)
	if err != nil {
		return nil, 0, err
	}

	pkt := make([]byte, 12+len(qname)+4)
	binary.BigEndian.PutUint16(pkt[0:2], id)
	binary.BigEndian.PutUint16(pkt[2:4], 0x0100) // standard query, RD=1
	binary.BigEndian.PutUint16(pkt[4:6], 1)      // QDCOUNT = 1
	copy(pkt[12:], qname)
	off := 12 + len(qname)
	binary.BigEndian.PutUint16(pkt[off:off+2], qtype)
	binary.BigEndian.PutUint16(pkt[off+2:off+4], 1) // QCLASS = IN
	return pkt, id, nil
}

func encodeDomainName(name string) ([]byte, error) {
	s := strings.TrimSpace(name)
	if s == "" {
		return nil, fmt.Errorf("empty domain name")
	}
	if s == "." {
		return []byte{0}, nil
	}
	s = strings.TrimSuffix(s, ".")
	labels := strings.Split(s, ".")
	var out []byte
	for _, lbl := range labels {
		if len(lbl) == 0 || len(lbl) > 63 {
			return nil, fmt.Errorf("invalid domain label %q in %q", lbl, name)
		}
		for i := 0; i < len(lbl); i++ {
			c := lbl[i]
			if c <= 0x20 || c >= 0x7F {
				return nil, fmt.Errorf("invalid character in domain %q (use ASCII/punycode)", name)
			}
		}
		out = append(out, byte(len(lbl)))
		out = append(out, lbl...)
	}
	out = append(out, 0)
	if len(out) > 255 {
		return nil, fmt.Errorf("domain name %q exceeds 255-byte DNS wire limit", name)
	}
	return out, nil
}

// parseResponse decodes an RFC 1035 DNS response wire message.
func parseResponse(pkt []byte) (*Message, error) {
	if len(pkt) < 12 {
		return nil, fmt.Errorf("DNS response too short (%d bytes)", len(pkt))
	}
	id := binary.BigEndian.Uint16(pkt[0:2])
	flags := binary.BigEndian.Uint16(pkt[2:4])
	qdCount := int(binary.BigEndian.Uint16(pkt[4:6]))
	anCount := int(binary.BigEndian.Uint16(pkt[6:8]))
	nsCount := int(binary.BigEndian.Uint16(pkt[8:10]))

	if flags&0x8000 == 0 {
		return nil, fmt.Errorf("DNS packet is a query, not a response (QR=0)")
	}

	msg := &Message{
		ID:         id,
		IsResponse: true,
		Rcode:      uint8(flags & 0x000F),
		Truncated:  flags&0x0200 != 0,
	}

	off := 12
	for i := 0; i < qdCount; i++ {
		var qname string
		var err error
		qname, off, err = decodeDomainName(pkt, off, len(pkt))
		if err != nil {
			return nil, fmt.Errorf("decode question %d: %w", i, err)
		}
		if off+4 > len(pkt) {
			return nil, fmt.Errorf("truncated question section")
		}
		qtype := binary.BigEndian.Uint16(pkt[off : off+2])
		msg.Questions = append(msg.Questions, Question{Name: qname, Type: qtype})
		off += 4
	}

	for i := 0; i < anCount; i++ {
		rec, nextOff, err := decodeRR(pkt, off)
		if err != nil {
			return nil, fmt.Errorf("decode answer %d: %w", i, err)
		}
		msg.Answers = append(msg.Answers, rec)
		off = nextOff
	}
	for i := 0; i < nsCount; i++ {
		rec, nextOff, err := decodeRR(pkt, off)
		if err != nil {
			break // non-fatal for authority section
		}
		msg.Authority = append(msg.Authority, rec)
		off = nextOff
	}
	return msg, nil
}

func decodeRR(pkt []byte, off int) (Record, int, error) {
	name, off, err := decodeDomainName(pkt, off, len(pkt))
	if err != nil {
		return Record{}, 0, err
	}
	if off+10 > len(pkt) {
		return Record{}, 0, fmt.Errorf("truncated RR header")
	}
	rtype := binary.BigEndian.Uint16(pkt[off : off+2])
	ttl := binary.BigEndian.Uint32(pkt[off+4 : off+8])
	rdLen := int(binary.BigEndian.Uint16(pkt[off+8 : off+10]))
	off += 10
	if off+rdLen > len(pkt) {
		return Record{}, 0, fmt.Errorf("truncated RDATA (need %d bytes)", rdLen)
	}
	val, err := decodeRDATA(pkt, off, rdLen, rtype)
	if err != nil {
		return Record{}, 0, err
	}
	return Record{
		Name:  name,
		Type:  RecordTypeName(rtype),
		TTL:   ttl,
		Value: val,
	}, off + rdLen, nil
}

func decodeRDATA(pkt []byte, off, rdLen int, rtype uint16) (string, error) {
	end := off + rdLen
	raw := pkt[off:end]
	switch rtype {
	case TypeA:
		if rdLen != 4 {
			return "", fmt.Errorf("invalid A record length %d", rdLen)
		}
		return net.IP(raw).String(), nil
	case TypeAAAA:
		if rdLen != 16 {
			return "", fmt.Errorf("invalid AAAA record length %d", rdLen)
		}
		return net.IP(raw).String(), nil
	case TypeCNAME, TypeNS, TypePTR:
		name, _, err := decodeDomainName(pkt, off, end)
		return name, err
	case TypeMX:
		if rdLen < 3 {
			return "", fmt.Errorf("invalid MX record length %d", rdLen)
		}
		pref := binary.BigEndian.Uint16(raw[0:2])
		exch, _, err := decodeDomainName(pkt, off+2, end)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%d %s", pref, exch), nil
	case TypeTXT:
		var chunks []string
		for i := 0; i < rdLen; {
			l := int(raw[i])
			i++
			if i+l > rdLen {
				return "", fmt.Errorf("truncated TXT chunk")
			}
			chunks = append(chunks, string(raw[i:i+l]))
			i += l
		}
		return strings.Join(chunks, ""), nil
	case TypeSOA:
		mname, next, err := decodeDomainName(pkt, off, end)
		if err != nil {
			return "", err
		}
		rname, next, err := decodeDomainName(pkt, next, end)
		if err != nil {
			return "", err
		}
		if next+20 > end {
			return "", fmt.Errorf("truncated SOA record")
		}
		serial := binary.BigEndian.Uint32(pkt[next : next+4])
		refresh := binary.BigEndian.Uint32(pkt[next+4 : next+8])
		retry := binary.BigEndian.Uint32(pkt[next+8 : next+12])
		expire := binary.BigEndian.Uint32(pkt[next+12 : next+16])
		minimum := binary.BigEndian.Uint32(pkt[next+16 : next+20])
		return fmt.Sprintf("%s %s %d %d %d %d %d", mname, rname, serial, refresh, retry, expire, minimum), nil
	case TypeSRV:
		if rdLen < 7 {
			return "", fmt.Errorf("invalid SRV record length %d", rdLen)
		}
		prio := binary.BigEndian.Uint16(raw[0:2])
		weight := binary.BigEndian.Uint16(raw[2:4])
		port := binary.BigEndian.Uint16(raw[4:6])
		target, _, err := decodeDomainName(pkt, off+6, end)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%d %d %d %s", prio, weight, port, target), nil
	case TypeCAA:
		if rdLen < 3 {
			return "", fmt.Errorf("invalid CAA record length %d", rdLen)
		}
		flags := raw[0]
		tagLen := int(raw[1])
		if 2+tagLen > rdLen {
			return "", fmt.Errorf("truncated CAA record")
		}
		tag := string(raw[2 : 2+tagLen])
		val := string(raw[2+tagLen:])
		return fmt.Sprintf("%d %s %q", flags, tag, val), nil
	default:
		return fmt.Sprintf("0x%x", raw), nil
	}
}

// decodeDomainName reads a DNS name starting at off. Inline bytes (before any
// compression jump) are bounded by inlineLimit to prevent RDATA overreads.
func decodeDomainName(pkt []byte, off, inlineLimit int) (string, int, error) {
	var labels []string
	origNext := -1
	jumped := 0
	limit := inlineLimit
	for {
		if off >= limit || off >= len(pkt) {
			return "", 0, fmt.Errorf("domain name out of bounds")
		}
		length := int(pkt[off])
		if length == 0 {
			off++
			break
		}
		if length&0xC0 == 0xC0 {
			if off+1 >= limit || off+1 >= len(pkt) {
				return "", 0, fmt.Errorf("truncated compression pointer")
			}
			ptr := int(binary.BigEndian.Uint16(pkt[off:off+2]) & 0x3FFF)
			if ptr >= len(pkt) {
				return "", 0, fmt.Errorf("compression pointer out of bounds")
			}
			if origNext < 0 {
				origNext = off + 2
			}
			off = ptr
			limit = len(pkt) // pointer jumps may reference anywhere earlier in pkt
			jumped++
			if jumped > 20 {
				return "", 0, fmt.Errorf("DNS compression pointer loop")
			}
			continue
		}
		if length&0xC0 != 0 {
			return "", 0, fmt.Errorf("invalid DNS label length byte 0x%02x", length)
		}
		off++
		if off+length > limit || off+length > len(pkt) {
			return "", 0, fmt.Errorf("domain label out of bounds")
		}
		labels = append(labels, string(pkt[off:off+length]))
		off += length
	}
	if origNext >= 0 {
		off = origNext
	}
	if len(labels) == 0 {
		return ".", off, nil
	}
	return strings.Join(labels, "."), off, nil
}

// CanonicalValues returns a sorted, deduplicated slice of answer values for
// easy comparison across resolvers.
func CanonicalValues(recs []Record) []string {
	vals := make([]string, 0, len(recs))
	for _, r := range recs {
		vals = append(vals, r.Value)
	}
	slices.Sort(vals)
	return slices.Compact(vals)
}
