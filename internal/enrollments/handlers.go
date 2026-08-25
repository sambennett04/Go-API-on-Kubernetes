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

type addClassesRequest struct {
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
	studentID, err := httpx.ParseID(chi.URLParam(r, "student_id"))
	if err != nil {
		http.Error(w, "invalid student id", http.StatusBadRequest)
		return
	}

	var request addClassesRequest

	//validate json request
	if err := json.Read(r, &request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	//validate class ids are positive and non-empty
	if len(request.ClassIDs) == 0 {
		http.Error(w, "class_ids must be non-empty", http.StatusBadRequest)
		return
	}

	classIDs := make([]int32, len(request.ClassIDs))
	for i, classID := range request.ClassIDs {
		if classID <= 0 || classID > math.MaxInt32 {
			http.Error(w, "class_ids must contain positive 32-bit integers", http.StatusBadRequest)
			return
		}
		classIDs[i] = int32(classID)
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
		log.Printf("add classes: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	successCount := 0
	for _, result := range results {
		if result.Succeeded {
			successCount++
		}
	}

	status := http.StatusCreated

	//if there is a mix of success and failiure or all failiure, status is mutli-status
	if successCount < len(results) {
		status = http.StatusMultiStatus
	}

	//write out json
	json.Write(w, status, results)
}
