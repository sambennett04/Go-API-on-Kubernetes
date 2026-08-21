-- +goose Up
CREATE TABLE classes (
    id          INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL
);

-- +goose Down
DROP TABLE classes;
