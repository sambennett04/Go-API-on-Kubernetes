package students

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

type fakeQuerier struct {
	enrollStudentInUnivFn func(context.Context, repo.EnrollStudentInUnivParams) (repo.Student, error)
}

func (f *fakeQuerier) EnrollStudentInUniv(
	ctx context.Context,
	params repo.EnrollStudentInUnivParams,
) (repo.Student, error) {
	if f.enrollStudentInUnivFn == nil {
		panic("EnrollStudentInUniv should not be called")
	}

	return f.enrollStudentInUnivFn(ctx, params)
}

func (f *fakeQuerier) ListStudents(context.Context) ([]repo.Student, error) {
	panic("ListStudents should not be called")
}

// verifies that service input is converted into the expected SQLC parameters.
func TestService_EnrollStudentInUniv(t *testing.T) {
	parsedDate := time.Date(2001, time.April, 15, 0, 0, 0, 0, time.UTC)
	wantDate := pgtype.Date{
		Time:  parsedDate,
		Valid: true,
	}

	repositoryCalled := false
	repository := &fakeQuerier{
		enrollStudentInUnivFn: func(
			_ context.Context,
			params repo.EnrollStudentInUnivParams,
		) (repo.Student, error) {
			repositoryCalled = true

			if params.DateOfBirth != wantDate {
				t.Errorf("expected date of birth %+v; got %+v", wantDate, params.DateOfBirth)
			}

			if params.Classification != repo.StudentClassificationFreshman {
				t.Errorf(
					"expected classification %q; got %q",
					repo.StudentClassificationFreshman,
					params.Classification,
				)
			}

			return repo.Student{}, nil
		},
	}

	service := NewService(repository)
	_, err := service.EnrollStudentInUniv(context.Background(), EnrollStudentInput{
		FirstName:      "Ada",
		LastName:       "Lovelace",
		DateOfBirth:    parsedDate,
		Classification: repo.StudentClassificationFreshman,
	})
	if err != nil {
		t.Fatalf("EnrollStudentInUniv returned an unexpected error: %v", err)
	}

	if !repositoryCalled {
		t.Error("expected repository EnrollStudentInUniv method to be called")
	}
}
