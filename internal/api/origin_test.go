package api

import (
	"errors"
	"net/url"
	"testing"
)

func TestValidateBaseURL(t *testing.T) {
	allowed := []string{"https://enterprise.example:9443", "http://127.0.0.1:8080"}
	for _, tc := range []struct {
		name, base, host string
		ok               bool
	}{
		{"official", DefaultBaseURL, "gitee.com", true},
		{"official normalized", "https://GITEE.COM:443/api/v5", "gitee.com", true},
		{"enterprise", "https://enterprise.example:9443/api/v5", "enterprise.example:9443", true},
		{"local dev", "http://127.0.0.1:8080/api/v5", "127.0.0.1:8080", true},
		{"unlisted", "https://other.example/api/v5", "other.example", false},
		{"wrong credential host", "https://enterprise.example:9443/api/v5", "gitee.com", false},
		{"different port", "https://enterprise.example/api/v5", "enterprise.example", false},
		{"cleartext external", "http://enterprise.example:9443/api/v5", "enterprise.example:9443", false},
		{"not an API base", "/user", "gitee.com", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateBaseURL(tc.base, tc.host, allowed)
			if tc.ok && err != nil || !tc.ok && !errors.Is(err, ErrUntrustedOrigin) {
				t.Fatalf("ValidateBaseURL: got %v; want allowed=%t", err, tc.ok)
			}
		})
	}
}

func TestOriginPolicyForFinalRequest(t *testing.T) {
	policy := originTransport{allowed: origin{"https", "gitee.com", "443"}}
	for _, tc := range []struct {
		u    url.URL
		host string
		ok   bool
	}{
		{url.URL{Scheme: "https", Host: "gitee.com", Path: "/api/v5/user"}, "", true},
		{url.URL{Scheme: "https", Host: "gitee.com:443"}, "gitee.com:443", true},
		{url.URL{Scheme: "https", Host: "other.example"}, "", false},
		{url.URL{Scheme: "https", Host: "gitee.com:8443"}, "", false},
		{url.URL{Scheme: "https", Host: "gitee.com"}, "other.example", false},
		{url.URL{Scheme: "http", Host: "gitee.com"}, "", false},
	} {
		err := policy.check(&tc.u, tc.host)
		if (err == nil) != tc.ok {
			t.Errorf("check(%s, %s) = %v; want allowed=%t", &tc.u, tc.host, err, tc.ok)
		}
	}
}
