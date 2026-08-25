package enrollments

import repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"

const (
	enrollmentActionAdd  = "add"
	enrollmentActionDrop = "drop"
)

// EnrollmentLogItem describes the outcome of one requested enrollment change.
type EnrollmentLogItem struct {
	Action     string           `json:"action"`
	ClassID    int32            `json:"class_id"`
	Succeeded  bool             `json:"succeeded"`
	Enrollment *repo.Enrollment `json:"enrollment,omitempty"`
	Error      string           `json:"error,omitempty"`
}
