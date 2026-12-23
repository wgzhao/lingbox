package ssl

import (
	"cmp"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Target identifies a TLS endpoint to inspect.
type Target struct {
	Raw  string // original input string (e.g. "example.com:8443")
	Host string
	Port int
}

// CheckResult summarizes a single host's certificate expiry and trust status.
type CheckResult struct {
	Target     string    `json:"target"`
	Host       string    `json:"host"`
	Port       int       `json:"port"`
	Subject    string    `json:"subject,omitempty"`
	Issuer     string    `json:"issuer,omitempty"`
	NotBefore  time.Time `json:"not_before,omitempty"`
	NotAfter   time.Time `json:"not_after,omitempty"`
	DaysLeft   int       `json:"days_left"`
	Status     string    `json:"status"` // "ok", "warn", "expired", "not_yet_valid", "error"
	Trusted    bool      `json:"trusted"`
	HostnameOK bool      `json:"hostname_ok"`
	Error      string    `json:"error,omitempty"`
}

// CheckHost performs a single TLS handshake to host:port and evaluates the leaf
// certificate's expiry relative to warnDays and system trust.
func CheckHost(target Target, timeout time.Duration, warnDays int, now time.Time) CheckResult {
	res := CheckResult{
		Target: target.Raw,
		Host:   target.Host,
		Port:   target.Port,
	}
	if res.Target == "" {
		if target.Port == 443 {
			res.Target = target.Host
		} else {
			res.Target = net.JoinHostPort(target.Host, strconv.Itoa(target.Port))
		}
	}

	addr := net.JoinHostPort(target.Host, strconv.Itoa(target.Port))
	dialer := &net.Dialer{Timeout: timeout}
	conn, err := tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{
		ServerName:         target.Host,
		InsecureSkipVerify: true, // we verify chain and expiry below so expired/self-signed certs are still inspected
	})
	if err != nil {
		res.Status = "error"
		res.Error = err.Error()
		return res
	}
	defer conn.Close()

	state := conn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		res.Status = "error"
		res.Error = "server presented no certificates"
		return res
	}
	return evaluatePeerChain(res, state.PeerCertificates, warnDays, now)
}

// evaluatePeerChain populates CheckResult from a server's certificate chain.
func evaluatePeerChain(res CheckResult, chain []*x509.Certificate, warnDays int, now time.Time) CheckResult {
	leaf := chain[0]
	res.Subject = formatName(&leaf.Subject)
	res.Issuer = formatName(&leaf.Issuer)
	res.NotBefore = leaf.NotBefore
	res.NotAfter = leaf.NotAfter
	res.DaysLeft = int(math.Floor(leaf.NotAfter.Sub(now).Hours() / 24))
	res.HostnameOK = leaf.VerifyHostname(res.Host) == nil

	intermediates := x509.NewCertPool()
	for _, ic := range chain[1:] {
		intermediates.AddCert(ic)
	}
	if _, err := leaf.Verify(x509.VerifyOptions{
		DNSName:       res.Host,
		Intermediates: intermediates,
		CurrentTime:   now,
	}); err == nil {
		res.Trusted = true
	}

	switch {
	case now.Before(leaf.NotBefore):
		res.Status = "not_yet_valid"
	case now.After(leaf.NotAfter):
		res.Status = "expired"
	case warnDays > 0 && res.DaysLeft <= warnDays:
		res.Status = "warn"
	default:
		res.Status = "ok"
	}
	return res
}

// CheckHosts checks multiple targets concurrently and sorts results with
// errors/expired first, followed by soonest expiring certificates.
func CheckHosts(targets []Target, timeout time.Duration, warnDays, concurrency int, now time.Time) []CheckResult {
	if concurrency <= 0 {
		concurrency = 10
	}
	if concurrency > len(targets) && len(targets) > 0 {
		concurrency = len(targets)
	}
	results := make([]CheckResult, len(targets))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, tgt Target) {
			defer wg.Done()
			defer func() { <-sem }()
			results[idx] = CheckHost(tgt, timeout, warnDays, now)
		}(i, t)
	}
	wg.Wait()
	SortCheckResults(results)
	return results
}

// SortCheckResults orders results by urgency: error -> expired -> not_yet_valid
// -> warn -> ok, and within the same status by ascending DaysLeft then Target.
func SortCheckResults(results []CheckResult) {
	rank := func(status string) int {
		switch status {
		case "error":
			return 0
		case "expired":
			return 1
		case "not_yet_valid":
			return 2
		case "warn":
			return 3
		default:
			return 4
		}
	}
	slices.SortStableFunc(results, func(a, b CheckResult) int {
		if r := cmp.Compare(rank(a.Status), rank(b.Status)); r != 0 {
			return r
		}
		if a.Status != "error" && b.Status != "error" {
			if d := cmp.Compare(a.DaysLeft, b.DaysLeft); d != 0 {
				return d
			}
		}
		return cmp.Compare(a.Target, b.Target)
	})
}

