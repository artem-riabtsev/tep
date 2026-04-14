package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"config-analyzer/internal/analyzer"
	"config-analyzer/internal/config"
	"config-analyzer/internal/output"
)

func main() {
	var (
		silent    bool
		stdin     bool
		recursive bool
	)

	flag.BoolVar(&silent, "s", false, "не выходить с ошибкой при наличии проблем")
	flag.BoolVar(&silent, "silent", false, "не выходить с ошибкой при наличии проблем")
	flag.BoolVar(&stdin, "stdin", false, "прочитать конфигурацию из stdin")
	flag.BoolVar(&recursive, "r", false, "рекурсивный анализ директории")
	flag.BoolVar(&recursive, "recursive", false, "рекурсивный анализ директории")
	flag.Parse()

	if recursive && flag.NArg() >= 1 {
		root := flag.Arg(0)
		info, err := os.Stat(root)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
			os.Exit(1)
		}
		if !info.IsDir() {
			fmt.Fprintf(os.Stderr, "Ошибка: --recursive требует директорию, а не файл\n")
			os.Exit(1)
		}
		hasIssues := false
		err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext == ".json" || ext == ".yaml" || ext == ".yml" {
				fmt.Printf("\n--- Проверка %s ---\n", path)
				issues := processFile(path, true)
				if len(issues) > 0 {
					hasIssues = true
					output.Print(issues)
				}
			}
			return nil
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка при обходе директории: %v\n", err)
			os.Exit(1)
		}
		if hasIssues && !silent {
			os.Exit(1)
		}
		return
	}

	var data []byte
	var filename string
	var err error

	if stdin {
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) != 0 {
			fmt.Fprintln(os.Stderr, "Ошибка: нет данных в stdin")
			os.Exit(1)
		}
		data, err = io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка чтения stdin: %v\n", err)
			os.Exit(1)
		}
	} else {
		if flag.NArg() < 1 {
			fmt.Fprintln(os.Stderr, "Usage: analyzer [-s|--silent] [--stdin] [--recursive] <config-file>")
			os.Exit(1)
		}
		filename = flag.Arg(0)
		data, err = os.ReadFile(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка чтения файла: %v\n", err)
			os.Exit(1)
		}
	}

	issues := analyzeData(data, filename, !stdin)

	output.Print(issues)

	if len(issues) > 0 && !silent {
		os.Exit(1)
	}
}

func processFile(filename string, silentMode bool) []analyzer.Issue {
	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка чтения файла %s: %v\n", filename, err)
		return nil
	}
	return analyzeData(data, filename, true)
}

func analyzeData(data []byte, filename string, checkFilePerm bool) []analyzer.Issue {
	format := config.DetectFormat(data)
	cfg, err := config.Parse(data, format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка парсинга конфига: %v\n", err)
		return nil
	}

	issues := analyzer.Analyze(cfg)

	if checkFilePerm && filename != "" {
		info, err := os.Stat(filename)
		if err == nil {
			mode := info.Mode()
			if mode.Perm()&0777 == 0777 {
				issues = append(issues, analyzer.Issue{
					Severity:       analyzer.High,
					RuleName:       "file_permission",
					Description:    "Слишком широкие права доступа к файлу конфигурации",
					Recommendation: "Ограничьте права доступа (например, chmod 600 или 640).",
				})
			}
		}
	}

	return issues
}
