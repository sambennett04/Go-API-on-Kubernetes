package enrollments

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v5"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

const (
	getStudentSQL       = `SELECT id, first_name, last_name, classification, date_of_birth`
	enrollInClassSQL    = `INSERT INTO enrollments`
	reserveClassSeatSQL = `UPDATE classes`
	dropEnrollmentSQL   = `DELETE FROM enrollments`
	releaseClassSeatSQL = `SET seats_taken = seats_taken - 1`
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

// expectStudentLookup configures a successful student lookup.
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
	mock.ExpectExec(reserveClassSeatSQL).
		WithArgs(classID).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectQuery(enrollInClassSQL).
		WithArgs(studentID, classID).
		WillReturnRows(pgxmock.NewRows([]string{"student_id", "class_id", "enrolled_at"}).
			AddRow(studentID, classID, enrolledAt))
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
	expectStudentLookup(mock, 7)
	expectSuccessfulEnrollment(mock, 7, 11, enrolledAt)

	got, err := service.AddClasses(context.Background(), AddClassesInput{StudentID: 7, ClassIDs: []int32{11}})
	if err != nil {
		t.Fatalf("AddClasses returned an unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].Action != enrollmentActionAdd || !got[0].Succeeded || got[0].Enrollment == nil {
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

// verifies a missing student stops the batch before any transaction begins.
func TestService_AddClasses_StudentNotFound(t *testing.T) {
	mock, service := newMockService(t)
	mock.ExpectQuery(getStudentSQL).WithArgs(int32(7)).WillReturnError(pgx.ErrNoRows)

	got, err := service.AddClasses(context.Background(), AddClassesInput{StudentID: 7, ClassIDs: []int32{11, 12}})
	if !errors.Is(err, ErrStudentNotFound) {
		t.Fatalf("expected ErrStudentNotFound; got %v", err)
	}
	if got != nil {
		t.Errorf("expected no results; got %+v", got)
	}
	assertExpectations(t, mock)
}

// verifies unexpected student lookup failures abort before any transaction begins.
func TestService_AddClasses_StudentLookupError(t *testing.T) {
	mock, service := newMockService(t)
	wantErr := errors.New("student lookup failed")
	mock.ExpectQuery(getStudentSQL).WithArgs(int32(7)).WillReturnError(wantErr)

	got, err := service.AddClasses(context.Background(), AddClassesInput{StudentID: 7, ClassIDs: []int32{11}})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected wrapped student lookup error; got %v", err)
	}
	if got != nil {
		t.Errorf("expected no results; got %+v", got)
	}
	assertExpectations(t, mock)
}

// verifies expected class failures are sanitized and later classes continue.
func TestService_AddClasses_MixedResults(t *testing.T) {
	mock, service := newMockService(t)
	expectStudentLookup(mock, 7)

	mock.ExpectBegin()
	mock.ExpectExec(reserveClassSeatSQL).WithArgs(int32(11)).WillReturnResult(pgxmock.NewResult("UPDATE", 0))
	mock.ExpectRollback()

	mock.ExpectBegin()
	mock.ExpectExec(reserveClassSeatSQL).WithArgs(int32(12)).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectQuery(enrollInClassSQL).WithArgs(int32(7), int32(12)).WillReturnError(&pgconn.PgError{
		Code: "23505", ConstraintName: "enrollments_pkey", Message: "raw duplicate detail",
	})
	mock.ExpectRollback()

	mock.ExpectBegin()
	mock.ExpectExec(reserveClassSeatSQL).WithArgs(int32(13)).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectQuery(enrollInClassSQL).WithArgs(int32(7), int32(13)).WillReturnError(&pgconn.PgError{
		Code: "23503", ConstraintName: "enrollments_class_id_fkey", Message: "raw foreign key detail",
	})
	mock.ExpectRollback()

	enrolledAt := time.Date(2026, time.August, 22, 12, 0, 0, 0, time.UTC)
	expectSuccessfulEnrollment(mock, 7, 14, enrolledAt)

	got, err := service.AddClasses(context.Background(), AddClassesInput{StudentID: 7, ClassIDs: []int32{11, 12, 13, 14}})
	if err != nil {
		t.Fatalf("AddClasses returned an unexpected top-level error: %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("expected four results; got %+v", got)
	}
	if got[0].Succeeded || got[0].Error != ErrClassUnavailable.Error() {
		t.Errorf("expected safe unavailable result; got %+v", got[0])
	}
	if got[1].Succeeded || got[1].Error != ErrAlreadyEnrolled.Error() {
		t.Errorf("expected safe already-enrolled result; got %+v", got[1])
	}
	if got[2].Succeeded || got[2].Error != ErrClassUnavailable.Error() {
		t.Errorf("expected safe class foreign-key result; got %+v", got[2])
	}
	if !got[3].Succeeded || got[3].Enrollment == nil {
		t.Errorf("expected final enrollment to succeed; got %+v", got[3])
	}
	for _, result := range got {
		if result.Action != enrollmentActionAdd {
			t.Errorf("expected add action; got %+v", result)
		}
	}
	assertExpectations(t, mock)
}

// verifies a concurrent student deletion is translated into the top-level not-found error.
func TestService_AddClasses_StudentForeignKeyViolation(t *testing.T) {
	mock, service := newMockService(t)
	expectStudentLookup(mock, 7)
	mock.ExpectBegin()
	mock.ExpectExec(reserveClassSeatSQL).WithArgs(int32(11)).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectQuery(enrollInClassSQL).WithArgs(int32(7), int32(11)).WillReturnError(&pgconn.PgError{
		Code: "23503", ConstraintName: "enrollments_student_id_fkey", Message: "raw foreign key detail",
	})
	mock.ExpectRollback()

	got, err := service.AddClasses(context.Background(), AddClassesInput{StudentID: 7, ClassIDs: []int32{11}})
	if !errors.Is(err, ErrStudentNotFound) {
		t.Fatalf("expected ErrStudentNotFound; got %v", err)
	}
	if got != nil {
		t.Errorf("expected no results; got %+v", got)
	}
	assertExpectations(t, mock)
}

// verifies unexpected transaction failures abort the batch without entering the response log.
func TestService_AddClasses_UnexpectedTransactionalFailures(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(pgxmock.PgxPoolIface, error)
		wantErr error
	}{
		{
			name: "begin error",
			setup: func(mock pgxmock.PgxPoolIface, wantErr error) {
				mock.ExpectBegin().WillReturnError(wantErr)
			},
			wantErr: errors.New("database unavailable"),
		},
		{
			name: "seat reservation error",
			setup: func(mock pgxmock.PgxPoolIface, wantErr error) {
				mock.ExpectBegin()
				mock.ExpectExec(reserveClassSeatSQL).WithArgs(int32(11)).WillReturnError(wantErr)
				mock.ExpectRollback()
			},
			wantErr: errors.New("seat update failed"),
		},
		{
			name: "unrecognized enrollment error",
			setup: func(mock pgxmock.PgxPoolIface, wantErr error) {
				mock.ExpectBegin()
				mock.ExpectExec(reserveClassSeatSQL).WithArgs(int32(11)).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
				mock.ExpectQuery(enrollInClassSQL).WithArgs(int32(7), int32(11)).WillReturnError(wantErr)
				mock.ExpectRollback()
			},
			wantErr: &pgconn.PgError{Code: "23505", ConstraintName: "another_constraint", Message: "internal detail"},
		},
		{
			name: "commit error",
			setup: func(mock pgxmock.PgxPoolIface, wantErr error) {
				mock.ExpectBegin()
				mock.ExpectExec(reserveClassSeatSQL).WithArgs(int32(11)).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
				mock.ExpectQuery(enrollInClassSQL).WithArgs(int32(7), int32(11)).WillReturnRows(
					pgxmock.NewRows([]string{"student_id", "class_id", "enrolled_at"}).AddRow(7, 11, time.Now()),
				)
				mock.ExpectCommit().WillReturnError(wantErr)
				mock.ExpectRollback()
			},
			wantErr: errors.New("commit failed"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mock, service := newMockService(t)
			expectStudentLookup(mock, 7)
			test.setup(mock, test.wantErr)

			got, err := service.AddClasses(context.Background(), AddClassesInput{StudentID: 7, ClassIDs: []int32{11}})
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("expected wrapped error %v; got %v", test.wantErr, err)
			}
			if got != nil {
				t.Errorf("expected no response log for unexpected error; got %+v", got)
			}
			assertExpectations(t, mock)
		})
	}
}

// expectSuccessfulDrop configures all SQLC calls for one committed class drop.
func expectSuccessfulDrop(mock pgxmock.PgxPoolIface, studentID, classID int32) {
	mock.ExpectBegin()
	mock.ExpectExec(dropEnrollmentSQL).
		WithArgs(studentID, classID).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))
	mock.ExpectExec(releaseClassSeatSQL).
		WithArgs(classID).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	mock.ExpectCommit()
	mock.ExpectRollback()
}

