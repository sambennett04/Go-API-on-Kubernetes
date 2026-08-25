package enrollments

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
)

type fakeService struct {
	addClassesFn  func(context.Context, AddClassesInput) ([]EnrollmentLogItem, error)
	dropClassesFn func(context.Context, DropClassesInput) ([]EnrollmentLogItem, error)
}

func (f *fakeService) AddClasses(ctx context.Context, input AddClassesInput) ([]EnrollmentLogItem, error) {
	if f.addClassesFn == nil {
		panic("AddClasses should not be called")
	}
	return f.addClassesFn(ctx, input)
}

func (f *fakeService) DropClasses(ctx context.Context, input DropClassesInput) ([]EnrollmentLogItem, error) {
	if f.dropClassesFn == nil {
		panic("DropClasses should not be called")
	}
	return f.dropClassesFn(ctx, input)
}

// serveAddClasses routes a request through Chi so path parameters are available.
func serveAddClasses(service Service, studentID, body string) *httptest.ResponseRecorder {
	router := chi.NewRouter()
	router.Post("/students/{student_id}/classes/", NewHandler(service).AddClasses)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/students/"+studentID+"/classes/",
		strings.NewReader(body),
	)
	router.ServeHTTP(recorder, request)
	return recorder
}

// verifies valid path and body values are converted and delegated to the service.
func TestHandler_AddClasses(t *testing.T) {
	wantInput := AddClassesInput{StudentID: 7, ClassIDs: []int32{11, 12}}
	wantLog := []EnrollmentLogItem{
		{Action: enrollmentActionAdd, ClassID: 11, Succeeded: true},
		{Action: enrollmentActionAdd, ClassID: 12, Succeeded: false, Error: "class does not exist or is full"},
	}
	serviceCalled := false
	service := &fakeService{addClassesFn: func(_ context.Context, input AddClassesInput) ([]EnrollmentLogItem, error) {
		serviceCalled = true
		if !reflect.DeepEqual(input, wantInput) {
			t.Errorf("expected input %+v; got %+v", wantInput, input)
		}
		return wantLog, nil
	}}

	recorder := serveAddClasses(service, "7", `{"class_ids":[11,12]}`)

	if !serviceCalled {
		t.Fatal("expected AddClasses service method to be called")
	}
	if recorder.Code != http.StatusMultiStatus {
		t.Fatalf("expected status %d; got %d", http.StatusMultiStatus, recorder.Code)
	}
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected JSON content type; got %q", recorder.Header().Get("Content-Type"))
	}
	var got []EnrollmentLogItem
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if !reflect.DeepEqual(got, wantLog) {
		t.Errorf("expected enrollment log %+v; got %+v", wantLog, got)
	}
}

// serveDropClasses routes a request through Chi so path parameters are available.
func serveDropClasses(service Service, studentID, body string) *httptest.ResponseRecorder {
	router := chi.NewRouter()
	router.Post("/students/{student_id}/classes/drop", NewHandler(service).DropClasses)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/students/"+studentID+"/classes/drop",
		strings.NewReader(body),
	)
	router.ServeHTTP(recorder, request)
	return recorder
}

// verifies valid drop input is delegated and an all-success batch returns 200.
func TestHandler_DropClasses(t *testing.T) {
	wantInput := DropClassesInput{StudentID: 7, ClassIDs: []int32{11, 12}}
	wantLog := []EnrollmentLogItem{
		{Action: enrollmentActionDrop, ClassID: 11, Succeeded: true},
		{Action: enrollmentActionDrop, ClassID: 12, Succeeded: true},
	}
	serviceCalled := false
	service := &fakeService{dropClassesFn: func(_ context.Context, input DropClassesInput) ([]EnrollmentLogItem, error) {
		serviceCalled = true
		if !reflect.DeepEqual(input, wantInput) {
			t.Errorf("expected input %+v; got %+v", wantInput, input)
		}
		return wantLog, nil
	}}

	recorder := serveDropClasses(service, "7", `{"class_ids":[11,12]}`)

	if !serviceCalled {
		t.Fatal("expected DropClasses service method to be called")
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d; got %d", http.StatusOK, recorder.Code)
	}
	if recorder.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected JSON content type; got %q", recorder.Header().Get("Content-Type"))
	}
	var got []EnrollmentLogItem
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if !reflect.DeepEqual(got, wantLog) {
		t.Errorf("expected enrollment log %+v; got %+v", wantLog, got)
	}
}

