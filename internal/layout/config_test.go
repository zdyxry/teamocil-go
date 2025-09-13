package layout

import (
	"testing"
)

func TestParseConfig(t *testing.T) {
	cfg, err := ParseConfig("../../layout.example.yaml")
	if err != nil {
		t.Fatalf("ParseConfig failed: %v", err)
	}
	if cfg.Session.Name != "dev" {
		t.Errorf("unexpected session name: %s", cfg.Session.Name)
	}
	if len(cfg.Session.Windows) != 2 {
		t.Errorf("unexpected windows count: %d", len(cfg.Session.Windows))
	}
}