// verifies dropping a class deletes the enrollment, releases the seat, and commits.
func TestService_DropClasses(t *testing.T) {
	mock, service := newMockService(t)
	expectStudentLookup(mock, 7)
	expectSuccessfulDrop(mock, 7, 11)

	got, err := service.DropClasses(context.Background(), DropClassesInput{StudentID: 7, ClassIDs: []int32{11}})
	if err != nil {
		t.Fatalf("DropClasses returned an unexpected error: %v", err)
	}
	want := EnrollmentLogItem{Action: enrollmentActionDrop, ClassID: 11, Succeeded: true}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("expected successful drop result %+v; got %+v", want, got)
	}
	assertExpectations(t, mock)
}

// verifies duplicate class IDs are rejected before repository coordination.
func TestService_DropClasses_DuplicateClassIDs(t *testing.T) {
	mock, service := newMockService(t)
	got, err := service.DropClasses(context.Background(), DropClassesInput{StudentID: 7, ClassIDs: []int32{11, 12, 11}})
	if !errors.Is(err, ErrDuplicateClassIDs) {
		t.Fatalf("expected ErrDuplicateClassIDs; got %v", err)
	}
	if got != nil {
		t.Errorf("expected no results; got %+v", got)
	}
	assertExpectations(t, mock)
}

