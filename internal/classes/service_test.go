package classes

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

type fakeQuerier struct {
	listClassesFn func(context.Context, repo.ListClassesParams) ([]repo.Class, error)
	getClassFn    func(context.Context, int32) (repo.Class, error)
	createClassFn func(context.Context, repo.CreateClassParams) (repo.Class, error)
	deleteClassFn func(context.Context, int32) (int64, error)
}

func (f *fakeQuerier) ListClasses(ctx context.Context, params repo.ListClassesParams) ([]repo.Class, error) {
	if f.listClassesFn == nil {
		panic("ListClasses should not be called")
	}
	return f.listClassesFn(ctx, params)
}

func (f *fakeQuerier) GetClass(ctx context.Context, classID int32) (repo.Class, error) {
	if f.getClassFn == nil {
		panic("GetClass should not be called")
	}
	return f.getClassFn(ctx, classID)
}

func (f *fakeQuerier) CreateClass(ctx context.Context, params repo.CreateClassParams) (repo.Class, error) {
	if f.createClassFn == nil {
		panic("CreateClass should not be called")
	}
	return f.createClassFn(ctx, params)
}

func (f *fakeQuerier) DeleteClass(ctx context.Context, classID int32) (int64, error) {
	if f.deleteClassFn == nil {
		panic("DeleteClass should not be called")
	}
	return f.deleteClassFn(ctx, classID)
}

// verifies list input is validated and converted into repository parameters.
func TestService_ListClasses(t *testing.T) {
	wantParams := repo.ListClassesParams{Name: "Biology", ResultLimit: 30, ResultOffset: 5}
	repositoryCalled := false
	repository := &fakeQuerier{listClassesFn: func(_ context.Context, params repo.ListClassesParams) ([]repo.Class, error) {
		repositoryCalled = true
		if params != wantParams {
			t.Errorf("expected params %+v; got %+v", wantParams, params)
		}
		return []repo.Class{{ID: 1}}, nil
	}}

	classes, err := NewService(repository).ListClasses(context.Background(), ListClassesInput{
		Name: " Biology ", Limit: 30, Offset: 5,
	})
	if err != nil {
		t.Fatalf("ListClasses returned an unexpected error: %v", err)
	}
	if !repositoryCalled {
		t.Fatal("expected repository ListClasses method to be called")
	}
	if len(classes) != 1 || classes[0].ID != 1 {
		t.Errorf("expected repository classes; got %+v", classes)
	}
}

// verifies invalid pagination is rejected before repository coordination.
func TestService_ListClasses_InvalidPagination(t *testing.T) {
	inputs := []ListClassesInput{
		{Limit: 0},
		{Limit: -1},
		{Limit: 20, Offset: -1},
	}
	for _, input := range inputs {
		_, err := NewService(&fakeQuerier{}).ListClasses(context.Background(), input)
		if !errors.Is(err, ErrInvalidPagination) {
			t.Errorf("expected ErrInvalidPagination for %+v; got %v", input, err)
		}
	}
}

// verifies class lookup coordinates with the repository and returns its result.
func TestService_GetClass(t *testing.T) {
	want := repo.Class{ID: 7}
	repository := &fakeQuerier{getClassFn: func(_ context.Context, classID int32) (repo.Class, error) {
		if classID != want.ID {
			t.Errorf("expected class ID %d; got %d", want.ID, classID)
		}
		return want, nil
	}}

	got, err := NewService(repository).GetClass(context.Background(), want.ID)
	if err != nil {
		t.Fatalf("GetClass returned an unexpected error: %v", err)
	}
	if got != want {
		t.Errorf("expected class %+v; got %+v", want, got)
	}
}

// verifies repository no-row errors become the service not-found error.
func TestService_GetClass_NotFound(t *testing.T) {
	repository := &fakeQuerier{getClassFn: func(context.Context, int32) (repo.Class, error) {
		return repo.Class{}, pgx.ErrNoRows
	}}
	_, err := NewService(repository).GetClass(context.Background(), 7)
	if !errors.Is(err, ErrClassNotFound) {
		t.Errorf("expected ErrClassNotFound; got %v", err)
	}
}

