package sudoers

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsConfiguredWithoutRuleFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sleepswitch")
	if isConfigured(path) {
		t.Fatal("missing sudoers rule must be reported as not configured")
	}
}

func TestIsConfiguredWithUnreadableRuleFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sleepswitch")
	if err := os.WriteFile(path, []byte("test rule\n"), 0); err != nil {
		t.Fatal(err)
	}
	if !isConfigured(path) {
		t.Fatal("existing sudoers rule must be reported as configured without reading it")
	}
}
