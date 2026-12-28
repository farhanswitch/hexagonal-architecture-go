package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"hexagonal-books/domain"
	"hexagonal-books/port"
)

type BookHandler struct {
	svc port.BookService
}

func NewBookHandler(svc port.BookService) *BookHandler {
	return &BookHandler{svc}
}

type registerParam struct {
	Count  uint
	Title  string
	Author string
}

func (h *BookHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/books", h.handleBooks)
	mux.HandleFunc("/books/", h.handleBookByID)
}
func (h *BookHandler) handleBooks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var param registerParam
		if err := json.NewDecoder(r.Body).Decode(&param); err != nil {
			http.Error(w, "invalid param", http.StatusBadRequest)
			return
		}
		b, err := h.svc.Register(r.Context(), param.Count, param.Title, param.Author)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, b)
	case http.MethodGet:
		books, err := h.svc.ListBooks(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, books)
	}
}

func (h *BookHandler) handleBookByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/books/")
	if id == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}
	uintID, err := strconv.ParseUint(id, 16, 16)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	b, err := h.svc.GetBook(r.Context(), uint16(uintID))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidTitle),
		errors.Is(err, domain.ErrInvalidAuthor),
		errors.Is(err, domain.ErrInvalidCount):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, domain.ErrBookNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	default:
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
