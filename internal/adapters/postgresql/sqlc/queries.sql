-- name: ListStudents :many
SELECT * FROM students;

-- name: EnrollStudentInUniv :one
INSERT INTO students (
    first_name,
    last_name,
    date_of_birth,
    classification
) VALUES (
    sqlc.arg(first_name),
    sqlc.arg(last_name),
    sqlc.arg(date_of_birth),
    sqlc.arg(classification)
)
RETURNING *;