// verifies a missing student stops the batch before any transaction begins.
func TestService_DropClasses_StudentNotFound(t *testing.T) {
	mock, service := newMockService(t)
	mock.ExpectQuery(getStudentSQL).WithArgs(int32(7)).WillReturnError(pgx.ErrNoRows)

	got, err := service.DropClasses(context.Background(), DropClassesInput{StudentID: 7, ClassIDs: []int32{11}})
	if !errors.Is(err, ErrStudentNotFound) {
		t.Fatalf("expected ErrStudentNotFound; got %v", err)
	}
	if got != nil {
		t.Errorf("expected no results; got %+v", got)
	}
	assertExpectations(t, mock)
}

// verifies unexpected student lookup failures abort before any transaction begins.
func TestService_DropClasses_StudentLookupError(t *testing.T) {
	mock, service := newMockService(t)
	wantErr := errors.New("student lookup failed")
	mock.ExpectQuery(getStudentSQL).WithArgs(int32(7)).WillReturnError(wantErr)

	got, err := service.DropClasses(context.Background(), DropClassesInput{StudentID: 7, ClassIDs: []int32{11}})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected wrapped student lookup error; got %v", err)
	}
	if got != nil {
		t.Errorf("expected no results; got %+v", got)
	}
	assertExpectations(t, mock)
}

// verifies a missing enrollment is reported per class and later drops continue.
func TestService_DropClasses_MissingEnrollment(t *testing.T) {
	mock, service := newMockService(t)
	expectStudentLookup(mock, 7)
	mock.ExpectBegin()
	mock.ExpectExec(dropEnrollmentSQL).
		WithArgs(int32(7), int32(11)).
		WillReturnResult(pgxmock.NewResult("DELETE", 0))
	mock.ExpectRollback()
	expectSuccessfulDrop(mock, 7, 12)

	got, err := service.DropClasses(context.Background(), DropClassesInput{StudentID: 7, ClassIDs: []int32{11, 12}})
	if err != nil {
		t.Fatalf("DropClasses returned an unexpected error: %v", err)
	}
	want := []EnrollmentLogItem{
		{Action: enrollmentActionDrop, ClassID: 11, Error: ErrNotEnrolled.Error()},
		{Action: enrollmentActionDrop, ClassID: 12, Succeeded: true},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("expected results %+v; got %+v", want, got)
	}
	assertExpectations(t, mock)
}

