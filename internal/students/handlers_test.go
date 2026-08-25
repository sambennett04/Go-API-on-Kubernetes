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

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

type fakeService struct {
	listStudentsFn        func(context.Context, ListStudentsInput) ([]repo.Student, error)
	listClassesFn         func(context.Context, int32) ([]repo.Class, error)
	getStudentFn          func(context.Context, int32) (repo.Student, error)
	deleteStudentFn       func(context.Context, int32) error
	enrollStudentInUnivFn func(context.Context, EnrollStudentInput) (repo.Student, error)
}

func (f *fakeService) ListClasses(ctx context.Context, studentID int32) ([]repo.Class, error) {
	if f.listClassesFn == nil {
		panic("ListClasses should not be called")
	}

	return f.listClassesFn(ctx, studentID)
}

func (f *fakeService) ListStudents(
	ctx context.Context,
	input ListStudentsInput,
) ([]repo.Student, error) {
	if f.listStudentsFn == nil {
		panic("ListStudents should not be called")
	}

	return f.listStudentsFn(ctx, input)
}

func (f *fakeService) GetStudent(ctx context.Context, studentID int32) (repo.Student, error) {
	if f.getStudentFn == nil {
		panic("GetStudent should not be called")
	}

	return f.getStudentFn(ctx, studentID)
}

func (f *fakeService) DeleteStudent(ctx context.Context, studentID int32) error {
	if f.deleteStudentFn == nil {
		panic("DeleteStudent should not be called")
	}

	return f.deleteStudentFn(ctx, studentID)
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
		listStudentsFn: func(ctx context.Context, input ListStudentsInput) ([]repo.Student, error) {
			if input != (ListStudentsInput{Limit: 20}) {
				t.Errorf("expected default list input; got %+v", input)
			}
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
		listStudentsFn: func(context.Context, ListStudentsInput) ([]repo.Student, error) {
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

// serveListClasses routes a request through Chi so path parameters are available.
func serveListClasses(service Service, studentID string) *httptest.ResponseRecorder {
	router := chi.NewRouter()
	router.Get("/students/{student_id}/classes", NewHandler(service).ListClasses)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/students/"+studentID+"/classes", nil)
	router.ServeHTTP(recorder, request)
	return recorder
}

// verifies a valid student ID returns the repository classes as JSON.
func TestHandler_ListClasses(t *testing.T) {
	want := []repo.Class{{ID: 11, Name: "Biology", Description: "Introductory biology", TotalSeats: 20, SeatsTaken: 7}}
	serviceCalled := false
	service := &fakeService{listClassesFn: func(_ context.Context, studentID int32) ([]repo.Class, error) {
		serviceCalled = true
		if studentID != 7 {
			t.Errorf("expected student ID 7; got %d", studentID)
		}
		return want, nil
	}}

	recorder := serveListClasses(service, "7")

	if !serviceCalled {
		t.Fatal("expected ListClasses service method to be called")
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d; got %d", http.StatusOK, recorder.Code)
	}
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected JSON content type; got %q", recorder.Header().Get("Content-Type"))
	}
	var got []repo.Class
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("expected classes %+v; got %+v", want, got)
	}
}

// verifies an empty service result is returned unchanged with a 200 response.
func TestHandler_ListClasses_Empty(t *testing.T) {
	service := &fakeService{listClassesFn: func(context.Context, int32) ([]repo.Class, error) {
		return nil, nil
	}}

	recorder := serveListClasses(service, "7")

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d; got %d", http.StatusOK, recorder.Code)
	}
	var got []repo.Class
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil classes; got %+v", got)
	}
}

// verifies invalid student IDs return 400 without service delegation.
func TestHandler_ListClasses_InvalidStudentID(t *testing.T) {
	studentIDs := []string{"invalid", "0", "-1", "2147483648"}
	for _, studentID := range studentIDs {
		t.Run(studentID, func(t *testing.T) {
			recorder := serveListClasses(&fakeService{}, studentID)
			if recorder.Code != http.StatusBadRequest {
				t.Errorf("expected status %d; got %d", http.StatusBadRequest, recorder.Code)
			}
		})
	}
}

// verifies service failures return a generic 500 response.
func TestHandler_ListClasses_ServiceError(t *testing.T) {
	service := &fakeService{listClassesFn: func(context.Context, int32) ([]repo.Class, error) {
		return nil, errors.New("raw database detail")
	}}

	recorder := serveListClasses(service, "7")

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d; got %d", http.StatusInternalServerError, recorder.Code)
	}
	if got := strings.TrimSpace(recorder.Body.String()); got != "internal server error" {
		t.Errorf("expected generic error response; got %q", got)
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

// verifies student input validation failures from the service return 400.
func TestHandler_EnrollStudentInUniv_InvalidStudentInput(t *testing.T) {
	serviceCalled := false
	service := &fakeService{
		enrollStudentInUnivFn: func(context.Context, EnrollStudentInput) (repo.Student, error) {
			serviceCalled = true
			return repo.Student{}, ErrInvalidStudentInput
		},
	}

	handler := NewHandler(service)
	request := httptest.NewRequest(
		http.MethodPost,
		"/students",
		strings.NewReader(`{
			"first_name": "",
			"last_name": "Lovelace",
			"date_of_birth": "2001-04-15",
			"classification": "senior"
		}`),
	)
	recorder := httptest.NewRecorder()

	handler.EnrollStudentInUniv(recorder, request)

	if !serviceCalled {
		t.Fatal("expected EnrollStudentInUniv service method to be called")
	}
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("expected status %d; got %d", http.StatusBadRequest, recorder.Code)
	}
}

