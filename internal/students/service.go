package students

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

type EnrollStudentInput struct {
	FirstName      string
	LastName       string
	DateOfBirth    time.Time
	Classification repo.StudentClassification
}

// Service defines the student-related business operations available to callers,
// such as the HTTP handler layer.
type Service interface {
	ListStudents(ctx context.Context) ([]repo.Student, error)
	EnrollStudentInUniv(ctx context.Context, input EnrollStudentInput) (repo.Student, error)
}

// svc implements Service and injected repository dependency shared by all its service methods.
type svc struct {
	repo repo.Querier
}

// NewService creates a student service with its repository dependency.
// returning service causes the compiler to verify that *svc satisfies the Service interface
func NewService(repo repo.Querier) Service {
	return &svc{repo: repo}
}

// retrieves all students from the repository.
func (s *svc) ListStudents(ctx context.Context) ([]repo.Student, error) {
	return s.repo.ListStudents(ctx)
}

// enrolls a single student in the universitry via repository
func (s *svc) EnrollStudentInUniv(ctx context.Context, input EnrollStudentInput) (repo.Student, error) {
	params := repo.EnrollStudentInUnivParams{
		FirstName:      input.FirstName,
		LastName:       input.LastName,
		DateOfBirth:    pgtype.Date{Time: input.DateOfBirth, Valid: true},
		Classification: input.Classification,
	}
	return s.repo.EnrollStudentInUniv(ctx, params)
}

// helper function for guaranteeing classification entered via HTTP request is valid
func parseClassification(value string) (repo.StudentClassification, error) {
	classification := repo.StudentClassification(value)

	switch classification {
	case repo.StudentClassificationFreshman,
		repo.StudentClassificationSophomore,
		repo.StudentClassificationJunior,
		repo.StudentClassificationSenior:
		return classification, nil
	default:
		return "", fmt.Errorf("invalid classification: %q", value)
	}
}
