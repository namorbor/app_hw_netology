package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/url"
	"sync"
)

// ErrURLInvalid возвращается, когда переданный URL не является корректным
// HTTP/HTTPS-адресом.
var ErrURLInvalid = errors.New("invalid URL")

// ErrNotFound возвращается, когда короткий идентификатор не найден в хранилище.
var ErrNotFound = errors.New("short URL not found")

// URLShortener хранит соответствия между короткими идентификаторами и
// оригинальными URL в памяти. Безопасен для одновременного использования.
type URLShortener struct {
	urls map[string]string
	mu   sync.RWMutex
}

// NewURLShortener создаёт новый экземпляр сокращателя URL.
func NewURLShortener() *URLShortener {
	return &URLShortener{
		urls: make(map[string]string),
	}
}

// Shorten создаёт короткий идентификатор для переданного URL.
// Возвращает ошибку, если URL невалиден.
func (us *URLShortener) Shorten(originalURL string) (string, error) {
	// Валидация URL: должны быть корректным HTTP/HTTPS-адресом.
	if !isValidURL(originalURL) {
		return "", ErrURLInvalid
	}

	// Генерация короткого идентификатора и сохранение в map.
	shortID := generateShortID()

	us.mu.Lock()
	us.urls[shortID] = originalURL
	us.mu.Unlock()

	return shortID, nil
}

// GetOriginal возвращает оригинальный URL по короткому идентификатору.
// Если идентификатор не найден, возвращает ErrNotFound.
func (us *URLShortener) GetOriginal(shortID string) (string, error) {
	us.mu.RLock()
	originalURL, ok := us.urls[shortID]
	us.mu.RUnlock()

	if !ok {
		return "", ErrNotFound
	}

	return originalURL, nil
}

// generateShortID генерирует случайный короткий идентификатор длиной 8 символов.
func generateShortID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	// URL-безопасное base64-кодирование: 6 байт -> 8 символов без паддинга.
	return base64.RawURLEncoding.EncodeToString(b)
}

// isValidURL проверяет, что строка является корректным HTTP или HTTPS-адресом.
func isValidURL(str string) bool {
	u, err := url.Parse(str)
	if err != nil {
		return false
	}

	// Должна быть указана схема и host.
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	if u.Host == "" {
		return false
	}

	return true
}
