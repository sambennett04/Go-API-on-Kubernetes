package enrollments

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

var ErrClassUnavailable = errors.New("class does not exist or is full")

type AddClassesInput struct {
	ClassIDs  []int
	StudentID int
}

type EnrollmentLogItem struct {
	Action     string           `json:"action"`
	ClassID    int              `json:"class_id"`
	Succeeded  bool             `json:"succeeded"`
	Enrollment *repo.Enrollment `json:"enrollment,omitempty"`
	Error      string           `json:"error,omitempty"`
}

type Service interface {
	AddClasses(ctx context.Context, input AddClassesInput) ([]EnrollmentLogItem, error)
}

// svc intentionally depends on SQLC and pgx concrete types:
//
//  1. queries.WithTx creates a SQLC query set backed by the current transaction.
//  2. db.Begin starts a transaction using the connection pool.
//
// All queries that must participate in a transaction must be executed through
// the transaction-bound query set returned by WithTx.
type svc struct {
	queries *repo.Queries
	db      *pgxpool.Pool
}

// repo is the set of queries
// db is the connection pool for starting and ending transactions
func NewService(queries *repo.Queries, db *pgxpool.Pool) Service {
	return &svc{
		queries: queries,
		db:      db,
	}
}

func (s *svc) addOneClass(ctx context.Context, studentID int32, classID int32) (repo.Enrollment, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.Enrollment{}, err
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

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

func (s *svc) AddClasses(ctx context.Context, input AddClassesInput) ([]EnrollmentLogItem, error) {
	results := make([]EnrollmentLogItem, 0, len(input.ClassIDs))

	for _, classID := range input.ClassIDs {
		enrollment, err := s.addOneClass(
			ctx,
			int32(input.StudentID),
			int32(classID),
		)

		if err != nil {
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