// verifies class input is trimmed and converted into repository parameters.
func TestService_CreateClass(t *testing.T) {
	wantParams := repo.CreateClassParams{Name: "Biology", Description: "Life science", TotalSeats: 30}
	want := repo.Class{ID: 1, Name: wantParams.Name, Description: wantParams.Description, TotalSeats: 30, SeatsTaken: 0}
	repositoryCalled := false
	repository := &fakeQuerier{createClassFn: func(_ context.Context, params repo.CreateClassParams) (repo.Class, error) {
		repositoryCalled = true
		if params != wantParams {
			t.Errorf("expected params %+v; got %+v", wantParams, params)
		}
		return want, nil
	}}

	got, err := NewService(repository).CreateClass(context.Background(), CreateClassInput{
		Name: " Biology ", Description: " Life science ", TotalSeats: 30,
	})
	if err != nil {
		t.Fatalf("CreateClass returned an unexpected error: %v", err)
	}
	if !repositoryCalled {
		t.Fatal("expected repository CreateClass method to be called")
	}
	if got != want {
		t.Errorf("expected class %+v; got %+v", want, got)
	}
}

// verifies blank required fields are rejected before repository coordination.
func TestService_CreateClass_InvalidInput(t *testing.T) {
	inputs := []CreateClassInput{
		{Name: "", Description: "Life science", TotalSeats: 30},
		{Name: "Biology", Description: "   ", TotalSeats: 30},
		{Name: "Biology", Description: "Life science"},
		{Name: "Biology", Description: "Life science", TotalSeats: -1},
	}
	for _, input := range inputs {
		_, err := NewService(&fakeQuerier{}).CreateClass(context.Background(), input)
		if !errors.Is(err, ErrInvalidClassInput) {
			t.Errorf("expected ErrInvalidClassInput for %+v; got %v", input, err)
		}
	}
}

// verifies deletion coordinates with the repository and detects missing classes.
func TestService_DeleteClass(t *testing.T) {
	tests := []struct {
		name    string
		rows    int64
		wantErr error
	}{
		{name: "deleted", rows: 1},
		{name: "not found", rows: 0, wantErr: ErrClassNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &fakeQuerier{deleteClassFn: func(_ context.Context, classID int32) (int64, error) {
				if classID != 7 {
					t.Errorf("expected class ID 7; got %d", classID)
				}
				return test.rows, nil
			}}
			err := NewService(repository).DeleteClass(context.Background(), 7)
			if !errors.Is(err, test.wantErr) {
				t.Errorf("expected error %v; got %v", test.wantErr, err)
			}
		})
	}
}

// verifies repository errors are returned by service operations.
func TestService_RepositoryErrors(t *testing.T) {
	wantErr := errors.New("repository unavailable")
	repository := &fakeQuerier{
		listClassesFn: func(context.Context, repo.ListClassesParams) ([]repo.Class, error) { return nil, wantErr },
		getClassFn:    func(context.Context, int32) (repo.Class, error) { return repo.Class{}, wantErr },
		createClassFn: func(context.Context, repo.CreateClassParams) (repo.Class, error) { return repo.Class{}, wantErr },
		deleteClassFn: func(context.Context, int32) (int64, error) { return 0, wantErr },
	}
	service := NewService(repository)

	if _, err := service.ListClasses(context.Background(), ListClassesInput{Limit: 20}); !errors.Is(err, wantErr) {
		t.Errorf("expected list repository error; got %v", err)
	}
	if _, err := service.GetClass(context.Background(), 1); !errors.Is(err, wantErr) {
		t.Errorf("expected get repository error; got %v", err)
	}
	if _, err := service.CreateClass(context.Background(), CreateClassInput{Name: "Biology", Description: "Life science", TotalSeats: 30}); !errors.Is(err, wantErr) {
		t.Errorf("expected create repository error; got %v", err)
	}
	if err := service.DeleteClass(context.Background(), 1); !errors.Is(err, wantErr) {
		t.Errorf("expected delete repository error; got %v", err)
	}
}
