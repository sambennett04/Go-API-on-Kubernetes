package enrollments

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

var (
	// ErrClassUnavailable indicates that a class does not exist or has no open seats.
	ErrClassUnavailable = errors.New("class does not exist or is full")
	// ErrAlreadyEnrolled indicates that the student is already enrolled in a class.
	ErrAlreadyEnrolled = errors.New("student is already enrolled in class")
	// ErrDuplicateClassIDs indicates that an enrollment request repeats a class ID.
	ErrDuplicateClassIDs = errors.New("duplicate class_ids are not allowed")
	// ErrStudentNotFound indicates that the student being enrolled does not exist.
	ErrStudentNotFound = errors.New("student not found")
)

// AddClassesInput contains the student and classes required for enrollment.
type AddClassesInput struct {
	ClassIDs  []int32
	StudentID int32
}

// EnrollmentLogItem describes the outcome of one requested class enrollment.
type EnrollmentLogItem struct {
	Action     string           `json:"action"`
	ClassID    int32            `json:"class_id"`
	Succeeded  bool             `json:"succeeded"`
	Enrollment *repo.Enrollment `json:"enrollment,omitempty"`
	Error      string           `json:"error,omitempty"`
}

// Service defines enrollment-related business operations for handlers.
type Service interface {
	AddClasses(ctx context.Context, input AddClassesInput) ([]EnrollmentLogItem, error)
}

// database is the pgx behavior required by the enrollment service and SQLC.
type database interface {
	repo.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

// svc intentionally uses SQLC queries and pgx transactions directly:
//
//  1. queries.WithTx creates a SQLC query set backed by the current transaction.
//  2. db.Begin starts a transaction using the connection pool.
//
// All queries that must participate in a transaction must be executed through
// the transaction-bound query set returned by WithTx.
type svc struct {
	queries *repo.Queries
	db      database
}

// NewService creates an enrollment service with SQLC queries and a pgx database.
// repo is the set of queries
// db is the connection pool for starting and ending transactions
func NewService(queries *repo.Queries, db database) Service {
	return &svc{
		queries: queries,
		db:      db,
	}
}

// translateEnrollmentError converts expected enrollment constraints into safe domain errors.
func translateEnrollmentError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}

	switch {
	case pgErr.Code == "23505" && pgErr.ConstraintName == "enrollments_pkey":
		return ErrAlreadyEnrolled
	case pgErr.Code == "23503" && pgErr.ConstraintName == "enrollments_student_id_fkey":
		return ErrStudentNotFound
	case pgErr.Code == "23503" && pgErr.ConstraintName == "enrollments_class_id_fkey":
		return ErrClassUnavailable
	default:
		return err
	}
}

// addOneClass enrolls a student and reserves a seat in one transaction.
func (s *svc) addOneClass(ctx context.Context, studentID int32, classID int32) (repo.Enrollment, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.Enrollment{}, err
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)
	rowsAffected, err := qtx.ReserveClassSeat(ctx, classID)
	if err != nil {
		return repo.Enrollment{}, err
	}
	if rowsAffected == 0 {
		return repo.Enrollment{}, ErrClassUnavailable
	}

	enrollment, err := qtx.EnrollInClass(ctx, repo.EnrollInClassParams{
		StudentID: studentID,
		ClassID:   classID,
	})
	if err != nil {
		return repo.Enrollment{}, translateEnrollmentError(err)
	}

	if err := tx.Commit(ctx); err != nil {
		return repo.Enrollment{}, err
	}

	return enrollment, nil
}

// AddClasses validates the class list and enrolls the student one class at a time.
func (s *svc) AddClasses(ctx context.Context, input AddClassesInput) ([]EnrollmentLogItem, error) {
	seen := make(map[int32]struct{}, len(input.ClassIDs))
	for _, classID := range input.ClassIDs {
		if _, exists := seen[classID]; exists {
			return nil, ErrDuplicateClassIDs
		}
		seen[classID] = struct{}{}
	}

	if _, err := s.queries.GetStudent(ctx, input.StudentID); errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrStudentNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get student %d: %w", input.StudentID, err)
	}

	results := make([]EnrollmentLogItem, 0, len(input.ClassIDs))

	for _, classID := range input.ClassIDs {
		enrollment, err := s.addOneClass(ctx, input.StudentID, classID)

		//student not found error invalidates all of enrollment
		if err != nil {
			if errors.Is(err, ErrStudentNotFound) {
				return nil, err
			}
			if !errors.Is(err, ErrClassUnavailable) && !errors.Is(err, ErrAlreadyEnrolled) {
				return nil, fmt.Errorf("add class %d: %w", classID, err)
			}
			results = append(results, EnrollmentLogItem{
				ClassID:   classID,
				Succeeded: false,
				Error:     err.Error(),
			})
			continue
		}

		results = append(results, EnrollmentLogItem{
			ClassID:    classID,
			Succeeded:  true,
			Enrollment: &enrollment,
		})
	}

	return results, nil
}
