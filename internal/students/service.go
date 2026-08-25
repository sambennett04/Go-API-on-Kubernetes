package students

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

var (
	// ErrStudentNotFound indicates that a requested student does not exist.
	ErrStudentNotFound = errors.New("student not found")
	// ErrInvalidPagination indicates invalid list pagination values.
	ErrInvalidPagination = errors.New("invalid pagination")
	// ErrInvalidStudentInput indicates missing or invalid enrollment data.
	ErrInvalidStudentInput = errors.New("first_name, last_name, classification, and date_of_birth are required")
)

// ListStudentsInput contains filters and pagination for listing students.
type ListStudentsInput struct {
	Name   string
	Limit  int32
	Offset int32
}

type EnrollStudentInput struct {
	FirstName      string
	LastName       string
	DateOfBirth    time.Time
	Classification repo.StudentClassification
}

// Service defines the student-related business operations available to callers,
// such as the HTTP handler layer.
type Service interface {
	ListStudents(ctx context.Context, input ListStudentsInput) ([]repo.Student, error)
	ListClasses(ctx context.Context, studentID int32) ([]repo.Class, error)
	GetStudent(ctx context.Context, studentID int32) (repo.Student, error)
	DeleteStudent(ctx context.Context, studentID int32) error
	EnrollStudentInUniv(ctx context.Context, input EnrollStudentInput) (repo.Student, error)
}

type repository interface {
	ListStudents(ctx context.Context, arg repo.ListStudentsParams) ([]repo.Student, error)
	ListStudentClasses(ctx context.Context, studentID int32) ([]repo.Class, error)
	GetStudent(ctx context.Context, studentID int32) (repo.Student, error)
	DeleteStudent(ctx context.Context, studentID int32) (int64, error)
	EnrollStudentInUniv(ctx context.Context, arg repo.EnrollStudentInUnivParams) (repo.Student, error)
}

// svc implements Service and injected repository dependency shared by all its service methods.
type svc struct {
	repo repository
}

// NewService creates a student service with its repository dependency.
// returning service causes the compiler to verify that *svc satisfies the Service interface
func NewService(repo repository) Service {
	return &svc{repo: repo}
}

// ListStudents validates list options and retrieves matching students.
func (s *svc) ListStudents(ctx context.Context, input ListStudentsInput) ([]repo.Student, error) {
	if input.Limit <= 0 || input.Offset < 0 {
		return nil, ErrInvalidPagination
	}

	return s.repo.ListStudents(ctx, repo.ListStudentsParams{
		Name:         input.Name,
		ResultLimit:  input.Limit,
		ResultOffset: input.Offset,
	})
}

// ListClasses retrieves the classes in which a student is enrolled.
func (s *svc) ListClasses(ctx context.Context, studentID int32) ([]repo.Class, error) {
	return s.repo.ListStudentClasses(ctx, studentID)
}

// GetStudent retrieves one student by ID.
func (s *svc) GetStudent(ctx context.Context, studentID int32) (repo.Student, error) {
	student, err := s.repo.GetStudent(ctx, studentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return repo.Student{}, ErrStudentNotFound
	}

	return student, err
}

// DeleteStudent removes one student by ID.
func (s *svc) DeleteStudent(ctx context.Context, studentID int32) error {
	rowsAffected, err := s.repo.DeleteStudent(ctx, studentID)
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrStudentNotFound
	}

	return nil
}

// EnrollStudentInUniv enrolls a student through the repository.
func (s *svc) EnrollStudentInUniv(ctx context.Context, input EnrollStudentInput) (repo.Student, error) {
	firstName := strings.TrimSpace(input.FirstName)
	lastName := strings.TrimSpace(input.LastName)
	if firstName == "" || lastName == "" || input.DateOfBirth.IsZero() {
		return repo.Student{}, ErrInvalidStudentInput
	}
	if _, err := parseClassification(string(input.Classification)); err != nil {
		return repo.Student{}, ErrInvalidStudentInput
	}

	params := repo.EnrollStudentInUnivParams{
		FirstName:      firstName,
		LastName:       lastName,
		DateOfBirth:    pgtype.Date{Time: input.DateOfBirth, Valid: true},
		Classification: input.Classification,
	}
	return s.repo.EnrollStudentInUniv(ctx, params)
}

// parseClassification converts and validates a student classification.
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
