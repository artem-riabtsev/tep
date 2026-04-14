package output

import (
	"config-analyzer/internal/analyzer"
	"fmt"
)

func Print(issues []analyzer.Issue) {
	if len(issues) == 0 {
		fmt.Println("Проблем не найдено")
		return
	}

	fmt.Println("Найденные проблемы:")
	for _, issue := range issues {
		fmt.Printf("[%s] %s\n", issue.Severity, issue.Description)
		fmt.Printf("    Рекомендация: %s\n", issue.Recommendation)
		fmt.Println()
	}
}
