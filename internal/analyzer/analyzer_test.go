package analyzer

import (
	"config-analyzer/internal/config"
	"testing"
)

func TestDebugLogRule(t *testing.T) {
	rule := &DebugLogRule{}
	cfg := config.Config{
		"log": map[string]interface{}{"level": "debug"},
	}
	issues := rule.Check(cfg)
	if len(issues) != 1 {
		t.Errorf("Expected 1 issue, got %d", len(issues))
	}
	if issues[0].Severity != Low {
		t.Errorf("Expected LOW, got %s", issues[0].Severity)
	}
}

func TestPlainPasswordRule(t *testing.T) {
	rule := &PlainPasswordRule{}
	cfg := config.Config{"password": "secret"}
	issues := rule.Check(cfg)
	if len(issues) != 1 {
		t.Errorf("Expected 1 issue, got %d", len(issues))
	}
}

func TestBindAllRule(t *testing.T) {
	rule := &BindAllRule{}
	cfg := config.Config{"host": "0.0.0.0"}
	issues := rule.Check(cfg)
	if len(issues) != 1 {
		t.Errorf("Expected 1 issue, got %d", len(issues))
	}
}

func TestTLSDisabledRule(t *testing.T) {
	rule := &TLSDisabledRule{}
	cfg := config.Config{"tls": map[string]interface{}{"enabled": false}}
	issues := rule.Check(cfg)
	if len(issues) != 1 {
		t.Errorf("Expected 1 issue, got %d", len(issues))
	}
}

func TestWeakAlgorithmRule(t *testing.T) {
	rule := &WeakAlgorithmRule{}

	cfg := config.Config{
		"storage": config.Config{
			"digest-algorithm": "md5",
		},
	}
	issues := rule.Check(cfg)
	if len(issues) != 1 {
		t.Errorf("MD5: Expected 1 issue, got %d", len(issues))
	}

	cfg = config.Config{
		"storage": config.Config{
			"digest-algorithm": "sha1",
		},
	}
	issues = rule.Check(cfg)
	if len(issues) != 1 {
		t.Errorf("SHA1: Expected 1 issue, got %d", len(issues))
	}

	cfg = config.Config{
		"storage": config.Config{
			"digest-algorithm": "sha256",
		},
	}
	issues = rule.Check(cfg)
	if len(issues) != 0 {
		t.Errorf("SHA256: Expected 0 issues, got %d", len(issues))
	}
}

func TestSafeConfig(t *testing.T) {
	cfg := config.Config{
		"log":     map[string]interface{}{"level": "info"},
		"host":    "127.0.0.1",
		"tls":     map[string]interface{}{"enabled": true},
		"storage": map[string]interface{}{"digest-algorithm": "sha256"},
	}
	issues := Analyze(cfg)
	if len(issues) != 0 {
		t.Errorf("Expected 0 issues, got %d", len(issues))
	}
}
