package students

import (
	"log"
	"net/http"

	"github.com/sambennett04/students/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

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
