package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/Justrussiaprogrammer/short-links/internal/shorterer"

	"github.com/Justrussiaprogrammer/short-links/internal/db"
)

const MaxAttempts = 5

type Storage interface {
	Save(code string, originalURL string) error
	Get(code string) (string, error)
}

type API struct {
	Store   Storage
	BaseURL string
}

func New(store Storage, baseURL string) *API {
	return &API{
		Store:   store,
		BaseURL: strings.TrimRight(baseURL, "/"),
	}
}

func (a *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/shorten", a.handleShorten)
	mux.HandleFunc("/r/", a.handleRedirect)
}

type shortenRequest struct {
	URL          string `json:"url"`
	Length       int    `json:"length,omitempty"`
	AllowedChars string `json:"allowed_chars,omitempty"`
}

type shortenResponse struct {
	ShortURL string `json:"short_url"`
	Code     string `json:"code"`
}

func (a *API) handleShorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "не удалось прочитать тело запроса", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req shortenRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "невалидный JSON", http.StatusBadRequest)
		return
	}

	if err := shorterer.ValidateURL(req.URL); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	alphabet := shorterer.DefaultAlphabet
	if req.AllowedChars != "" {
		if err := shorterer.ValidateAlphabet(req.AllowedChars); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		alphabet = req.AllowedChars
	}

	length := shorterer.DefaultLength
	if req.Length != 0 {
		if req.Length < shorterer.MinLength || req.Length > shorterer.MaxLength {
			http.Error(w, fmt.Sprintf("длина кода должна быть от %d до %d", shorterer.MinLength, shorterer.MaxLength), http.StatusBadRequest)
			return
		}
		length = req.Length
	}

	var code string
	for i := 0; i < MaxAttempts; i++ {
		code, err = shorterer.GenerateCode(alphabet, length)
		if err != nil {
			http.Error(w, "ошибка генерации кода", http.StatusInternalServerError)
			return
		}
		err = a.Store.Save(code, req.URL)
		if errors.Is(err, db.ErrConflict) {
			continue
		} else if err != nil {
			http.Error(w, "ошибка базы данных", http.StatusInternalServerError)
			return
		}
		break
	}

	if err != nil {
		http.Error(w, "не удалось сгенерировать уникальный код", http.StatusInternalServerError)
		return
	}

	resp := shortenResponse{
		ShortURL: fmt.Sprintf("%s/%s", a.BaseURL, code),
		Code:     code,
	}
	writeJSON(w, http.StatusOK, resp)
}

func (a *API) handleRedirect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/r/")
	if path == "" {
		http.Error(w, "не указан путь", http.StatusBadRequest)
		return
	}

	originalURL, err := a.Store.Get(path)
	if err != nil {
		http.Error(w, "ошибка базы данных", http.StatusInternalServerError)
		return
	}
	if originalURL == "" {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("ошибка сериализации JSON: %v", err)
	}
}
