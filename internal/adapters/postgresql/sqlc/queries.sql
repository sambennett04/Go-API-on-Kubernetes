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
    description
) VALUES (
    sqlc.arg(name),
    sqlc.arg(description)
)
RETURNING *;

-- name: DeleteClass :execrows
DELETE FROM classes
WHERE id = sqlc.arg(class_id);
