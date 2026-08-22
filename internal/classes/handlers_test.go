package classes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

type fakeService struct {
	listClassesFn func(context.Context, ListClassesInput) ([]repo.Class, error)
	getClassFn    func(context.Context, int32) (repo.Class, error)
	createClassFn func(context.Context, CreateClassInput) (repo.Class, error)
	deleteClassFn func(context.Context, int32) error
}

func (f *fakeService) ListClasses(ctx context.Context, input ListClassesInput) ([]repo.Class, error) {
	if f.listClassesFn == nil {
		panic("ListClasses should not be called")
	}
	return f.listClassesFn(ctx, input)
}

func (f *fakeService) GetClass(ctx context.Context, classID int32) (repo.Class, error) {
	if f.getClassFn == nil {
		panic("GetClass should not be called")
	}
	return f.getClassFn(ctx, classID)
}

func (f *fakeService) CreateClass(ctx context.Context, input CreateClassInput) (repo.Class, error) {
	if f.createClassFn == nil {
		panic("CreateClass should not be called")
	}
	return f.createClassFn(ctx, input)
}

func (f *fakeService) DeleteClass(ctx context.Context, classID int32) error {
	if f.deleteClassFn == nil {
		panic("DeleteClass should not be called")
	}
	return f.deleteClassFn(ctx, classID)
}

// verifies list query parameters are delegated and classes are returned as JSON.
func TestHandler_ListClasses(t *testing.T) {
	wantInput := ListClassesInput{Name: "Biology", Limit: 30, Offset: 5}
	wantClasses := []repo.Class{{ID: 1, Name: "Biology", Description: "Life science"}}
	serviceCalled := false
	service := &fakeService{
		listClassesFn: func(_ context.Context, input ListClassesInput) ([]repo.Class, error) {
			serviceCalled = true
			if input != wantInput {
				t.Errorf("expected input %+v; got %+v", wantInput, input)
			}
			return wantClasses, nil
		},
	}

	handler := NewHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/classes?name=%20Biology%20&limit=30&offset=5", nil)
	recorder := httptest.NewRecorder()

	handler.ListClasses(recorder, request)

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
	if !reflect.DeepEqual(got, wantClasses) {
		t.Errorf("expected classes %+v; got %+v", wantClasses, got)
	}
}

// verifies omitted list parameters use pagination defaults.
func TestHandler_ListClasses_DefaultPagination(t *testing.T) {
	service := &fakeService{
		listClassesFn: func(_ context.Context, input ListClassesInput) ([]repo.Class, error) {
			if input != (ListClassesInput{Limit: 20}) {
				t.Errorf("expected default list input; got %+v", input)
			}
			return []repo.Class{}, nil
		},
	}

	recorder := httptest.NewRecorder()
	NewHandler(service).ListClasses(recorder, httptest.NewRequest(http.MethodGet, "/classes", nil))

	if recorder.Code != http.StatusOK {
		t.Errorf("expected status %d; got %d", http.StatusOK, recorder.Code)
	}
}

// verifies invalid list parameters return 400 without service delegation.
func TestHandler_ListClasses_InvalidQueryParameters(t *testing.T) {
	targets := []string{
		"/classes?limit=0",
		"/classes?limit=invalid",
		"/classes?offset=-1",
		"/classes?offset=invalid",
	}

	for _, target := range targets {
		t.Run(target, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			NewHandler(&fakeService{}).ListClasses(recorder, httptest.NewRequest(http.MethodGet, target, nil))
			if recorder.Code != http.StatusBadRequest {
				t.Errorf("expected status %d; got %d", http.StatusBadRequest, recorder.Code)
			}
		})
	}
}

// verifies list service failures return 500.
func TestHandler_ListClasses_ServiceError(t *testing.T) {
	service := &fakeService{
		listClassesFn: func(context.Context, ListClassesInput) ([]repo.Class, error) {
			return nil, errors.New("service unavailable")
		},
	}
	recorder := httptest.NewRecorder()
	NewHandler(service).ListClasses(recorder, httptest.NewRequest(http.MethodGet, "/classes", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d; got %d", http.StatusInternalServerError, recorder.Code)
	}
}

// verifies a class lookup delegates the ID and returns the class as JSON.
func TestHandler_GetClass(t *testing.T) {
	want := repo.Class{ID: 7, Name: "Biology", Description: "Life science"}
	service := &fakeService{
		getClassFn: func(_ context.Context, classID int32) (repo.Class, error) {
			if classID != want.ID {
				t.Errorf("expected class ID %d; got %d", want.ID, classID)
			}
			return want, nil
		},
	}
	handler := NewHandler(service)
	router := chi.NewRouter()
	router.Get("/classes/{class_id}", handler.GetClass)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/classes/7", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d; got %d", http.StatusOK, recorder.Code)
	}
	var got repo.Class
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if got != want {
		t.Errorf("expected class %+v; got %+v", want, got)
	}
}

// verifies lookup validation, not-found, and service-error responses.
func TestHandler_GetClass_Errors(t *testing.T) {
	tests := []struct {
		name       string
		classID    string
		service    *fakeService
		wantStatus int
	}{
		{name: "invalid ID", classID: "invalid", service: &fakeService{}, wantStatus: http.StatusBadRequest},
		{name: "not found", classID: "9", service: &fakeService{getClassFn: func(context.Context, int32) (repo.Class, error) {
			return repo.Class{}, ErrClassNotFound
		}}, wantStatus: http.StatusNotFound},
		{name: "service error", classID: "9", service: &fakeService{getClassFn: func(context.Context, int32) (repo.Class, error) {
			return repo.Class{}, errors.New("service unavailable")
		}}, wantStatus: http.StatusInternalServerError},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := NewHandler(test.service)
			router := chi.NewRouter()
			router.Get("/classes/{class_id}", handler.GetClass)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/classes/"+test.classID, nil))
			if recorder.Code != test.wantStatus {
				t.Errorf("expected status %d; got %d", test.wantStatus, recorder.Code)
			}
		})
	}
}

