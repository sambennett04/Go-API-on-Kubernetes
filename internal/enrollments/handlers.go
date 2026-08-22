package enrollments

import (
	"log"
	"net/http"

	"github.com/sambennett04/students/internal/json"
)

type handler struct {
	service Service
}

type addClassesRequest struct {
	StudentID int   `json:"student_id"`
	ClassIDs  []int `json:"class_ids"`
}

// NewHandler creates a student HTTP handler with its service dependency.
func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) AddClasses(w http.ResponseWriter, r *http.Request) {
	var request addClassesRequest

	//validate json request
	if err := json.Read(r, &request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	//validate class ids are positive and non-empty

	//run service
	enrollmentLog, err := h.service.AddClasses(r.Context(), AddClassesInput{
		StudentID: request.StudentID,
		ClassIDs:  request.ClassIDs,
	})

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	//write out json
	json.Write(w, http.StatusCreated, enrollmentLog)
}
