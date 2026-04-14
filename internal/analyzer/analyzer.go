package analyzer

import (
	"fmt"
	"strings"

	"config-analyzer/internal/config"
)

type DebugLogRule struct{}

func (r *DebugLogRule) Name() string { return "debug_log" }

func (r *DebugLogRule) Check(cfg config.Config) []Issue {
	if log, ok := cfg["log"].(map[string]interface{}); ok {
		if level, ok := log["level"].(string); ok && level == "debug" {
			return []Issue{{
				Severity:       Low,
				RuleName:       r.Name(),
				Description:    "Логирование в debug-режиме",
				Recommendation: "Поменяйте режим на более избирательный (info+).",
			}}
		}
	}
	return nil
}

type PlainPasswordRule struct{}

func (r *PlainPasswordRule) Name() string { return "plain_password" }

func (r *PlainPasswordRule) Check(cfg config.Config) []Issue {
	if password, ok := cfg["password"].(string); ok && password != "" {
		return []Issue{{
			Severity:       High,
			RuleName:       r.Name(),
			Description:    "Пароль в открытом виде",
			Recommendation: "Используйте переменные окружения или секреты.",
		}}
	}
	return nil
}

type BindAllRule struct{}

func (r *BindAllRule) Name() string { return "bind_all" }

func (r *BindAllRule) Check(cfg config.Config) []Issue {
	if host, ok := cfg["host"].(string); ok && host == "0.0.0.0" {
		return []Issue{{
			Severity:       Medium,
			RuleName:       r.Name(),
			Description:    "Использование 0.0.0.0 без ограничений",
			Recommendation: "Ограничьте доступ по IP или используйте localhost.",
		}}
	}
	return nil
}

type TLSDisabledRule struct{}

func (r *TLSDisabledRule) Name() string { return "tls_disabled" }

func (r *TLSDisabledRule) Check(cfg config.Config) []Issue {
	if tls, ok := cfg["tls"].(map[string]interface{}); ok {
		if enabled, ok := tls["enabled"].(bool); ok && !enabled {
			return []Issue{{
				Severity:       High,
				RuleName:       r.Name(),
				Description:    "TLS отключён",
				Recommendation: "Включите TLS для безопасной передачи данных.",
			}}
		}
	}
	return nil
}

type WeakAlgorithmRule struct{}

func (r *WeakAlgorithmRule) Name() string { return "weak_algorithm" }

func (r *WeakAlgorithmRule) Check(cfg config.Config) []Issue {
	weakAlgos := map[string]bool{"md5": true, "sha1": true, "des": true}

	algo := config.FindValueByPath(cfg, "storage", "digest-algorithm")
	if algo == nil {
		algo = config.FindValueByPath(cfg, "security", "hash")
	}

	if s, ok := algo.(string); ok {
		low := strings.ToLower(s)
		if weakAlgos[low] {
			return []Issue{{
				Severity:       High,
				RuleName:       r.Name(),
				Description:    fmt.Sprintf("Слабый алгоритм - %s", low),
				Recommendation: "Замените на SHA-256 или более безопасный.",
			}}
		}
	}
	return nil
}

func Analyze(cfg config.Config) []Issue {
	var allIssues []Issue

	rules := []Rule{
		&DebugLogRule{},
		&PlainPasswordRule{},
		&BindAllRule{},
		&TLSDisabledRule{},
		&WeakAlgorithmRule{},
	}

	for _, rule := range rules {
		issues := rule.Check(cfg)
		allIssues = append(allIssues, issues...)
	}

	return allIssues
}
