package analyzer

import "config-analyzer/internal/config"

type Severity string

const (
	Low    Severity = "LOW"
	Medium Severity = "MEDIUM"
	High   Severity = "HIGH"
)

type Issue struct {
	Severity       Severity
	RuleName       string
	Description    string
	Recommendation string
}

type Rule interface {
	Name() string
	Check(cfg config.Config) []Issue
}