// MatchResult describes whether a certificate and private key correspond.
type MatchResult struct {
	Matched          bool   `json:"matched"`
	Subject          string `json:"subject"`
	CertKeyAlgorithm string `json:"cert_key_algorithm"`
	CertKeyBits      int    `json:"cert_key_bits"`
	CertSPKISHA256   string `json:"cert_spki_sha256"`
	PrivKeyAlgorithm string `json:"priv_key_algorithm"`
	PrivKeyBits      int    `json:"priv_key_bits"`
	PrivSPKISHA256   string `json:"priv_spki_sha256"`
}

// MatchCertKey parses a certificate (PEM or DER) and a private key (PEM or DER)
// and reports whether their public keys match.
func MatchCertKey(certData, keyData []byte) (*MatchResult, error) {
	leaf, err := parseFirstX509(certData)
	if err != nil {
		return nil, fmt.Errorf("parse certificate: %w", err)
	}
	privPub, err := parsePrivateKeyPublic(keyData)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}

	var certBits, privBits int
	certAlgo := publicKeyDescription(leaf.PublicKey, &certBits)
	privAlgo := publicKeyDescription(privPub, &privBits)

	certFP, err := spkiSHA256(leaf.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("fingerprint certificate public key: %w", err)
	}
	privFP, err := spkiSHA256(privPub)
	if err != nil {
		return nil, fmt.Errorf("fingerprint private key: %w", err)
	}

	matched := publicKeysEqual(leaf.PublicKey, privPub)
	return &MatchResult{
		Matched:          matched,
		Subject:          formatName(&leaf.Subject),
		CertKeyAlgorithm: certAlgo,
		CertKeyBits:      certBits,
		CertSPKISHA256:   certFP,
		PrivKeyAlgorithm: privAlgo,
		PrivKeyBits:      privBits,
		PrivSPKISHA256:   privFP,
	}, nil
}

// ConvertCert converts X.509 certificate data between PEM and DER formats.
// For "der", the first certificate is encoded; for "pem", all certificates in
// the input are encoded.
func ConvertCert(data []byte, targetFormat string) ([]byte, error) {
	format := strings.ToLower(strings.TrimSpace(targetFormat))
	if format != "pem" && format != "der" {
		return nil, fmt.Errorf("unsupported target format %q (supported: pem, der)", targetFormat)
	}
	rawCerts, err := parseAllX509(data)
	if err != nil {
		return nil, err
	}
	if format == "der" {
		return rawCerts[0].Raw, nil
	}
	var out []byte
	for _, c := range rawCerts {
		out = append(out, pem.EncodeToMemory(&pem.Block{
			Type:  "CERTIFICATE",
			Bytes: c.Raw,
		})...)
	}
	return out, nil
}

func parseFirstX509(data []byte) (*x509.Certificate, error) {
	certs, err := parseAllX509(data)
	if err != nil {
		return nil, err
	}
	return certs[0], nil
}

func parseAllX509(data []byte) ([]*x509.Certificate, error) {
	var certs []*x509.Certificate
	rest := data
	foundPEM := false
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		foundPEM = true
		if block.Type != "CERTIFICATE" {
			continue
		}
		c, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse certificate in PEM block: %w", err)
		}
		certs = append(certs, c)
	}
	if foundPEM {
		if len(certs) == 0 {
			return nil, fmt.Errorf("PEM data contains no certificates")
		}
		return certs, nil
	}
	c, err := x509.ParseCertificate(data)
	if err != nil {
		return nil, fmt.Errorf("not valid PEM or DER certificate data: %w", err)
	}
	return []*x509.Certificate{c}, nil
}

func parsePrivateKeyPublic(data []byte) (crypto.PublicKey, error) {
	der := data
	rest := data
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		if strings.Contains(block.Type, "PRIVATE KEY") {
			der = block.Bytes
			break
		}
	}

	if k, err := x509.ParsePKCS8PrivateKey(der); err == nil {
		return extractPublicKey(k)
	}
	if k, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return &k.PublicKey, nil
	}
	if k, err := x509.ParseECPrivateKey(der); err == nil {
		return &k.PublicKey, nil
	}
	return nil, fmt.Errorf("unsupported or invalid private key (expected PKCS#8, PKCS#1 RSA, or SEC1 EC key)")
}

func extractPublicKey(key any) (crypto.PublicKey, error) {
	switch k := key.(type) {
	case *rsa.PrivateKey:
		return &k.PublicKey, nil
	case *ecdsa.PrivateKey:
		return &k.PublicKey, nil
	case ed25519.PrivateKey:
		return k.Public(), nil
	case crypto.Signer:
		return k.Public(), nil
	default:
		return nil, fmt.Errorf("unsupported private key type %T", key)
	}
}

func publicKeysEqual(a, b crypto.PublicKey) bool {
	type equatable interface {
		Equal(crypto.PublicKey) bool
	}
	if eq, ok := a.(equatable); ok {
		return eq.Equal(b)
	}
	return false
}

func spkiSHA256(pub crypto.PublicKey) (string, error) {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(der)
	return formatKeyID(sum[:]), nil
}
