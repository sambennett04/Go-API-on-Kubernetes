package students

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

type fakeQuerier struct {
	enrollStudentInUnivFn func(context.Context, repo.EnrollStudentInUnivParams) (repo.Student, error)
	listStudentsFn        func(context.Context, repo.ListStudentsParams) ([]repo.Student, error)
	listStudentClassesFn  func(context.Context, int32) ([]repo.Class, error)
	getStudentFn          func(context.Context, int32) (repo.Student, error)
	deleteStudentFn       func(context.Context, int32) (int64, error)
}

func (f *fakeQuerier) ListStudentClasses(ctx context.Context, studentID int32) ([]repo.Class, error) {
	if f.listStudentClassesFn == nil {
		panic("ListStudentClasses should not be called")
	}

	return f.listStudentClassesFn(ctx, studentID)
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

func (f *fakeQuerier) ListStudents(ctx context.Context, params repo.ListStudentsParams) ([]repo.Student, error) {
	if f.listStudentsFn == nil {
		panic("ListStudents should not be called")
	}

	return f.listStudentsFn(ctx, params)
}

func (f *fakeQuerier) GetStudent(ctx context.Context, studentID int32) (repo.Student, error) {
	if f.getStudentFn == nil {
		panic("GetStudent should not be called")
	}

	return f.getStudentFn(ctx, studentID)
}

func (f *fakeQuerier) DeleteStudent(ctx context.Context, studentID int32) (int64, error) {
	if f.deleteStudentFn == nil {
		panic("DeleteStudent should not be called")
	}

	return f.deleteStudentFn(ctx, studentID)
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
			if params.FirstName != "Ada" {
				t.Errorf("expected first name %q; got %q", "Ada", params.FirstName)
			}

			if params.LastName != "Lovelace" {
				t.Errorf("expected last name %q; got %q", "Lovelace", params.LastName)
			}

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
		FirstName:      " Ada ",
		LastName:       " Lovelace ",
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

// verifies every required enrollment field is validated before repository coordination.
func TestService_EnrollStudentInUniv_InvalidInput(t *testing.T) {
	validInput := EnrollStudentInput{
		FirstName:      "Ada",
		LastName:       "Lovelace",
		DateOfBirth:    time.Date(2001, time.April, 15, 0, 0, 0, 0, time.UTC),
		Classification: repo.StudentClassificationFreshman,
	}

	tests := []struct {
		name  string
		input EnrollStudentInput
	}{
		{name: "missing first name", input: EnrollStudentInput{
			LastName: validInput.LastName, DateOfBirth: validInput.DateOfBirth, Classification: validInput.Classification,
		}},
		{name: "missing last name", input: EnrollStudentInput{
			FirstName: validInput.FirstName, DateOfBirth: validInput.DateOfBirth, Classification: validInput.Classification,
		}},
		{name: "missing date of birth", input: EnrollStudentInput{
			FirstName: validInput.FirstName, LastName: validInput.LastName, Classification: validInput.Classification,
		}},
		{name: "missing classification", input: EnrollStudentInput{
			FirstName: validInput.FirstName, LastName: validInput.LastName, DateOfBirth: validInput.DateOfBirth,
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewService(&fakeQuerier{}).EnrollStudentInUniv(context.Background(), test.input)
			if !errors.Is(err, ErrInvalidStudentInput) {
				t.Errorf("expected ErrInvalidStudentInput; got %v", err)
			}
		})
	}
}

// verifies list input validation and SQLC parameter conversion.
func TestService_ListStudents(t *testing.T) {
	wantInput := ListStudentsInput{Name: "Ada", Limit: 35, Offset: 10}
	repositoryCalled := false
	repository := &fakeQuerier{
		listStudentsFn: func(_ context.Context, params repo.ListStudentsParams) ([]repo.Student, error) {
			repositoryCalled = true
			wantParams := repo.ListStudentsParams{Name: "Ada", ResultLimit: 35, ResultOffset: 10}
			if params != wantParams {
				t.Errorf("expected repository params %+v; got %+v", wantParams, params)
			}
			return []repo.Student{{ID: 1}}, nil
		},
	}

	students, err := NewService(repository).ListStudents(context.Background(), wantInput)
	if err != nil {
		t.Fatalf("ListStudents returned an unexpected error: %v", err)
	}
	if !repositoryCalled {
		t.Fatal("expected repository ListStudents method to be called")
	}
	if len(students) != 1 || students[0].ID != 1 {
		t.Errorf("expected repository students; got %+v", students)
	}
}

// verifies invalid pagination is rejected before repository coordination.
func TestService_ListStudents_InvalidPagination(t *testing.T) {
	tests := []ListStudentsInput{
		{Limit: 0, Offset: 0},
		{Limit: -1, Offset: 0},
		{Limit: 20, Offset: -1},
	}

	for _, input := range tests {
		_, err := NewService(&fakeQuerier{}).ListStudents(context.Background(), input)
		if !errors.Is(err, ErrInvalidPagination) {
			t.Errorf("expected ErrInvalidPagination for %+v; got %v", input, err)
		}
	}
}

// verifies student class listing delegates to the repository and returns its result unchanged.
func TestService_ListClasses(t *testing.T) {
	want := []repo.Class{{ID: 11}, {ID: 12}}
	repository := &fakeQuerier{listStudentClassesFn: func(_ context.Context, studentID int32) ([]repo.Class, error) {
		if studentID != 7 {
			t.Errorf("expected student ID 7; got %d", studentID)
		}
		return want, nil
	}}

	got, err := NewService(repository).ListClasses(context.Background(), 7)
	if err != nil {
		t.Fatalf("ListClasses returned an unexpected error: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("expected classes %+v; got %+v", want, got)
	}
}

// verifies an empty repository result is returned unchanged.
func TestService_ListClasses_Empty(t *testing.T) {
	repository := &fakeQuerier{listStudentClassesFn: func(context.Context, int32) ([]repo.Class, error) {
		return nil, nil
	}}

	got, err := NewService(repository).ListClasses(context.Background(), 7)
	if err != nil {
		t.Fatalf("ListClasses returned an unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil classes; got %+v", got)
	}
}

// verifies repository errors are returned to the caller.
func TestService_ListClasses_RepositoryError(t *testing.T) {
	wantErr := errors.New("repository unavailable")
	repository := &fakeQuerier{listStudentClassesFn: func(context.Context, int32) ([]repo.Class, error) {
		return nil, wantErr
	}}

	got, err := NewService(repository).ListClasses(context.Background(), 7)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected repository error %v; got %v", wantErr, err)
	}
	if got != nil {
		t.Errorf("expected no classes; got %+v", got)
	}
}

// verifies student lookup coordinates with the repository and returns its result.
func TestService_GetStudent(t *testing.T) {
	want := repo.Student{ID: 7}
	repository := &fakeQuerier{
		getStudentFn: func(_ context.Context, studentID int32) (repo.Student, error) {
			if studentID != want.ID {
				t.Errorf("expected student ID %d; got %d", want.ID, studentID)
			}
			return want, nil
		},
	}

	got, err := NewService(repository).GetStudent(context.Background(), want.ID)
	if err != nil {
		t.Fatalf("GetStudent returned an unexpected error: %v", err)
	}
	if got != want {
		t.Errorf("expected student %+v; got %+v", want, got)
	}
}

// verifies repository no-row errors become the service not-found error.
func TestService_GetStudent_NotFound(t *testing.T) {
	repository := &fakeQuerier{
		getStudentFn: func(context.Context, int32) (repo.Student, error) {
			return repo.Student{}, pgx.ErrNoRows
		},
	}

	_, err := NewService(repository).GetStudent(context.Background(), 7)
	if !errors.Is(err, ErrStudentNotFound) {
		t.Errorf("expected ErrStudentNotFound; got %v", err)
	}
}

// verifies deletion coordinates with the repository and detects missing students.
func TestService_DeleteStudent(t *testing.T) {
	tests := []struct {
		name    string
		rows    int64
		wantErr error
	}{
		{name: "deleted", rows: 1},
		{name: "not found", rows: 0, wantErr: ErrStudentNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &fakeQuerier{
				deleteStudentFn: func(_ context.Context, studentID int32) (int64, error) {
					if studentID != 7 {
						t.Errorf("expected student ID 7; got %d", studentID)
					}
					return test.rows, nil
				},
			}

			err := NewService(repository).DeleteStudent(context.Background(), 7)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("expected error %v; got %v", test.wantErr, err)
			}
		})
	}
}
