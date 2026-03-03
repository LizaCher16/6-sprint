package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(w http.ResponseWriter, req *http.Request) {
	// htmlPath := "C:/Users/Богиня/Desktop/Лиза/6 sprint/6-sprint/index.html"
	// Получаем текущую директорию (откуда запущена программа)
	currentDir, err := os.Getwd()
	if err != nil {
		http.Error(w, "Ошибка определения директории", http.StatusInternalServerError)
		return
	}

	// Возможные пути к index.html
	possiblePaths := []string{
		// Если запуск из корня проекта
		filepath.Join(currentDir, "index.html"),
		// Если запуск из папки cmd/
		filepath.Join(currentDir, "../index.html"),
		// Если запуск из internal/handlers/ (маловероятно, но добавим)
		filepath.Join(currentDir, "../../index.html"),
	}

	var htmlBytes []byte
	var readErr error

	// Пробуем прочитать файл по каждому пути
	for _, path := range possiblePaths {
		htmlBytes, readErr = os.ReadFile(path)
		if readErr == nil {
			// Файл найден и прочитан
			break
		}
	}

	// Если ни один путь не сработал
	if readErr != nil {
		http.Error(w, "Файл index.html не найден", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write(htmlBytes)
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(10 << 20)
	file, _, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Ошибка получения файла: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка чтения файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
	result, err := service.DetectAndConvert(string(content))
	if err != nil {
		http.Error(w, "Ошибка конвертации: "+err.Error(), http.StatusInternalServerError)
		return
	}
	filename := time.Now().Format("2006-01-02_15-04-05") + ".txt"
	err = os.WriteFile(filename, []byte(result), 0755)
	if err != nil {
		http.Error(w, "Ошибка сохранения файла: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}
