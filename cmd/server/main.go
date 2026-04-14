package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"config-analyzer/internal/analyzer"
	"config-analyzer/internal/config"
)

type AnalyzeResponse struct {
	Issues []analyzer.Issue `json:"issues"`
}

func analyzeHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Получен запрос")

	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusBadRequest)
		return
	}
	log.Printf("Body length: %d bytes", len(body))

	format := config.DetectFormat(body)
	cfg, err := config.Parse(body, format)
	if err != nil {
		http.Error(w, "Failed to parse config: "+err.Error(), http.StatusBadRequest)
		return
	}

	issues := analyzer.Analyze(cfg)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(AnalyzeResponse{Issues: issues}); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
	log.Println("Ответ отправлен")
}

func main() {
	http.HandleFunc("/analyze", analyzeHandler)
	log.Println("HTTP-сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
