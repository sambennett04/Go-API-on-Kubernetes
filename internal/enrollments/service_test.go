package enrollments

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v5"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

const (
	getStudentSQL       = `SELECT id, first_name, last_name, classification, date_of_birth`
	enrollInClassSQL    = `INSERT INTO enrollments`
	reserveClassSeatSQL = `UPDATE classes`
)

// newMockService creates a real SQLC query set backed by a mock pgx pool.
func newMockService(t *testing.T) (pgxmock.PgxPoolIface, Service) {
	t.Helper()
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("create pgx mock: %v", err)
	}
	t.Cleanup(mock.Close)
	return mock, NewService(repo.New(mock), mock)
}

// expectStudentLookup configures a successful transaction-bound student lookup.
func expectStudentLookup(mock pgxmock.PgxPoolIface, studentID int32) {
	mock.ExpectQuery(getStudentSQL).
		WithArgs(studentID).
		WillReturnRows(pgxmock.NewRows([]string{
			"id", "first_name", "last_name", "classification", "date_of_birth",
		}).AddRow(studentID, "Ada", "Lovelace", "senior", time.Date(2001, time.April, 15, 0, 0, 0, 0, time.UTC)))
}

// expectSuccessfulEnrollment configures all SQLC calls for one committed enrollment.
func expectSuccessfulEnrollment(mock pgxmock.PgxPoolIface, studentID, classID int32, enrolledAt time.Time) {
	mock.ExpectBegin()
	expectStudentLookup(mock, studentID)
	mock.ExpectQuery(enrollInClassSQL).
		WithArgs(studentID, classID).
		WillReturnRows(pgxmock.NewRows([]string{"student_id", "class_id", "enrolled_at"}).
			AddRow(studentID, classID, enrolledAt))
	mock.ExpectExec(reserveClassSeatSQL).
		WithArgs(classID).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectCommit()
	mock.ExpectRollback()
}

// assertExpectations verifies every expected transaction and SQLC call occurred.
func assertExpectations(t *testing.T, mock pgxmock.PgxPoolIface) {
	t.Helper()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet pgx expectations: %v", err)
	}
}

// verifies enrollment coordinates the transaction-bound SQLC queries and commits.
func TestService_AddClasses(t *testing.T) {
	mock, service := newMockService(t)
	enrolledAt := time.Date(2026, time.August, 22, 12, 0, 0, 0, time.UTC)
	expectSuccessfulEnrollment(mock, 7, 11, enrolledAt)

	got, err := service.AddClasses(context.Background(), AddClassesInput{StudentID: 7, ClassIDs: []int32{11}})
	if err != nil {
		t.Fatalf("AddClasses returned an unexpected error: %v", err)
	}
	if len(got) != 1 || !got[0].Succeeded || got[0].Enrollment == nil {
		t.Fatalf("expected one successful enrollment; got %+v", got)
	}
	wantEnrollment := repo.Enrollment{StudentID: 7, ClassID: 11}
	if got[0].Enrollment.StudentID != wantEnrollment.StudentID || got[0].Enrollment.ClassID != wantEnrollment.ClassID {
		t.Errorf("expected enrollment %+v; got %+v", wantEnrollment, *got[0].Enrollment)
	}
	if !got[0].Enrollment.EnrolledAt.Time.Equal(enrolledAt) {
		t.Errorf("expected enrollment time %v; got %v", enrolledAt, got[0].Enrollment.EnrolledAt.Time)
	}
	assertExpectations(t, mock)
}

// verifies duplicate class IDs are rejected before any transaction begins.
func TestService_AddClasses_DuplicateClassIDs(t *testing.T) {
	mock, service := newMockService(t)
	got, err := service.AddClasses(context.Background(), AddClassesInput{StudentID: 7, ClassIDs: []int32{11, 12, 11}})
	if !errors.Is(err, ErrDuplicateClassIDs) {
		t.Fatalf("expected ErrDuplicateClassIDs; got %v", err)
	}
	if got != nil {
		t.Errorf("expected no results; got %+v", got)
	}
	assertExpectations(t, mock)
}

// verifies a missing student rolls back, stops the batch, and returns a top-level error.
func TestService_AddClasses_StudentNotFound(t *testing.T) {
	mock, service := newMockService(t)
	mock.ExpectBegin()
	mock.ExpectQuery(getStudentSQL).WithArgs(int32(7)).WillReturnError(pgx.ErrNoRows)
	mock.ExpectRollback()

	got, err := service.AddClasses(context.Background(), AddClassesInput{StudentID: 7, ClassIDs: []int32{11, 12}})
	if !errors.Is(err, ErrStudentNotFound) {
		t.Fatalf("expected ErrStudentNotFound; got %v", err)
	}
	if got != nil {
		t.Errorf("expected no results; got %+v", got)
	}
	assertExpectations(t, mock)
}

