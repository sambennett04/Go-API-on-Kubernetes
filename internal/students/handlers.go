package students

import (
	"log"
	"net/http"
	"time"

	"github.com/sambennett04/students/internal/json"
)

// creates a student HTTP handler with its service dependency (shared by all route handlers, like List Students).
func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

// ListStudents handles GET /students.
func (h *handler) ListStudents(w http.ResponseWriter, r *http.Request) {
	// call the service to list students
	students, err := h.service.ListStudents(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// return JSON in an HTTP response
	json.Write(w, http.StatusOK, students)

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
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusCreated, student)
}

type handler struct {
	service Service
}

type enrollStudentRequest struct {
	FirstName      string `json:"first_name"`
	LastName       string `json:"last_name"`
	DateOfBirth    string `json:"date_of_birth"`
	Classification string `json:"classification"`
}
