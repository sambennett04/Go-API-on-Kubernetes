-- +goose Up
ALTER TABLE classes
ADD COLUMN total_seats INTEGER,
ADD COLUMN seats_taken INTEGER NOT NULL DEFAULT 0;

UPDATE classes
SET total_seats = 20;

ALTER TABLE classes
ALTER COLUMN total_seats SET NOT NULL,
ADD CONSTRAINT classes_total_seats_positive CHECK (total_seats > 0),
ADD CONSTRAINT classes_seats_taken_nonnegative CHECK (seats_taken >= 0),
ADD CONSTRAINT classes_seats_taken_within_total CHECK (seats_taken <= total_seats);

CREATE TABLE enrollments (
    student_id INTEGER NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    class_id   INTEGER NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    enrolled_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (student_id, class_id)
);

CREATE INDEX enrollments_class_id_idx ON enrollments (class_id);

-- +goose Down
DROP TABLE enrollments;

ALTER TABLE classes
DROP CONSTRAINT classes_seats_taken_within_total,
DROP CONSTRAINT classes_seats_taken_nonnegative,
DROP CONSTRAINT classes_total_seats_positive,
DROP COLUMN seats_taken,
DROP COLUMN total_seats;
