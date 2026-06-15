package photon

import (
	"testing"
)

// These tests are offline: they exercise the domain info and pure string
// functions that need no network. HTTP behaviour is covered in photon_test.go.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "photon" {
		t.Errorf("Scheme = %q, want photon", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "photon" {
		t.Errorf("Identity.Binary = %q, want photon", info.Identity.Binary)
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.BaseURL == "" {
		t.Error("BaseURL must not be empty")
	}
	if cfg.ReverseURL == "" {
		t.Error("ReverseURL must not be empty")
	}
	if cfg.Lang != "en" {
		t.Errorf("Lang = %q, want en", cfg.Lang)
	}
	if cfg.Retries <= 0 {
		t.Errorf("Retries = %d, want > 0", cfg.Retries)
	}
}
