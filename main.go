package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// shortenerRequest — тело запроса на сокращение URL.
type shortenerRequest struct {
	URL string `json:"url"`
}

// shortenerResponse — ответ на успешное сокращение URL.
type shortenerResponse struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

// shortenHandler обрабатывает POST /shorten: принимает длинный URL и
// возвращает его короткий идентификатор.
func shortenHandler(shortener *URLShortener) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Допускаем только метод POST.
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Разбор тела запроса.
		var req shortenerRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		// Сокращение URL через бизнес-логику.
		shortID, err := shortener.Shorten(req.URL)
		if err != nil {
			if errors.Is(err, ErrURLInvalid) {
				http.Error(w, "invalid URL", http.StatusBadRequest)
				return
			}
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		// Формирование и отправка ответа.
		resp := shortenerResponse{
			ShortURL:    shortID,
			OriginalURL: req.URL,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(resp)
	}
}

// redirectHandler обрабатывает GET /{short_url}: ищет оригинальный URL и
// выполняет редирект (302) на него. При отсутствии — 404.
func redirectHandler(shortener *URLShortener) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Допускаем только метод GET.
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Короткий идентификатор берётся из пути (без ведущего слэша).
		shortID := r.URL.Path[1:]
		if shortID == "" {
			http.NotFound(w, r)
			return
		}

		originalURL, err := shortener.GetOriginal(shortID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, originalURL, http.StatusFound)
	}
}

// newRouter настраивает маршруты сервера.
func newRouter(shortener *URLShortener) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/shorten", shortenHandler(shortener))

	// Корневой маршрут ловит GET /{short_url}.
	mux.HandleFunc("/", redirectHandler(shortener))

	return mux
}

func main() {
	shortener := NewURLShortener()
	router := newRouter(shortener)

	addr := ":8080"
	log.Printf("URL shortener запущен на http://localhost%s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("ошибка запуска сервера: %v", err)
	}
}