// verifies that list query parameters are converted into service input.
func TestHandler_ListStudents_QueryParameters(t *testing.T) {
	wantInput := ListStudentsInput{Name: "Ada", Limit: 35, Offset: 10}
	serviceCalled := false
	service := &fakeService{
		listStudentsFn: func(_ context.Context, input ListStudentsInput) ([]repo.Student, error) {
			serviceCalled = true
			if input != wantInput {
				t.Errorf("expected input %+v; got %+v", wantInput, input)
			}
			return []repo.Student{}, nil
		},
	}

	handler := NewHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/students?name=%20Ada%20&limit=35&offset=10", nil)
	recorder := httptest.NewRecorder()

	handler.ListStudents(recorder, request)

	if !serviceCalled {
		t.Fatal("expected ListStudents service method to be called")
	}
	if recorder.Code != http.StatusOK {
		t.Errorf("expected status %d; got %d", http.StatusOK, recorder.Code)
	}
}

// verifies that invalid list query parameters return 400 without calling the service.
func TestHandler_ListStudents_InvalidQueryParameters(t *testing.T) {
	tests := []string{
		"/students?limit=0",
		"/students?limit=invalid",
		"/students?offset=-1",
		"/students?offset=invalid",
	}

	for _, target := range tests {
		t.Run(target, func(t *testing.T) {
			handler := NewHandler(&fakeService{})
			request := httptest.NewRequest(http.MethodGet, target, nil)
			recorder := httptest.NewRecorder()

			handler.ListStudents(recorder, request)

			if recorder.Code != http.StatusBadRequest {
				t.Errorf("expected status %d; got %d", http.StatusBadRequest, recorder.Code)
			}
		})
	}
}

// verifies that a student lookup delegates the ID and returns the student as JSON.
func TestHandler_GetStudent(t *testing.T) {
	want := repo.Student{ID: 7, FirstName: "Ada", LastName: "Lovelace"}
	service := &fakeService{
		getStudentFn: func(_ context.Context, studentID int32) (repo.Student, error) {
			if studentID != want.ID {
				t.Errorf("expected student ID %d; got %d", want.ID, studentID)
			}
			return want, nil
		},
	}

	handler := NewHandler(service)
	router := chi.NewRouter()
	router.Get("/students/{student_id}", handler.GetStudent)
	request := httptest.NewRequest(http.MethodGet, "/students/7", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d; got %d", http.StatusOK, recorder.Code)
	}
	var got repo.Student
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("expected student %+v; got %+v", want, got)
	}
}

// verifies lookup validation and not-found responses.
func TestHandler_GetStudent_Errors(t *testing.T) {
	tests := []struct {
		name       string
		studentID  string
		service    *fakeService
		wantStatus int
	}{
		{name: "invalid ID", studentID: "invalid", service: &fakeService{}, wantStatus: http.StatusBadRequest},
		{
			name:      "not found",
			studentID: "9",
			service: &fakeService{getStudentFn: func(context.Context, int32) (repo.Student, error) {
				return repo.Student{}, ErrStudentNotFound
			}},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := NewHandler(test.service)
			router := chi.NewRouter()
			router.Get("/students/{student_id}", handler.GetStudent)
			request := httptest.NewRequest(http.MethodGet, "/students/"+test.studentID, nil)
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Errorf("expected status %d; got %d", test.wantStatus, recorder.Code)
			}
		})
	}
}

// verifies that student deletion delegates the ID and returns 204.
func TestHandler_DeleteStudent(t *testing.T) {
	serviceCalled := false
	service := &fakeService{
		deleteStudentFn: func(_ context.Context, studentID int32) error {
			serviceCalled = true
			if studentID != 7 {
				t.Errorf("expected student ID 7; got %d", studentID)
			}
			return nil
		},
	}

	handler := NewHandler(service)
	router := chi.NewRouter()
	router.Delete("/students/{student_id}", handler.DeleteStudent)
	request := httptest.NewRequest(http.MethodDelete, "/students/7", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if !serviceCalled {
		t.Fatal("expected DeleteStudent service method to be called")
	}
	if recorder.Code != http.StatusNoContent {
		t.Errorf("expected status %d; got %d", http.StatusNoContent, recorder.Code)
	}
	if recorder.Body.Len() != 0 {
		t.Errorf("expected empty response body; got %q", recorder.Body.String())
	}
}

// verifies deletion validation and not-found responses.
func TestHandler_DeleteStudent_Errors(t *testing.T) {
	tests := []struct {
		name       string
		studentID  string
		service    *fakeService
		wantStatus int
	}{
		{name: "invalid ID", studentID: "0", service: &fakeService{}, wantStatus: http.StatusBadRequest},
		{
			name:      "not found",
			studentID: "9",
			service: &fakeService{deleteStudentFn: func(context.Context, int32) error {
				return ErrStudentNotFound
			}},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := NewHandler(test.service)
			router := chi.NewRouter()
			router.Delete("/students/{student_id}", handler.DeleteStudent)
			request := httptest.NewRequest(http.MethodDelete, "/students/"+test.studentID, nil)
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Errorf("expected status %d; got %d", test.wantStatus, recorder.Code)
			}
		})
	}
}
