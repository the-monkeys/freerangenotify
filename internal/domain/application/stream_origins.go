package application

import (
	"errors"
	"net"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var ErrStreamOrigin = errors.New("enter up to 50 website origins using HTTPS or local HTTP, without paths, credentials or wildcards")
var dnsLabel = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")

// An absent list retains the installation's legacy policy. An explicitly
// empty list stays empty through subsequent saves and admits no browser origin.
func (s *Settings) NormalizeStreamOrigins() error {
	normalized, err := normalizeWebsites(s.StreamOrigins)
	if err == nil {
		s.StreamOrigins = normalized
	}
	return err
}

func (s *Settings) NormalizeAPIOrigins() error {
	normalized, err := normalizeWebsites(s.APIOrigins)
	if err == nil {
		s.APIOrigins = normalized
	}
	return err
}

func normalizeWebsites(field *[]string) (*[]string, error) {
	if field == nil {
		return nil, nil
	}
	if len(*field) > 50 {
		return nil, ErrStreamOrigin
	}
	normalized := make([]string, 0, len(*field))
	for _, raw := range *field {
		origin, err := streamOrigin(strings.TrimSpace(raw))
		if err != nil {
			return nil, err
		}
		if !slices.Contains(normalized, origin) {
			normalized = append(normalized, origin)
		}
	}
	return &normalized, nil
}

func streamOrigin(raw string) (string, error) {
	if len(raw) > 300 || strings.ContainsAny(raw, "?#%") {
		return "", ErrStreamOrigin
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Host == "" || strings.HasSuffix(u.Host, ":") || (u.Path != "" && u.Path != "/") {
		return "", ErrStreamOrigin
	}
	host := strings.ToLower(u.Hostname())
	addr, ipErr := netip.ParseAddr(host)
	if u.Scheme != "https" && !(u.Scheme == "http" && (host == "localhost" || addr.IsLoopback())) {
		return "", ErrStreamOrigin
	}
	if ipErr == nil {
		host = addr.String()
	} else {
		if len(host) > 253 || strings.ContainsAny(u.Host, "[]") {
			return "", ErrStreamOrigin
		}
		labels := strings.Split(host, ".")
		for _, label := range labels {
			if !dnsLabel.MatchString(label) {
				return "", ErrStreamOrigin
			}
		}
		// Reject ambiguous numeric hostnames that browsers can rewrite as IPv4.
		last := labels[len(labels)-1]
		if strings.Trim(last, "0123456789") == "" || strings.HasPrefix(last, "0x") {
			return "", ErrStreamOrigin
		}
	}
	port := u.Port()
	if port != "" {
		p, err := strconv.ParseUint(port, 10, 16)
		if err != nil || p == 0 {
			return "", ErrStreamOrigin
		}
		port = strconv.FormatUint(p, 10)
		if u.Scheme == "https" && port == "443" || u.Scheme == "http" && port == "80" {
			port = ""
		}
	}
	if port != "" {
		host = net.JoinHostPort(host, port)
	} else if addr.Is6() {
		host = "[" + host + "]"
	}
	return u.Scheme + "://" + host, nil
}
