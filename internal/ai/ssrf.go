package ai

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

var (
	// ErrInvalidEndpointURL means the supplied custom base URL failed syntax,
	// scheme or security validation.
	ErrInvalidEndpointURL = errors.New("ai: invalid endpoint URL")
	// ErrBlockedEndpointIP means the endpoint resolved to a private, loopback,
	// link-local or metadata network address blocked by SSRF policy.
	ErrBlockedEndpointIP = errors.New("ai: endpoint IP address is blocked by SSRF policy")
)

// ValidateEndpointURL enforces HTTPS for remote user-supplied endpoints and
// blocks embedded credentials or private IP literals. Loopback HTTP is only
// permitted when allowLocal is explicitly enabled (local development).
func ValidateEndpointURL(rawURL string, allowLocal bool) (string, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return "", fmt.Errorf("%w: URL is required", ErrInvalidEndpointURL)
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidEndpointURL, err)
	}
	if u.User != nil {
		return "", fmt.Errorf("%w: embedded credentials are not allowed", ErrInvalidEndpointURL)
	}
	host := strings.TrimSpace(u.Hostname())
	if host == "" {
		return "", fmt.Errorf("%w: host is required", ErrInvalidEndpointURL)
	}

	isLoopbackHost := strings.EqualFold(host, "localhost") || host == "127.0.0.1" || host == "::1"
	switch strings.ToLower(u.Scheme) {
	case "https":
		// Allowed for remote endpoints (connect-time dialer still validates IP).
	case "http":
		if !allowLocal || !isLoopbackHost {
			return "", fmt.Errorf("%w: remote endpoints must use https://", ErrInvalidEndpointURL)
		}
	default:
		return "", fmt.Errorf("%w: scheme must be https", ErrInvalidEndpointURL)
	}

	if addr, err := netip.ParseAddr(host); err == nil {
		if isBlockedIP(addr, allowLocal) {
			return "", fmt.Errorf("%w: %s", ErrBlockedEndpointIP, host)
		}
	} else if !allowLocal && isLoopbackHost {
		return "", fmt.Errorf("%w: loopback endpoints require browser-direct local execution", ErrBlockedEndpointIP)
	}

	return strings.TrimRight(u.String(), "/"), nil
}

// isBlockedIP blocks cloud metadata, link-local, RFC1918 private, CGNAT,
// multicast, unspecified and loopback addresses (loopback allowed only when
// allowLocal is explicitly true).
func isBlockedIP(addr netip.Addr, allowLocal bool) bool {
	addr = addr.Unmap()
	if !addr.IsValid() || addr.IsUnspecified() || addr.IsMulticast() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() {
		return true
	}
	if addr.IsLoopback() {
		return !allowLocal
	}
	if addr.IsPrivate() {
		return true
	}
	// Carrier-grade NAT (100.64.0.0/10, including Tailscale CGNAT).
	cgnat := netip.MustParsePrefix("100.64.0.0/10")
	if cgnat.Contains(addr) {
		return true
	}
	return false
}

// NewSSRFProtectedClient builds an http.Client whose dialer checks the resolved
// IP address right before opening the kernel socket, preventing DNS rebinding.
func NewSSRFProtectedClient(timeout time.Duration, allowLocal bool) *http.Client {
	if timeout <= 0 {
		timeout = DefaultProviderTimeout
	}
	dialer := &net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(_ string, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return fmt.Errorf("%w: malformed address", ErrBlockedEndpointIP)
			}
			addr, err := netip.ParseAddr(host)
			if err != nil {
				return fmt.Errorf("%w: invalid IP", ErrBlockedEndpointIP)
			}
			if isBlockedIP(addr, allowLocal) {
				return fmt.Errorf("%w: %s", ErrBlockedEndpointIP, host)
			}
			return nil
		},
	}
	transport := &http.Transport{
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: timeout,
		MaxIdleConnsPerHost:   8,
		IdleConnTimeout:       60 * time.Second,
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("ai: too many redirects")
			}
			_, err := ValidateEndpointURL(req.URL.String(), allowLocal)
			return err
		},
	}
}
