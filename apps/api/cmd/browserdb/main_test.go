package main

import (
	"net/url"
	"os"
	"regexp"
	"testing"
)

// The command drops a database, so both addresses must stay on the test server
// of this machine, and never name tora or tora_test.
//
// covers: AC-9
func TestAddresses_AreOnlyTheLocalBrowserDatabase(t *testing.T) {
	for _, tt := range []struct {
		name     string
		address  string
		wantPath string
	}{
		{name: "server", address: serverURL, wantPath: "/postgres"},
		{name: "browser database", address: databaseURL, wantPath: "/tora_browser"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := url.Parse(tt.address)
			if err != nil {
				t.Fatalf("parse address: %v", err)
			}
			if got.Host != "localhost:5433" {
				t.Errorf("host = %q, want localhost:5433", got.Host)
			}
			if got.Path != tt.wantPath {
				t.Errorf("database = %q, want %q", got.Path, tt.wantPath)
			}
			// Settings here win over the address: ?host= would connect elsewhere.
			if got.RawQuery != "sslmode=disable" {
				t.Errorf("settings = %q, want only sslmode=disable", got.RawQuery)
			}
		})
	}
}

// The address is written twice. If the two differ, the API of the browser test
// runs on another database than the one that was just emptied.
//
// covers: AC-9
func TestDatabaseURL_IsTheOneInPlaywrightConfig(t *testing.T) {
	config, err := os.ReadFile("../../../web/playwright.config.ts")
	if err != nil {
		t.Fatalf("read the Playwright config: %v", err)
	}

	found := regexp.MustCompile(`(?m)^const DATABASE_URL = '([^']+)'`).FindSubmatch(config)
	if found == nil {
		t.Fatal("playwright.config.ts has no DATABASE_URL constant")
	}
	if got := string(found[1]); got != databaseURL {
		t.Errorf("DATABASE_URL = %q, want %q", got, databaseURL)
	}
}
