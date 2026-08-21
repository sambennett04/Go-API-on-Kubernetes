package classes

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/sambennett04/students/internal/json"
)

type handler struct {
	service Service
}

type createClassRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// NewHandler creates a class HTTP handler with its service dependency.
func NewHandler(service Service) *handler {
	return &handler{service: service}
}

// ListClasses handles GET /classes with optional filtering and pagination.
func (h *handler) ListClasses(w http.ResponseWriter, r *http.Request) {
	input, err := parseListClassesInput(r)
	if err != nil {
		http.Error(w, "invalid query parameters", http.StatusBadRequest)
		return
	}

	classes, err := h.service.ListClasses(r.Context(), input)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, classes)
}

// GetClass handles GET /classes/{class_id}.
func (h *handler) GetClass(w http.ResponseWriter, r *http.Request) {
	classID, err := parseID(chi.URLParam(r, "class_id"))
	if err != nil {
		http.Error(w, "invalid class id", http.StatusBadRequest)
		return
	}

	class, err := h.service.GetClass(r.Context(), classID)
	if errors.Is(err, ErrClassNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, class)
}

// CreateClass handles POST /classes.
func (h *handler) CreateClass(w http.ResponseWriter, r *http.Request) {
	var request createClassRequest
	if err := json.Read(r, &request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	class, err := h.service.CreateClass(r.Context(), CreateClassInput{
		Name:        request.Name,
		Description: request.Description,
	})
	if errors.Is(err, ErrInvalidClassInput) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusCreated, class)
}

// DeleteClass handles DELETE /classes/{class_id}.
func (h *handler) DeleteClass(w http.ResponseWriter, r *http.Request) {
	classID, err := parseID(chi.URLParam(r, "class_id"))
	if err != nil {
		http.Error(w, "invalid class id", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteClass(r.Context(), classID)
	if errors.Is(err, ErrClassNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// parseListClassesInput parses class filters and pagination from a request.
func parseListClassesInput(r *http.Request) (ListClassesInput, error) {
	limit, err := parseQueryInt32(r, "limit", 20)
	if err != nil || limit <= 0 {
		return ListClassesInput{}, ErrInvalidPagination
	}

	offset, err := parseQueryInt32(r, "offset", 0)
	if err != nil || offset < 0 {
		return ListClassesInput{}, ErrInvalidPagination
	}

	return ListClassesInput{
		Name:   strings.TrimSpace(r.URL.Query().Get("name")),
		Limit:  limit,
		Offset: offset,
	}, nil
}

// parseQueryInt32 parses an optional base-10 query parameter.
func parseQueryInt32(r *http.Request, key string, defaultValue int32) (int32, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.ParseInt(value, 10, 32)
	return int32(parsed), err
}

// parseID parses a positive 32-bit resource ID.
func parseID(value string) (int32, error) {
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil || parsed <= 0 {
		return 0, errors.New("invalid id")
	}

	return int32(parsed), nil
}