// verifies every unexpected transaction failure aborts the batch with a wrapped error.
func TestService_DropClasses_TransactionalFailures(t *testing.T) {
	tests := []struct {
		name            string
		setup           func(pgxmock.PgxPoolIface, error)
		wantErrorDetail string
	}{
		{
			name: "begin error",
			setup: func(mock pgxmock.PgxPoolIface, wantErr error) {
				mock.ExpectBegin().WillReturnError(wantErr)
			},
		},
		{
			name: "delete error",
			setup: func(mock pgxmock.PgxPoolIface, wantErr error) {
				mock.ExpectBegin()
				mock.ExpectExec(dropEnrollmentSQL).WithArgs(int32(7), int32(11)).WillReturnError(wantErr)
				mock.ExpectRollback()
			},
		},
		{
			name: "seat release error",
			setup: func(mock pgxmock.PgxPoolIface, wantErr error) {
				mock.ExpectBegin()
				mock.ExpectExec(dropEnrollmentSQL).WithArgs(int32(7), int32(11)).WillReturnResult(pgxmock.NewResult("DELETE", 1))
				mock.ExpectExec(releaseClassSeatSQL).WithArgs(int32(11)).WillReturnError(wantErr)
				mock.ExpectRollback()
			},
		},
		{
			name: "seat not released",
			setup: func(mock pgxmock.PgxPoolIface, _ error) {
				mock.ExpectBegin()
				mock.ExpectExec(dropEnrollmentSQL).WithArgs(int32(7), int32(11)).WillReturnResult(pgxmock.NewResult("DELETE", 1))
				mock.ExpectExec(releaseClassSeatSQL).WithArgs(int32(11)).WillReturnResult(pgxmock.NewResult("UPDATE", 0))
				mock.ExpectRollback()
			},
			wantErrorDetail: "class seat was not released",
		},
		{
			name: "commit error",
			setup: func(mock pgxmock.PgxPoolIface, wantErr error) {
				mock.ExpectBegin()
				mock.ExpectExec(dropEnrollmentSQL).WithArgs(int32(7), int32(11)).WillReturnResult(pgxmock.NewResult("DELETE", 1))
				mock.ExpectExec(releaseClassSeatSQL).WithArgs(int32(11)).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
				mock.ExpectCommit().WillReturnError(wantErr)
				mock.ExpectRollback()
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mock, service := newMockService(t)
			expectStudentLookup(mock, 7)
			wantErr := errors.New(test.name)
			test.setup(mock, wantErr)

			got, err := service.DropClasses(context.Background(), DropClassesInput{StudentID: 7, ClassIDs: []int32{11}})
			if err == nil {
				t.Fatal("expected a top-level transaction error")
			}
			if test.wantErrorDetail == "" && !errors.Is(err, wantErr) {
				t.Errorf("expected wrapped error %v; got %v", wantErr, err)
			}
			if test.wantErrorDetail != "" && !strings.Contains(err.Error(), test.wantErrorDetail) {
				t.Errorf("expected error containing %q; got %v", test.wantErrorDetail, err)
			}
			if got != nil {
				t.Errorf("expected no response log; got %+v", got)
			}
			assertExpectations(t, mock)
		})
	}
}

// verifies unexpected failures stop the batch before later class transactions.
func TestService_DropClasses_StopsAfterUnexpectedFailure(t *testing.T) {
	mock, service := newMockService(t)
	expectStudentLookup(mock, 7)
	wantErr := errors.New("database unavailable")
	mock.ExpectBegin().WillReturnError(wantErr)

	got, err := service.DropClasses(context.Background(), DropClassesInput{StudentID: 7, ClassIDs: []int32{11, 12}})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected wrapped database error; got %v", err)
	}
	if got != nil {
		t.Errorf("expected no response log; got %+v", got)
	}
	assertExpectations(t, mock)
}
