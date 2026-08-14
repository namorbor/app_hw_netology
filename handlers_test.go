package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// performRequest — вспомогательная функция для выполнения запроса к роутеру
// и получения ответа через httptest.
func performRequest(handler http.Handler, method, target string, body interface{}) *httptest.ResponseRecorder {
	var reqBody *bytes.Buffer
	if body != nil {
		raw, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(raw)
	} else {
		reqBody = &bytes.Buffer{}
	}

	req := httptest.NewRequest(method, target, reqBody)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	return rr
}

// TestShortenHandler_Success проверяет успешное сокращение URL.
func TestShortenHandler_Success(t *testing.T) {
	shortener := NewURLShortener()
	router := newRouter(shortener)

	original := "https://example.com/very/long/path"
	rr := performRequest(router, http.MethodPost, "/shorten", shortenerRequest{URL: original})

	if rr.Code != http.StatusCreated {
		t.Fatalf("ожидали статус %d, получили %d", http.StatusCreated, rr.Code)
	}

	var resp shortenerResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("не удалось разобрать ответ: %v", err)
	}

	if resp.OriginalURL != original {
		t.Errorf("ожидали original_url %q, получили %q", original, resp.OriginalURL)
	}

	if len(resp.ShortURL) < 6 || len(resp.ShortURL) > 8 {
		t.Errorf("ожидали короткий URL длиной 6-8, получили (%d): %q", len(resp.ShortURL), resp.ShortURL)
	}
}

// TestShortenHandler_InvalidJSON проверяет обработку некорректного JSON.
func TestShortenHandler_InvalidJSON(t *testing.T) {
	shortener := NewURLShortener()
	router := newRouter(shortener)

	req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString("{not valid json"))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("ожидали статус %d, получили %d", http.StatusBadRequest, rr.Code)
	}
}

// TestShortenHandler_InvalidURL проверяет обработку невалидного URL.
func TestShortenHandler_InvalidURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{"пустой URL", ""},
		{"не URL", "not-a-url"},
		{"ftp схема", "ftp://example.com"},
		{"строка с управляющим символом", "http://example.com\x7f"},
	}

	shortener := NewURLShortener()
	router := newRouter(shortener)

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			rr := performRequest(router, http.MethodPost, "/shorten", shortenerRequest{URL: tt.url})

			if rr.Code != http.StatusBadRequest {
				t.Errorf("ожидали статус %d, получили %d", http.StatusBadRequest, rr.Code)
			}
		})
	}
}

// TestShortenHandler_MethodNotAllowed проверяет обработку неверного метода.
func TestShortenHandler_MethodNotAllowed(t *testing.T) {
	shortener := NewURLShortener()
	router := newRouter(shortener)

	rr := performRequest(router, http.MethodGet, "/shorten", nil)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("ожидали статус %d, получили %d", http.StatusMethodNotAllowed, rr.Code)
	}
}

// TestRedirectHandler_Success проверяет успешный редирект по короткому ID.
func TestRedirectHandler_Success(t *testing.T) {
	shortener := NewURLShortener()
	router := newRouter(shortener)

	// Сначала сохраняем URL.
	shortID, err := shortener.Shorten("https://example.com/destination")
	if err != nil {
		t.Fatalf("не удалось сократить URL: %v", err)
	}

	// Выполняем запрос на редирект.
	rr := performRequest(router, http.MethodGet, "/"+shortID, nil)

	if rr.Code != http.StatusFound {
		t.Fatalf("ожидали статус %d, получили %d", http.StatusFound, rr.Code)
	}

	location := rr.Header().Get("Location")
	if location != "https://example.com/destination" {
		t.Errorf("ожидали Location %q, получили %q", "https://example.com/destination", location)
	}
}

// TestRedirectHandler_NotFound проверяет редирект для несуществующего ID.
func TestRedirectHandler_NotFound(t *testing.T) {
	shortener := NewURLShortener()
	router := newRouter(shortener)

	rr := performRequest(router, http.MethodGet, "/no-such-id", nil)

	if rr.Code != http.StatusNotFound {
		t.Errorf("ожидали статус %d, получили %d", http.StatusNotFound, rr.Code)
	}
}

// TestRedirectHandler_EmptyPath проверяет поведение при пустом пути.
func TestRedirectHandler_EmptyPath(t *testing.T) {
	shortener := NewURLShortener()
	router := newRouter(shortener)

	rr := performRequest(router, http.MethodGet, "/", nil)

	// Пустой путь → короткий ID пустой → 404.
	if rr.Code != http.StatusNotFound {
		t.Errorf("ожидали статус %d, получили %d", http.StatusNotFound, rr.Code)
	}
}

// TestRedirectHandler_MethodNotAllowed проверяет неверный метод для редиректа.
func TestRedirectHandler_MethodNotAllowed(t *testing.T) {
	shortener := NewURLShortener()
	router := newRouter(shortener)

	rr := performRequest(router, http.MethodPost, "/some-id", nil)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("ожидали статус %d, получили %d", http.StatusMethodNotAllowed, rr.Code)
	}
}

// TestShortenAndRedirect_FullFlow проверяет полный цикл: сохранение и редирект.
func TestShortenAndRedirect_FullFlow(t *testing.T) {
	shortener := NewURLShortener()
	router := newRouter(shortener)

	original := "https://github.com/golang/go"

	// Сокращаем URL через HTTP.
	rr := performRequest(router, http.MethodPost, "/shorten", shortenerRequest{URL: original})
	if rr.Code != http.StatusCreated {
		t.Fatalf("ожидали статус %d, получили %d", http.StatusCreated, rr.Code)
	}

	var resp shortenerResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("не удалось разобрать ответ: %v", err)
	}

	// Выполняем редирект по полученному короткому ID.
	rr2 := performRequest(router, http.MethodGet, "/"+resp.ShortURL, nil)
	if rr2.Code != http.StatusFound {
		t.Fatalf("ожидали статус %d, получили %d", http.StatusFound, rr2.Code)
	}

	if got := rr2.Header().Get("Location"); got != original {
		t.Errorf("ожидали Location %q, получили %q", original, got)
	}
}

// TestShortenHandler_ContentType проверяет, что ответ отдаётся как JSON.
func TestShortenHandler_ContentType(t *testing.T) {
	shortener := NewURLShortener()
	router := newRouter(shortener)

	rr := performRequest(router, http.MethodPost, "/shorten", shortenerRequest{URL: "https://example.com"})

	ct := rr.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("ожидали Content-Type %q, получили %q", "application/json", ct)
	}
}