// verifies valid JSON delegates class input and returns the created class.
func TestHandler_CreateClass(t *testing.T) {
	wantInput := CreateClassInput{Name: "Biology", Description: "Life science", TotalSeats: 30}
	wantClass := repo.Class{ID: 1, Name: wantInput.Name, Description: wantInput.Description, TotalSeats: 30, SeatsTaken: 0}
	serviceCalled := false
	service := &fakeService{
		createClassFn: func(_ context.Context, input CreateClassInput) (repo.Class, error) {
			serviceCalled = true
			if input != wantInput {
				t.Errorf("expected input %+v; got %+v", wantInput, input)
			}
			return wantClass, nil
		},
	}
	request := httptest.NewRequest(http.MethodPost, "/classes", strings.NewReader(`{
		"name": "Biology",
		"description": "Life science",
		"total_seats": 30
	}`))
	recorder := httptest.NewRecorder()

	NewHandler(service).CreateClass(recorder, request)

	if !serviceCalled {
		t.Fatal("expected CreateClass service method to be called")
	}
	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d; got %d", http.StatusCreated, recorder.Code)
	}
	var got repo.Class
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if got != wantClass {
		t.Errorf("expected class %+v; got %+v", wantClass, got)
	}
}

// verifies missing or non-positive capacity returns 400 without repository coordination.
func TestHandler_CreateClass_InvalidTotalSeats(t *testing.T) {
	bodies := []string{
		`{"name":"Biology","description":"Life science"}`,
		`{"name":"Biology","description":"Life science","total_seats":0}`,
		`{"name":"Biology","description":"Life science","total_seats":-1}`,
	}

	for _, body := range bodies {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/classes", strings.NewReader(body))
		NewHandler(NewService(&fakeQuerier{})).CreateClass(recorder, request)

		if recorder.Code != http.StatusBadRequest {
			t.Errorf("expected status %d for body %s; got %d", http.StatusBadRequest, body, recorder.Code)
		}
	}
}

// verifies malformed or unknown JSON returns 400 without service delegation.
func TestHandler_CreateClass_InvalidRequest(t *testing.T) {
	bodies := []string{
		`{"name":`,
		`{"name":"Biology","description":"Life science","credits":3}`,
	}
	for _, body := range bodies {
		recorder := httptest.NewRecorder()
		NewHandler(&fakeService{}).CreateClass(recorder, httptest.NewRequest(http.MethodPost, "/classes", strings.NewReader(body)))
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("expected status %d; got %d", http.StatusBadRequest, recorder.Code)
		}
	}
}

// verifies class validation and service failures map to the expected responses.
func TestHandler_CreateClass_ServiceErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "invalid input", err: ErrInvalidClassInput, wantStatus: http.StatusBadRequest},
		{name: "service error", err: errors.New("service unavailable"), wantStatus: http.StatusInternalServerError},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &fakeService{createClassFn: func(context.Context, CreateClassInput) (repo.Class, error) {
				return repo.Class{}, test.err
			}}
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/classes", strings.NewReader(`{"name":"Biology","description":"Life science","total_seats":30}`))
			NewHandler(service).CreateClass(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Errorf("expected status %d; got %d", test.wantStatus, recorder.Code)
			}
		})
	}
}

// verifies deletion delegates the ID and returns 204 without a body.
func TestHandler_DeleteClass(t *testing.T) {
	serviceCalled := false
	service := &fakeService{deleteClassFn: func(_ context.Context, classID int32) error {
		serviceCalled = true
		if classID != 7 {
			t.Errorf("expected class ID 7; got %d", classID)
		}
		return nil
	}}
	handler := NewHandler(service)
	router := chi.NewRouter()
	router.Delete("/classes/{class_id}", handler.DeleteClass)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, "/classes/7", nil))

	if !serviceCalled {
		t.Fatal("expected DeleteClass service method to be called")
	}
	if recorder.Code != http.StatusNoContent {
		t.Errorf("expected status %d; got %d", http.StatusNoContent, recorder.Code)
	}
	if recorder.Body.Len() != 0 {
		t.Errorf("expected empty response body; got %q", recorder.Body.String())
	}
}

// verifies deletion validation, not-found, and service-error responses.
func TestHandler_DeleteClass_Errors(t *testing.T) {
	tests := []struct {
		name       string
		classID    string
		service    *fakeService
		wantStatus int
	}{
		{name: "invalid ID", classID: "0", service: &fakeService{}, wantStatus: http.StatusBadRequest},
		{name: "not found", classID: "9", service: &fakeService{deleteClassFn: func(context.Context, int32) error {
			return ErrClassNotFound
		}}, wantStatus: http.StatusNotFound},
		{name: "service error", classID: "9", service: &fakeService{deleteClassFn: func(context.Context, int32) error {
			return errors.New("service unavailable")
		}}, wantStatus: http.StatusInternalServerError},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := NewHandler(test.service)
			router := chi.NewRouter()
			router.Delete("/classes/{class_id}", handler.DeleteClass)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, "/classes/"+test.classID, nil))
			if recorder.Code != test.wantStatus {
				t.Errorf("expected status %d; got %d", test.wantStatus, recorder.Code)
			}
		})
	}
}