// verifies partial and complete per-class failures return multi-status.
func TestHandler_DropClasses_MultiStatus(t *testing.T) {
	tests := []struct {
		name    string
		results []EnrollmentLogItem
	}{
		{
			name: "partial failure",
			results: []EnrollmentLogItem{
				{Action: enrollmentActionDrop, ClassID: 11, Succeeded: true},
				{Action: enrollmentActionDrop, ClassID: 12, Error: ErrNotEnrolled.Error()},
			},
		},
		{
			name: "all failure",
			results: []EnrollmentLogItem{
				{Action: enrollmentActionDrop, ClassID: 11, Error: ErrNotEnrolled.Error()},
				{Action: enrollmentActionDrop, ClassID: 12, Error: ErrNotEnrolled.Error()},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &fakeService{dropClassesFn: func(context.Context, DropClassesInput) ([]EnrollmentLogItem, error) {
				return test.results, nil
			}}
			recorder := serveDropClasses(service, "7", `{"class_ids":[11,12]}`)
			if recorder.Code != http.StatusMultiStatus {
				t.Errorf("expected status %d; got %d", http.StatusMultiStatus, recorder.Code)
			}
		})
	}
}

// verifies invalid student IDs return 400 without service delegation.
func TestHandler_DropClasses_InvalidStudentID(t *testing.T) {
	studentIDs := []string{"invalid", "0", "-1", "2147483648"}
	for _, studentID := range studentIDs {
		t.Run(studentID, func(t *testing.T) {
			recorder := serveDropClasses(&fakeService{}, studentID, `{"class_ids":[11]}`)
			if recorder.Code != http.StatusBadRequest {
				t.Errorf("expected status %d; got %d", http.StatusBadRequest, recorder.Code)
			}
		})
	}
}

// verifies invalid class ID lists return 400 without service delegation.
func TestHandler_DropClasses_InvalidClassIDs(t *testing.T) {
	bodies := []string{
		`{"class_ids":null}`,
		`{"class_ids":[]}`,
		`{"class_ids":[0]}`,
		`{"class_ids":[-1]}`,
		`{"class_ids":[2147483648]}`,
		`{"class_ids":[9223372036854775807]}`,
	}
	for _, body := range bodies {
		t.Run(body, func(t *testing.T) {
			recorder := serveDropClasses(&fakeService{}, "7", body)
			if recorder.Code != http.StatusBadRequest {
				t.Errorf("expected status %d; got %d", http.StatusBadRequest, recorder.Code)
			}
		})
	}
}

// verifies malformed and unknown JSON return 400 without service delegation.
func TestHandler_DropClasses_InvalidRequestBody(t *testing.T) {
	bodies := []string{
		`{"class_ids":`,
		`{"class_ids":[11],"student_id":7}`,
		`{"classes":[11]}`,
	}
	for _, body := range bodies {
		t.Run(body, func(t *testing.T) {
			recorder := serveDropClasses(&fakeService{}, "7", body)
			if recorder.Code != http.StatusBadRequest {
				t.Errorf("expected status %d; got %d", http.StatusBadRequest, recorder.Code)
			}
		})
	}
}

