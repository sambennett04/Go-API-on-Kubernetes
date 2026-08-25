package enrollments

import (
	"errors"
	"log"
	"math"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sambennett04/students/internal/httpx"
	"github.com/sambennett04/students/internal/json"
)

type handler struct {
	service Service
}

type classesRequest struct {
	ClassIDs []int64 `json:"class_ids"`
}

// NewHandler creates an enrollment HTTP handler with its service dependency.
func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

// AddClasses handles POST /students/{student_id}/classes/.
func (h *handler) AddClasses(w http.ResponseWriter, r *http.Request) {
	//validate request
	studentID, err := httpx.ParseID(chi.URLParam(r, "student_id"))
	if err != nil {
		http.Error(w, "invalid student id", http.StatusBadRequest)
		return
	}

	classIDs, err := readClassIDs(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	//run service
	results, err := h.service.AddClasses(r.Context(), AddClassesInput{
		StudentID: studentID,
		ClassIDs:  classIDs,
	})

	if errors.Is(err, ErrDuplicateClassIDs) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if errors.Is(err, ErrStudentNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("%v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	writeEnrollmentResults(w, http.StatusCreated, results)
}

// DropClasses handles POST /students/{student_id}/classes/drop.
func (h *handler) DropClasses(w http.ResponseWriter, r *http.Request) {
	//validate request
	studentID, err := httpx.ParseID(chi.URLParam(r, "student_id"))
	if err != nil {
		http.Error(w, "invalid student id", http.StatusBadRequest)
		return
	}

	classIDs, err := readClassIDs(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	//run service
	results, err := h.service.DropClasses(r.Context(), DropClassesInput{
		StudentID: studentID,
		ClassIDs:  classIDs,
	})
	if errors.Is(err, ErrDuplicateClassIDs) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if errors.Is(err, ErrStudentNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("%v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	writeEnrollmentResults(w, http.StatusOK, results)
}

// readClassIDs decodes and validates the shared enrollment request body.
func readClassIDs(r *http.Request) ([]int32, error) {
	var request classesRequest
	if err := json.Read(r, &request); err != nil {
		return nil, errors.New("invalid request body")
	}
	if len(request.ClassIDs) == 0 {
		return nil, errors.New("class_ids must be non-empty")
	}

	classIDs := make([]int32, len(request.ClassIDs))
	for i, classID := range request.ClassIDs {
		if classID <= 0 || classID > math.MaxInt32 {
			return nil, errors.New("class_ids must contain positive 32-bit integers")
		}
		classIDs[i] = int32(classID)
	}

	return classIDs, nil
}

// writeEnrollmentResults writes a success status or multi-status for a mixed result set.
func writeEnrollmentResults(w http.ResponseWriter, successStatus int, results []EnrollmentLogItem) {
	status := successStatus
	for _, result := range results {
		if !result.Succeeded {
			status = http.StatusMultiStatus
			break
		}
	}

	json.Write(w, status, results)
}
