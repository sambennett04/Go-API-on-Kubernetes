package students

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

type fakeService struct {
	listStudentsFn        func(context.Context) ([]repo.Student, error)
	enrollStudentInUnivFn func(context.Context, EnrollStudentInput) (repo.Student, error)
}

func (f *fakeService) ListStudents(
	ctx context.Context,
) ([]repo.Student, error) {
	if f.listStudentsFn == nil {
		panic("ListStudents should not be called")
	}

	return f.listStudentsFn(ctx)
}

func (f *fakeService) EnrollStudentInUniv(
	ctx context.Context,
	input EnrollStudentInput,
) (repo.Student, error) {
	if f.enrollStudentInUnivFn == nil {
		panic("EnrollStudentInUniv should not be called")
	}

	return f.enrollStudentInUnivFn(ctx, input)
}

// verifies that a successful service call returns 200 and the expected students as JSON.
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

// verifies that a service failure returns 500.
func TestHandler_ListStudents_ServiceError(t *testing.T) {
	serviceCalled := false
	service := &fakeService{
		listStudentsFn: func(context.Context) ([]repo.Student, error) {
			serviceCalled = true
			return nil, errors.New("service unavailable")
		},
	}

	handler := NewHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/students", nil)
	recorder := httptest.NewRecorder()

	handler.ListStudents(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()

	if !serviceCalled {
		t.Error("expected ListStudents service method to be called")
	}

	if response.StatusCode != http.StatusInternalServerError {
		t.Errorf(
			"expected status %d; got %d",
			http.StatusInternalServerError,
			response.StatusCode,
		)
	}
}

// verifies that valid JSON produces the expected service input and a 201 response.
func TestHandler_EnrollStudentInUniv(t *testing.T) {
	wantInput := EnrollStudentInput{
		FirstName:      "Ada",
		LastName:       "Lovelace",
		DateOfBirth:    time.Date(2001, time.April, 15, 0, 0, 0, 0, time.UTC),
		Classification: repo.StudentClassificationSenior,
	}
	wantStudent := repo.Student{
		ID:             1,
		FirstName:      wantInput.FirstName,
		LastName:       wantInput.LastName,
		Classification: wantInput.Classification,
		DateOfBirth: pgtype.Date{
			Time:  wantInput.DateOfBirth,
			Valid: true,
		},
	}

	serviceCalled := false
	service := &fakeService{
		enrollStudentInUnivFn: func(_ context.Context, gotInput EnrollStudentInput) (repo.Student, error) {
			serviceCalled = true
			if !reflect.DeepEqual(gotInput, wantInput) {
				t.Errorf("expected service input %+v; got %+v", wantInput, gotInput)
			}
			return wantStudent, nil
		},
	}

	handler := NewHandler(service)
	request := httptest.NewRequest(
		http.MethodPost,
		"/students",
		strings.NewReader(`{
			"first_name": "Ada",
			"last_name": "Lovelace",
			"date_of_birth": "2001-04-15",
			"classification": "senior"
		}`),
	)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.EnrollStudentInUniv(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()

	if !serviceCalled {
		t.Fatal("expected EnrollStudentInUniv service method to be called")
	}

	if response.StatusCode != http.StatusCreated {
		t.Fatalf(
			"expected status %d; got %d",
			http.StatusCreated,
			response.StatusCode,
		)
	}

	var gotStudent repo.Student
	if err := json.NewDecoder(response.Body).Decode(&gotStudent); err != nil {
		t.Fatalf("decode response body: %v", err)
	}

	if !reflect.DeepEqual(gotStudent, wantStudent) {
		t.Errorf("expected student %+v; got %+v", wantStudent, gotStudent)
	}
}

// verifies that invalid input returns 400 without calling the service.
func TestHandler_EnrollStudentInUniv_InvalidRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "malformed JSON",
			body: `{"first_name":`,
		},
		{
			name: "invalid date",
			body: `{
				"first_name": "Ada",
				"last_name": "Lovelace",
				"date_of_birth": "April 15, 2001",
				"classification": "senior"
			}`,
		},
		{
			name: "invalid classification",
			body: `{
				"first_name": "Ada",
				"last_name": "Lovelace",
				"date_of_birth": "2001-04-15",
				"classification": "graduate"
			}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			serviceCalled := false
			service := &fakeService{
				enrollStudentInUnivFn: func(context.Context, EnrollStudentInput) (repo.Student, error) {
					serviceCalled = true
					return repo.Student{}, nil
				},
			}

			handler := NewHandler(service)
			request := httptest.NewRequest(
				http.MethodPost,
				"/students",
				strings.NewReader(test.body),
			)
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()

			handler.EnrollStudentInUniv(recorder, request)

			response := recorder.Result()
			defer response.Body.Close()

			if serviceCalled {
				t.Error("expected service not to be called for invalid request")
			}

			if response.StatusCode != http.StatusBadRequest {
				t.Errorf(
					"expected status %d; got %d",
					http.StatusBadRequest,
					response.StatusCode,
				)
			}
		})
	}
}

// verifies that an enrollment service failure returns 500.
func TestHandler_EnrollStudentInUniv_ServiceError(t *testing.T) {
	serviceCalled := false
	service := &fakeService{
		enrollStudentInUnivFn: func(context.Context, EnrollStudentInput) (repo.Student, error) {
			serviceCalled = true
			return repo.Student{}, errors.New("service unavailable")
		},
	}

	handler := NewHandler(service)
	request := httptest.NewRequest(
		http.MethodPost,
		"/students",
		strings.NewReader(`{
			"first_name": "Ada",
			"last_name": "Lovelace",
			"date_of_birth": "2001-04-15",
			"classification": "senior"
		}`),
	)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.EnrollStudentInUniv(recorder, request)

	response := recorder.Result()
	defer response.Body.Close()

	if !serviceCalled {
		t.Error("expected EnrollStudentInUniv service method to be called")
	}

	if response.StatusCode != http.StatusInternalServerError {
		t.Errorf(
			"expected status %d; got %d",
			http.StatusInternalServerError,
			response.StatusCode,
		)
	}
}