// verifies top-level service errors map to their transport-level status codes.
func TestHandler_DropClasses_ServiceErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "duplicate classes", err: ErrDuplicateClassIDs, wantStatus: http.StatusBadRequest, wantBody: ErrDuplicateClassIDs.Error()},
		{name: "missing student", err: ErrStudentNotFound, wantStatus: http.StatusNotFound, wantBody: ErrStudentNotFound.Error()},
		{name: "unexpected error", err: errors.New("raw database detail"), wantStatus: http.StatusInternalServerError, wantBody: "internal server error"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &fakeService{dropClassesFn: func(context.Context, DropClassesInput) ([]EnrollmentLogItem, error) {
				return nil, test.err
			}}
			recorder := serveDropClasses(service, "7", `{"class_ids":[11]}`)
			if recorder.Code != test.wantStatus {
				t.Errorf("expected status %d; got %d", test.wantStatus, recorder.Code)
			}
			if got := strings.TrimSpace(recorder.Body.String()); got != test.wantBody {
				t.Errorf("expected response body %q; got %q", test.wantBody, got)
			}
		})
	}
}

// verifies invalid student IDs return 400 without service delegation.
func TestHandler_AddClasses_InvalidStudentID(t *testing.T) {
	studentIDs := []string{"invalid", "0", "-1", "2147483648"}
	for _, studentID := range studentIDs {
		t.Run(studentID, func(t *testing.T) {
			recorder := serveAddClasses(&fakeService{}, studentID, `{"class_ids":[11]}`)
			if recorder.Code != http.StatusBadRequest {
				t.Errorf("expected status %d; got %d", http.StatusBadRequest, recorder.Code)
			}
		})
	}
}

// verifies invalid class ID lists return 400 without service delegation.
func TestHandler_AddClasses_InvalidClassIDs(t *testing.T) {
	bodies := []string{
		`{"class_ids":null}`,
		`{"class_ids":[]}`,
		`{"class_ids":[0]}`,
		`{"class_ids":[-1]}`,
		`{"class_ids":[2147483648]}`,
		`{"class_ids":[9223372036854775807]}`,
	}
	for _, body := range bodies {
		t.Run(body, func(t *testing.T) {
			recorder := serveAddClasses(&fakeService{}, "7", body)
			if recorder.Code != http.StatusBadRequest {
				t.Errorf("expected status %d; got %d", http.StatusBadRequest, recorder.Code)
			}
		})
	}
}

// verifies malformed and unknown JSON return 400 without service delegation.
func TestHandler_AddClasses_InvalidRequestBody(t *testing.T) {
	bodies := []string{
		`{"class_ids":`,
		`{"class_ids":[11],"student_id":7}`,
		`{"classes":[11]}`,
	}
	for _, body := range bodies {
		t.Run(body, func(t *testing.T) {
			recorder := serveAddClasses(&fakeService{}, "7", body)
			if recorder.Code != http.StatusBadRequest {
				t.Errorf("expected status %d; got %d", http.StatusBadRequest, recorder.Code)
			}
		})
	}
}

// verifies service errors map to their transport-level status codes.
func TestHandler_AddClasses_ServiceErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{name: "duplicate classes", err: ErrDuplicateClassIDs, wantStatus: http.StatusBadRequest, wantBody: ErrDuplicateClassIDs.Error()},
		{name: "missing student", err: ErrStudentNotFound, wantStatus: http.StatusNotFound, wantBody: ErrStudentNotFound.Error()},
		{name: "unexpected error", err: errors.New("raw database detail"), wantStatus: http.StatusInternalServerError, wantBody: "internal server error"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &fakeService{addClassesFn: func(context.Context, AddClassesInput) ([]EnrollmentLogItem, error) {
				return nil, test.err
			}}
			recorder := serveAddClasses(service, "7", `{"class_ids":[11]}`)
			if recorder.Code != test.wantStatus {
				t.Errorf("expected status %d; got %d", test.wantStatus, recorder.Code)
			}
			if got := strings.TrimSpace(recorder.Body.String()); got != test.wantBody {
				t.Errorf("expected response body %q; got %q", test.wantBody, got)
			}
		})
	}
}
