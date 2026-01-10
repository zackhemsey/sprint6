package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	htmlContent, err := os.ReadFile("index.html")
	if err != nil {
		log.Printf("Error reading index.html: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	_, err = w.Write(htmlContent)
	if err != nil {
		log.Printf("Error writing response %v", err)
	}
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Error getting file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Error reading file", http.StatusInternalServerError)
		return
	}

	content := string(fileBytes)
	converted, err := service.AutoDetectAndConvert(content)
	if err != nil {
		http.Error(w, "Error converting content", http.StatusInternalServerError)
		return
	}

	originalExt := filepath.Ext(header.Filename)

	timestamp := time.Now().UTC().String()

	safeTimestamp := strings.ReplaceAll(timestamp, ":", "-")
	safeTimestamp = strings.ReplaceAll(safeTimestamp, " ", "_")

	outputFilename := safeTimestamp + originalExt

	err = os.WriteFile(outputFilename, []byte(converted), 0644)
	if err != nil {
		http.Error(w, "Error saving result file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(converted))
}
