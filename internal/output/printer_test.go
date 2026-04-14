package output

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"config-analyzer/internal/analyzer"
)

func TestPrint(t *testing.T) {
	tests := []struct {
		name     string
		issues   []analyzer.Issue
		contains []string
	}{
		{
			name:     "no issues",
			issues:   []analyzer.Issue{},
			contains: []string{"Проблем не найдено"},
		},
		{
			name: "with issues",
			issues: []analyzer.Issue{
				{Severity: analyzer.Low, Description: "test issue", Recommendation: "fix it"},
			},
			contains: []string{"Найденные проблемы", "[LOW]", "test issue", "fix it"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Перенаправляем вывод
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			Print(tt.issues)

			w.Close()
			var buf bytes.Buffer
			_, _ = buf.ReadFrom(r)
			os.Stdout = old

			output := buf.String()
			for _, want := range tt.contains {
				if !strings.Contains(output, want) {
					t.Errorf("expected output to contain %q, got %q", want, output)
				}
			}
		})
	}
}
