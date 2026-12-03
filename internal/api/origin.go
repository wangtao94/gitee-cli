package api

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

var ErrUntrustedOrigin = errors.New("Gitee API origin is not trusted")

type origin struct{ scheme, host, port string }

func parseOrigin(u *url.URL) (origin, error) {
	if u == nil || u.Opaque != "" || u.User != nil || u.Hostname() == "" {
		return origin{}, ErrUntrustedOrigin
	}
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	switch u.Scheme {
	case "https":
		if port == "" {
			port = "443"
		}
	case "http":
		// Only for explicitly configured local development servers.
		if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
			return origin{}, ErrUntrustedOrigin
		}
		if port == "" {
			port = "80"
		}
	default:
		return origin{}, ErrUntrustedOrigin
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return origin{}, ErrUntrustedOrigin
	}
	return origin{u.Scheme, host, strconv.Itoa(n)}, nil
}

// ValidateBaseURL binds the configured credential host to one API origin.
// An API URL or hostname flag is not authorization to add a trusted origin.
func ValidateBaseURL(baseURL, hostname string, allowed []string) error {
	u, err := url.Parse(baseURL)
	if err != nil || u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
		return ErrUntrustedOrigin
	}
	want, err := parseOrigin(u)
	if err != nil {
		return err
	}
	owner, err := url.Parse(want.scheme + "://" + hostname)
	if err != nil || owner.Path != "" || owner.ForceQuery || owner.RawQuery != "" || owner.Fragment != "" {
		return ErrUntrustedOrigin
	}
	credentialOrigin, err := parseOrigin(owner)
	if err != nil || credentialOrigin != want {
		return ErrUntrustedOrigin
	}
	if want == (origin{"https", "gitee.com", "443"}) {
		return nil
	}
	for _, entry := range allowed {
		v, err := url.Parse(entry)
		if err != nil || (v.Path != "" && v.Path != "/") || v.ForceQuery || v.RawQuery != "" || v.Fragment != "" {
			continue
		}
		if approved, err := parseOrigin(v); err == nil && approved == want {
			return nil
		}
	}
	return ErrUntrustedOrigin
}

type originTransport struct {
	base    http.RoundTripper
	allowed origin
	token   string
}

func (t originTransport) check(u *url.URL, host string) error {
	actual, err := parseOrigin(u)
	if err != nil || actual != t.allowed {
		return ErrUntrustedOrigin
	}
	if host != "" && !strings.EqualFold(host, u.Host) {
		return ErrUntrustedOrigin
	}
	return nil
}

// RoundTrip checks the final request before adding any credential. The
// original request is unchanged, so net/http cannot copy this header during
// redirects. The redirect policy independently rejects changes of origin.
func (t originTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.check(req.URL, req.Host); err != nil {
		return nil, err
	}
	if t.token == "" {
		return t.base.RoundTrip(req)
	}
	authenticated := req.Clone(req.Context())
	authenticated.Header.Set("Authorization", "token "+t.token)
	return t.base.RoundTrip(authenticated)
}
