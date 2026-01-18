package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	s "github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func MainHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, fmt.Sprintf("cервер не поддерживает %s запросы", r.Method), http.StatusMethodNotAllowed)
		return
	}

	htmlBytes, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(w, "ошибка при чтении файла", http.StatusInternalServerError)
		return
	}

	w.Write(htmlBytes)
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprintf(w, fmt.Sprintf("cервер не поддерживает %s запросы", r.Method))
		return
	}

	r.ParseMultipartForm(10 << 20)

	file, handler, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "ошибка при получении файла", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "ошибка при чтении файла", http.StatusInternalServerError)
		return
	}

	converted, err := s.Determine(string(content))
	if err != nil {
		http.Error(w, "ошибка преобразования: "+err.Error(), http.StatusInternalServerError)
		return
	}

	originalExt := filepath.Ext(handler.Filename)
	if originalExt == "" {
		originalExt = ".txt"
	}

	timestamp := time.Now().UTC().Format("02-01-2006_15-04-05")
	filename := fmt.Sprintf("converted_%s%s", timestamp, originalExt)

	newFile, err := os.Create(filename)
	if err != nil {
		http.Error(w, "ошибка при создании файла", http.StatusInternalServerError)
		return
	}
	defer newFile.Close()

	_, err = newFile.WriteString(converted)
	if err != nil {
		http.Error(w, "ошибка при записи в файл", http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, converted)
}
