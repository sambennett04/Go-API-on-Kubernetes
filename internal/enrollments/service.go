package enrollments

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

var (
	// ErrClassUnavailable indicates that a class does not exist or has no open seats.
	ErrClassUnavailable = errors.New("class does not exist or is full")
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

// addOneClass enrolls a student and reserves a seat in one transaction.
func (s *svc) addOneClass(ctx context.Context, studentID int32, classID int32) (repo.Enrollment, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.Enrollment{}, err
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)
	if _, err := qtx.GetStudent(ctx, studentID); errors.Is(err, pgx.ErrNoRows) {
		return repo.Enrollment{}, ErrStudentNotFound
	} else if err != nil {
		return repo.Enrollment{}, err
	}

	enrollment, err := qtx.EnrollInClass(ctx, repo.EnrollInClassParams{
		StudentID: studentID,
		ClassID:   classID,
	})
	if err != nil {
		return repo.Enrollment{}, err
	}

	rowsAffected, err := qtx.ReserveClassSeat(ctx, classID)
	if err != nil {
		return repo.Enrollment{}, err
	}
	if rowsAffected == 0 {
		return repo.Enrollment{}, ErrClassUnavailable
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

	results := make([]EnrollmentLogItem, 0, len(input.ClassIDs))

	for _, classID := range input.ClassIDs {
		enrollment, err := s.addOneClass(ctx, input.StudentID, classID)

		if err != nil {
			if errors.Is(err, ErrStudentNotFound) {
				return nil, err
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
