package students

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sambennett04/students/internal/httpx"
	"github.com/sambennett04/students/internal/json"
)

type handler struct {
	service Service
}

type enrollStudentRequest struct {
	FirstName      string `json:"first_name"`
	LastName       string `json:"last_name"`
	DateOfBirth    string `json:"date_of_birth"`
	Classification string `json:"classification"`
}

// NewHandler creates a student HTTP handler with its service dependency.
func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

// ListStudents handles GET /students with optional filtering and pagination.
func (h *handler) ListStudents(w http.ResponseWriter, r *http.Request) {
	input, err := parseListStudentsInput(r)
	if err != nil {
		http.Error(w, "invalid query parameters", http.StatusBadRequest)
		return
	}

	students, err := h.service.ListStudents(r.Context(), input)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, students)
}

// ListClasses handles GET /students/{student_id}/classes.
func (h *handler) ListClasses(w http.ResponseWriter, r *http.Request) {
	studentID, err := httpx.ParseID(chi.URLParam(r, "student_id"))
	if err != nil {
		http.Error(w, "invalid student id", http.StatusBadRequest)
		return
	}

	classes, err := h.service.ListClasses(r.Context(), studentID)
	if err != nil {
		log.Printf("list student classes: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, classes)
}

// GetStudent handles GET /students/{student_id}.
func (h *handler) GetStudent(w http.ResponseWriter, r *http.Request) {
	studentID, err := httpx.ParseID(chi.URLParam(r, "student_id"))
	if err != nil {
		http.Error(w, "invalid student id", http.StatusBadRequest)
		return
	}

	student, err := h.service.GetStudent(r.Context(), studentID)
	if errors.Is(err, ErrStudentNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, student)
}

// DeleteStudent handles DELETE /students/{student_id}.
func (h *handler) DeleteStudent(w http.ResponseWriter, r *http.Request) {
	studentID, err := httpx.ParseID(chi.URLParam(r, "student_id"))
	if err != nil {
		http.Error(w, "invalid student id", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteStudent(r.Context(), studentID)
	if errors.Is(err, ErrStudentNotFound) {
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

// EnrollStudentInUniv handles POST /students
func (h *handler) EnrollStudentInUniv(w http.ResponseWriter, r *http.Request) {
	var request enrollStudentRequest

	if err := json.Read(r, &request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	dateOfBirth, err := time.Parse(time.DateOnly, request.DateOfBirth)
	if err != nil {
		http.Error(w, "invalid date_of_birth", http.StatusBadRequest)
		return
	}

	classification, err := parseClassification(request.Classification)
	if err != nil {
		http.Error(w, "invalid classification", http.StatusBadRequest)
		return
	}

	input := EnrollStudentInput{
		FirstName:      request.FirstName,
		LastName:       request.LastName,
		DateOfBirth:    dateOfBirth,
		Classification: classification,
	}

	student, err := h.service.EnrollStudentInUniv(r.Context(), input)
	if errors.Is(err, ErrInvalidStudentInput) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusCreated, student)
}

// parseListStudentsInput parses student filters and pagination from a request.
func parseListStudentsInput(r *http.Request) (ListStudentsInput, error) {
	limit, err := httpx.ParseQueryInt32(r, "limit", 20)
	if err != nil || limit <= 0 {
		return ListStudentsInput{}, ErrInvalidPagination
	}

	offset, err := httpx.ParseQueryInt32(r, "offset", 0)
	if err != nil || offset < 0 {
		return ListStudentsInput{}, ErrInvalidPagination
	}

	return ListStudentsInput{
		Name:   strings.TrimSpace(r.URL.Query().Get("name")),
		Limit:  limit,
		Offset: offset,
	}, nil
}
