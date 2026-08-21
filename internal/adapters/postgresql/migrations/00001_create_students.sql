-- +goose Up
CREATE TYPE student_classification AS ENUM (
    'freshman',
    'sophomore',
    'junior',
    'senior'
);

CREATE TABLE students (
    id              INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    first_name      TEXT NOT NULL,
    last_name       TEXT NOT NULL,
    classification  student_classification NOT NULL,
    date_of_birth   DATE NOT NULL
);

-- +goose Down
DROP TABLE students;
DROP TYPE student_classification;
