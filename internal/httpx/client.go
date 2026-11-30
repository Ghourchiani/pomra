// Package httpx — optional TLS-aware HTTP client for live Pomra calls.
// Default transport is the Go default (system roots, verify on).
package httpx

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"
)

// Options for live webhook/witness/api clients. All fields optional.
type Options struct {
	Timeout    time.Duration
	Insecure   bool   // skip TLS verify — staging/self-signed only
	CAFile     string // PEM file appended to system pool
	Redirects  int    // max redirects; 0 = default 10 via CheckRedirect helper
	UnixSocket string // if set, dial this unix socket (URLs still use http://localhost/…)
}

// New builds an *http.Client. Never mandatory — callers may pass nil Client and get defaults.
func New(opt Options) (*http.Client, error) {
	to := opt.Timeout
	if to == 0 {
		to = 5 * time.Second
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if opt.UnixSocket != "" {
		socket := opt.UnixSocket
		tr.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", socket)
		}
	}
	if opt.Insecure || opt.CAFile != "" {
		tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if opt.Insecure {
			tlsCfg.InsecureSkipVerify = true
		}
		if opt.CAFile != "" {
			pem, err := os.ReadFile(opt.CAFile)
			if err != nil {
				return nil, fmt.Errorf("httpx: tls-ca: %w", err)
			}
			pool, err := x509.SystemCertPool()
			if err != nil || pool == nil {
				pool = x509.NewCertPool()
			}
			if !pool.AppendCertsFromPEM(pem) {
				return nil, fmt.Errorf("httpx: tls-ca: no certificates parsed from %s", opt.CAFile)
			}
			tlsCfg.RootCAs = pool
		}
		tr.TLSClientConfig = tlsCfg
	}
	maxRedir := opt.Redirects
	if maxRedir == 0 {
		maxRedir = 5
	}
	return &http.Client{
		Timeout:   to,
		Transport: tr,
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) >= maxRedir {
				return fmt.Errorf("httpx: stopped after %d redirects", maxRedir)
			}
			return nil
		},
	}, nil
}
