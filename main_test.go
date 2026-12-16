package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateSecureGatewayURL(t *testing.T) {
	if err := validateSecureGatewayURL("https://gw.example.com:8000"); err != nil {
		t.Fatalf("expected valid https URL to pass, got %v", err)
	}
	for _, bad := range []string{
		"http://gw.example.com:8000",
		"ftp://gw.example.com",
		"https://",
		"",
	} {
		if err := validateSecureGatewayURL(bad); err == nil {
			t.Errorf("expected error for URL %q, got nil", bad)
		}
	}
}

func TestRedactSecret(t *testing.T) {
	if got := redactSecret("t-super-secret"); got != "<redacted>" {
		t.Errorf("redactSecret returned %q, want <redacted>", got)
	}
	if got := redactSecret(""); got != "<empty>" {
		t.Errorf("redactSecret returned %q, want <empty>", got)
	}
}

func TestSecureHTTPClientDoesNotFollowRedirects(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://other.example.com/steal", http.StatusFound)
	}))
	defer srv.Close()

	client := newSecureHTTPClient()
	resp, err := client.Get(srv.URL)
	if err != nil {
		t.Fatalf("expected 302 response without following redirect, got err: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("expected status 302, got %d", resp.StatusCode)
	}
}
