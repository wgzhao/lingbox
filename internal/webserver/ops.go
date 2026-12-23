package webserver

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// EchoOptions configures EchoHandler (webhook / request inspection mode).
type EchoOptions struct {
	Status int           // HTTP status code to return (default 200)
	Delay  time.Duration // optional artificial response delay
	Out    io.Writer     // where incoming request dumps are written
}

const maxEchoBodyBytes = 10 << 20 // 10 MiB

// EchoHandler returns an http.Handler that dumps every incoming request's
// method, path, query, headers, and body to opts.Out and replies with a JSON
// echo payload.
func EchoHandler(opts EchoOptions) http.Handler {
	status := opts.Status
	if status < 100 || status > 599 {
		status = http.StatusOK
	}
	var mu sync.Mutex
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if opts.Delay > 0 {
			timer := time.NewTimer(opts.Delay)
			select {
			case <-timer.C:
			case <-r.Context().Done():
				timer.Stop()
				return
			}
		}

		bodyBytes, _ := io.ReadAll(io.LimitReader(r.Body, maxEchoBodyBytes))
		r.Body.Close()

		headers := make(map[string]string, len(r.Header))
		keys := make([]string, 0, len(r.Header))
		for k, v := range r.Header {
			headers[k] = strings.Join(v, ", ")
			keys = append(keys, k)
		}
		slices.Sort(keys)

		if opts.Out != nil {
			var b strings.Builder
			fmt.Fprintf(&b, "\n=== [%s] %s %s (from %s) ===\n",
				time.Now().Format("2006-01-02 15:04:05"), r.Method, r.URL.RequestURI(), r.RemoteAddr)
			if len(keys) > 0 {
				b.WriteString("Headers:\n")
				for _, k := range keys {
					fmt.Fprintf(&b, "  %s: %s\n", k, headers[k])
				}
			}
			if len(bodyBytes) > 0 {
				fmt.Fprintf(&b, "Body (%d bytes):\n", len(bodyBytes))
				if json.Valid(bodyBytes) {
					var pretty bytes.Buffer
					if json.Indent(&pretty, bodyBytes, "", "  ") == nil {
						b.Write(pretty.Bytes())
						b.WriteByte('\n')
					} else {
						b.Write(bodyBytes)
						b.WriteByte('\n')
					}
				} else {
					b.Write(bodyBytes)
					if bodyBytes[len(bodyBytes)-1] != '\n' {
						b.WriteByte('\n')
					}
				}
			}
			mu.Lock()
			_, _ = io.WriteString(opts.Out, b.String())
			mu.Unlock()
		}

		resp := struct {
			Method     string              `json:"method"`
			Path       string              `json:"path"`
			Query      map[string][]string `json:"query,omitempty"`
			Headers    map[string]string   `json:"headers"`
			Body       string              `json:"body,omitempty"`
			RemoteAddr string              `json:"remote_addr"`
		}{
			Method:     r.Method,
			Path:       r.URL.Path,
			Query:      r.URL.Query(),
			Headers:    headers,
			Body:       string(bodyBytes),
			RemoteAddr: r.RemoteAddr,
		}
		payload, _ := json.MarshalIndent(resp, "", "  ")
		payload = append(payload, '\n')
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(status)
		_, _ = w.Write(payload)
	})
}

// BasicAuth wraps next with HTTP Basic Authentication using "user:pass".
func BasicAuth(next http.Handler, cred string) (http.Handler, error) {
	user, pass, ok := strings.Cut(cred, ":")
	if !ok || user == "" {
		return nil, fmt.Errorf("invalid --auth format %q (expected user:password)", cred)
	}
	wantUser := []byte(user)
	wantPass := []byte(pass)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, hasAuth := r.BasicAuth()
		uOK := subtle.ConstantTimeCompare([]byte(u), wantUser) == 1
		pOK := subtle.ConstantTimeCompare([]byte(p), wantPass) == 1
		if !hasAuth || !uOK || !pOK {
			w.Header().Set("WWW-Authenticate", `Basic realm="lingbox"`)
			sendError(w, http.StatusUnauthorized, "Authentication required.")
			return
		}
		next.ServeHTTP(w, r)
	}), nil
}

// generateSelfSignedTLS creates an ephemeral ECDSA P-256 self-signed TLS
// configuration valid for localhost, loopback, bind IP, and detected LAN IPs.
func generateSelfSignedTLS(bind string) (*tls.Config, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate TLS key: %w", err)
	}
	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return nil, fmt.Errorf("generate TLS serial: %w", err)
	}

	ips := []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}
	seen := map[string]bool{"127.0.0.1": true, "::1": true}
	addIP := func(s string) {
		if ip := net.ParseIP(s); ip != nil && !seen[ip.String()] {
			seen[ip.String()] = true
			ips = append(ips, ip)
		}
	}
	if bind != "" && bind != "0.0.0.0" && bind != "::" {
		addIP(bind)
	} else {
		for _, lan := range detectLANIPs() {
			addIP(lan)
		}
	}

	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   "lingbox self-signed",
			Organization: []string{"lingbox"},
		},
		NotBefore:             now.Add(-time.Minute),
		NotAfter:              now.Add(7 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{"localhost"},
		IPAddresses:           ips,
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, fmt.Errorf("create self-signed certificate: %w", err)
	}
	cert := tls.Certificate{
		Certificate: [][]byte{der},
		PrivateKey:  key,
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}, nil
}