// verifies transaction failures become per-class results and later classes continue.
func TestService_AddClasses_MixedResults(t *testing.T) {
	mock, service := newMockService(t)
	wantErr := errors.New("database unavailable")
	mock.ExpectBegin().WillReturnError(wantErr)
	enrolledAt := time.Date(2026, time.August, 22, 12, 0, 0, 0, time.UTC)
	expectSuccessfulEnrollment(mock, 7, 12, enrolledAt)

	got, err := service.AddClasses(context.Background(), AddClassesInput{StudentID: 7, ClassIDs: []int32{11, 12}})
	if err != nil {
		t.Fatalf("AddClasses returned an unexpected top-level error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected two results; got %+v", got)
	}
	want := []EnrollmentLogItem{
		{ClassID: 11, Succeeded: false, Error: wantErr.Error()},
		{ClassID: 12, Succeeded: true, Enrollment: got[1].Enrollment},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("expected results %+v; got %+v", want, got)
	}
	assertExpectations(t, mock)
}

// verifies failures after beginning a transaction roll back and return failed results.
func TestService_AddClasses_TransactionalFailures(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(pgxmock.PgxPoolIface)
		wantErr error
	}{
		{
			name:    "student lookup error",
			wantErr: errors.New("student lookup failed"),
			setup: func(mock pgxmock.PgxPoolIface) {
				mock.ExpectBegin()
				mock.ExpectQuery(getStudentSQL).WithArgs(int32(7)).WillReturnError(errors.New("student lookup failed"))
				mock.ExpectRollback()
			},
		},
		{
			name:    "enrollment query error",
			wantErr: errors.New("enrollment failed"),
			setup: func(mock pgxmock.PgxPoolIface) {
				mock.ExpectBegin()
				expectStudentLookup(mock, 7)
				mock.ExpectQuery(enrollInClassSQL).WithArgs(int32(7), int32(11)).WillReturnError(errors.New("enrollment failed"))
				mock.ExpectRollback()
			},
		},
		{
			name:    "seat reservation error",
			wantErr: errors.New("seat update failed"),
			setup: func(mock pgxmock.PgxPoolIface) {
				mock.ExpectBegin()
				expectStudentLookup(mock, 7)
				mock.ExpectQuery(enrollInClassSQL).WithArgs(int32(7), int32(11)).WillReturnRows(
					pgxmock.NewRows([]string{"student_id", "class_id", "enrolled_at"}).AddRow(7, 11, time.Now()),
				)
				mock.ExpectExec(reserveClassSeatSQL).WithArgs(int32(11)).WillReturnError(errors.New("seat update failed"))
				mock.ExpectRollback()
			},
		},
		{
			name:    "class unavailable",
			wantErr: ErrClassUnavailable,
			setup: func(mock pgxmock.PgxPoolIface) {
				mock.ExpectBegin()
				expectStudentLookup(mock, 7)
				mock.ExpectQuery(enrollInClassSQL).WithArgs(int32(7), int32(11)).WillReturnRows(
					pgxmock.NewRows([]string{"student_id", "class_id", "enrolled_at"}).AddRow(7, 11, time.Now()),
				)
				mock.ExpectExec(reserveClassSeatSQL).WithArgs(int32(11)).WillReturnResult(pgxmock.NewResult("UPDATE", 0))
				mock.ExpectRollback()
			},
		},
		{
			name:    "commit error",
			wantErr: errors.New("commit failed"),
			setup: func(mock pgxmock.PgxPoolIface) {
				mock.ExpectBegin()
				expectStudentLookup(mock, 7)
				mock.ExpectQuery(enrollInClassSQL).WithArgs(int32(7), int32(11)).WillReturnRows(
					pgxmock.NewRows([]string{"student_id", "class_id", "enrolled_at"}).AddRow(7, 11, time.Now()),
				)
				mock.ExpectExec(reserveClassSeatSQL).WithArgs(int32(11)).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
				mock.ExpectCommit().WillReturnError(errors.New("commit failed"))
				mock.ExpectRollback()
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mock, service := newMockService(t)
			test.setup(mock)
			got, err := service.AddClasses(context.Background(), AddClassesInput{StudentID: 7, ClassIDs: []int32{11}})
			if err != nil {
				t.Fatalf("expected per-class error result; got top-level error %v", err)
			}
			if len(got) != 1 || got[0].Succeeded || got[0].Error != test.wantErr.Error() {
				t.Errorf("expected failed result containing %q; got %+v", test.wantErr.Error(), got)
			}
			assertExpectations(t, mock)
		})
	}
}
