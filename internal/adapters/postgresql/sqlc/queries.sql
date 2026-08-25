-- name: ListStudents :many
SELECT *
FROM students
WHERE (
    sqlc.arg(name)::text = ''
    OR first_name ILIKE '%' || sqlc.arg(name)::text || '%'
    OR last_name ILIKE '%' || sqlc.arg(name)::text || '%'
)
ORDER BY id
LIMIT sqlc.arg(result_limit)
OFFSET sqlc.arg(result_offset);

-- name: GetStudent :one
SELECT *
FROM students
WHERE id = sqlc.arg(student_id);

-- name: DeleteStudent :execrows
DELETE FROM students
WHERE id = sqlc.arg(student_id);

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

-- name: ListStudentClasses :many
SELECT classes.*
FROM classes
JOIN enrollments ON enrollments.class_id = classes.id
WHERE enrollments.student_id = sqlc.arg(student_id)
ORDER BY classes.id;

-- name: ListClasses :many
SELECT *
FROM classes
WHERE (
    sqlc.arg(name)::text = ''
    OR name ILIKE '%' || sqlc.arg(name)::text || '%'
)
ORDER BY id
LIMIT sqlc.arg(result_limit)
OFFSET sqlc.arg(result_offset);

-- name: GetClass :one
SELECT *
FROM classes
WHERE id = sqlc.arg(class_id);

-- name: CreateClass :one
INSERT INTO classes (
    name,
    description,
    total_seats,
    seats_taken
) VALUES (
    sqlc.arg(name),
    sqlc.arg(description),
    sqlc.arg(total_seats),
    0
)
RETURNING *;

-- name: DeleteClass :execrows
DELETE FROM classes
WHERE id = sqlc.arg(class_id);

-- name: ReserveClassSeat :execrows
UPDATE classes
SET seats_taken = seats_taken + 1
WHERE id = sqlc.arg(class_id)
  AND seats_taken < total_seats;

-- name: EnrollInClass :one
INSERT INTO enrollments (
    student_id,
    class_id
) VALUES (
    sqlc.arg(student_id),
    sqlc.arg(class_id)
)
RETURNING *;

-- name: DropClassEnrollment :execrows
DELETE FROM enrollments
WHERE student_id = sqlc.arg(student_id)
  AND class_id = sqlc.arg(class_id);

-- name: ReleaseClassSeat :execrows
UPDATE classes
SET seats_taken = seats_taken - 1
WHERE id = sqlc.arg(class_id)
  AND seats_taken > 0;
