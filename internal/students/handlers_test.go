package students

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

type fakeService struct {
	//field that stores a function
	//lets each test decide how the fake service's ListStudent method should behave
	listStudentsFn func(context.Context) ([]repo.Student, error)
}

func (f *fakeService) ListStudents(
	ctx context.Context,
) ([]repo.Student, error) {
	return f.listStudentsFn(ctx)
}

func (f *fakeService) EnrollStudentInUniv(
	context.Context,
	EnrollStudentInput,
) (repo.Student, error) {
	panic("EnrollStudentInUniv should not be called")
}

// Test happy path of list students
func TestHandler_ListStudents(t *testing.T) {
	want := []repo.Student{
		{
			ID:             1,
			FirstName:      "Ada",
			LastName:       "Lovelace",
			Classification: repo.StudentClassificationSenior,
			DateOfBirth: pgtype.Date{
				Time:  time.Date(2001, time.April, 15, 0, 0, 0, 0, time.UTC),
				Valid: true,
			},
		},
	}

	service := &fakeService{
		listStudentsFn: func(ctx context.Context) ([]repo.Student, error) {
			return want, nil
		},
	}

	handler := NewHandler(service)

	request := httptest.NewRequest(http.MethodGet, "/students", nil)

	//ResponseRecorder captures everything written to it in place of a real http.ResponseWriter
	//We can then inspect its contents for our assertions
	recorder := httptest.NewRecorder()

	handler.ListStudents(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf(
			"expected status %d; got %d",
			http.StatusOK,
			response.StatusCode,
		)
	}

	if contentType := response.Header.Get("Content-Type"); contentType != "application/json" {
		t.Errorf(
			"expected Content-Type application/json; got %q",
			contentType,
		)
	}

	var got []repo.Student

	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("expected students %+v; got %+v", want, got)
	}
}
