package main

import (
	"strings"
	"testing"
)

// TestURLShortener_Shorten проверяет сокращение URL: валидные URL дают
// идентификатор длиной 6-8 символов и без ошибки, невалидные — ошибку.
func TestURLShortener_Shorten(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"валидный HTTP URL", "http://example.com", false},
		{"валидный HTTPS URL", "https://google.com/search?q=test", false},
		{"невалидный URL", "not-a-url", true},
		{"пустая строка", "", true},
		{"URL без схемы", "example.com/path", true},
		{"URL с неподдерживаемой схемой", "ftp://example.com/file", true},
		{"URL без хоста", "http:///path", true},
	}

	shortener := NewURLShortener()
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := shortener.Shorten(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if len(shortID) < 6 || len(shortID) > 8 {
					t.Errorf("короткий ID неверной длины (%d): %s", len(shortID), shortID)
				}
			}
		})
	}
}

// TestURLShortener_GetOriginal проверяет получение оригинального URL по
// короткому идентификатору, включая отсутствующие ключи.
func TestURLShortener_GetOriginal(t *testing.T) {
	shortener := NewURLShortener()

	// Заранее сохраняем несколько известных URL.
	stored := map[string]string{}
	for _, u := range []string{
		"https://example.com/one",
		"https://example.com/two",
	} {
		shortID, err := shortener.Shorten(u)
		if err != nil {
			t.Fatalf("не удалось подготовить URL %q: %v", u, err)
		}
		stored[shortID] = u
	}

	tests := []struct {
		name    string
		shortID string
		want    string
		wantErr bool
	}{
		{"существующий URL 1", firstKey(stored, "https://example.com/one"), "https://example.com/one", false},
		{"существующий URL 2", firstKey(stored, "https://example.com/two"), "https://example.com/two", false},
		{"несуществующий короткий ID", "no-such-id", "", true},
		{"пустой короткий ID", "", "", true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got, err := shortener.GetOriginal(tt.shortID)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("GetOriginal() = %q, ожидали %q", got, tt.want)
			}
		})
	}
}

// TestURLShortener_RoundTrip проверяет, что после сокращения и обратного
// получения возвращается исходный URL.
func TestURLShortener_RoundTrip(t *testing.T) {
	shortener := NewURLShortener()
	original := "https://github.com/golang/go"

	shortID, err := shortener.Shorten(original)
	if err != nil {
		t.Fatalf("Shorten() неожиданная ошибка: %v", err)
	}

	got, err := shortener.GetOriginal(shortID)
	if err != nil {
		t.Fatalf("GetOriginal() неожиданная ошибка: %v", err)
	}

	if got != original {
		t.Errorf("ожидали %q, получили %q", original, got)
	}
}

// TestGenerateShortID проверяет, что генератор выдаёт строки нужной длины
// и они достаточно уникальны.
func TestGenerateShortID(t *testing.T) {
	id := generateShortID()

	if len(id) < 6 || len(id) > 8 {
		t.Errorf("длина ID = %d, ожидали от 6 до 8 символов: %s", len(id), id)
	}

	// Проверяем уникальность на большой выборке.
	seen := make(map[string]struct{}, 1000)
	for i := 0; i < 1000; i++ {
		id := generateShortID()
		if _, dup := seen[id]; dup {
			t.Errorf("обнаружен повторяющийся ID: %s", id)
		}
		seen[id] = struct{}{}
	}
}

// TestIsValidURL проверяет валидацию URL.
func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{"валидный HTTP", "http://example.com", true},
		{"валидный HTTPS", "https://google.com/search?q=test", true},
		{"невалидная строка", "not-a-url", false},
		{"пустая строка", "", false},
		{"без схемы", "example.com/path", false},
		{"ftp схема", "ftp://example.com/file", false},
		{"без хоста", "http:///path", false},
		{"только схема", "http://", false},
		// Управляющий символ делает url.Parse невалидным → срабатывает err != nil.
		{"строка с управляющим символом", "http://example.com\x7f", false},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidURL(tt.url); got != tt.want {
				t.Errorf("isValidURL(%q) = %v, ожидали %v", tt.url, got, tt.want)
			}
		})
	}
}

// TestURLShortener_EmptyStore проверяет поведение пустого хранилища.
func TestURLShortener_EmptyStore(t *testing.T) {
	shortener := NewURLShortener()

	_, err := shortener.GetOriginal("anything")
	if err == nil {
		t.Error("ожидали ошибку для пустого хранилища, получили nil")
	}
}

// firstKey возвращает короткий идентификатор по сохранённому оригинальному URL.
// Используется в подготовке табличных тестов GetOriginal.
func firstKey(m map[string]string, value string) string {
	for k, v := range m {
		if v == value {
			return k
		}
	}
	return ""
}

// Убеждаемся, что строки из generateShortID безопасны для использования в URL:
// без управляющих символов и пробелов.
func TestGenerateShortID_URLSafe(t *testing.T) {
	for i := 0; i < 100; i++ {
		id := generateShortID()
		if strings.ContainsAny(id, " /=+") {
			t.Errorf("ID содержит небезопасные символы: %q", id)
		}
	}
}
