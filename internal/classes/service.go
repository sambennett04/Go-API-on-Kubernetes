package classes

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

var (
	// ErrClassNotFound indicates that a requested class does not exist.
	ErrClassNotFound = errors.New("class not found")
	// ErrInvalidClassInput indicates invalid class creation data.
	ErrInvalidClassInput = errors.New("name, description, and a positive total_seats are required")
	// ErrInvalidPagination indicates invalid list pagination values.
	ErrInvalidPagination = errors.New("invalid pagination")
)

// ListClassesInput contains filters and pagination for listing classes.
type ListClassesInput struct {
	Name   string
	Limit  int32
	Offset int32
}

// CreateClassInput contains the data required to create a class.
type CreateClassInput struct {
	Name        string
	Description string
	TotalSeats  int32
}

// Service defines class-related business operations for handlers.
type Service interface {
	ListClasses(ctx context.Context, input ListClassesInput) ([]repo.Class, error)
	GetClass(ctx context.Context, classID int32) (repo.Class, error)
	CreateClass(ctx context.Context, input CreateClassInput) (repo.Class, error)
	DeleteClass(ctx context.Context, classID int32) error
}

type Repository interface {
	ListClasses(ctx context.Context, arg repo.ListClassesParams) ([]repo.Class, error)
	GetClass(ctx context.Context, classID int32) (repo.Class, error)
	CreateClass(ctx context.Context, arg repo.CreateClassParams) (repo.Class, error)
	DeleteClass(ctx context.Context, classID int32) (int64, error)
}

type svc struct {
	repo Repository
}

// NewService creates a class service with its repository dependency.
func NewService(repo Repository) Service {
	return &svc{repo: repo}
}

// ListClasses validates list options and retrieves matching classes.
func (s *svc) ListClasses(ctx context.Context, input ListClassesInput) ([]repo.Class, error) {
	if input.Limit <= 0 || input.Offset < 0 {
		return nil, ErrInvalidPagination
	}

	return s.repo.ListClasses(ctx, repo.ListClassesParams{
		Name:         strings.TrimSpace(input.Name),
		ResultLimit:  input.Limit,
		ResultOffset: input.Offset,
	})
}

// GetClass retrieves one class by ID.
func (s *svc) GetClass(ctx context.Context, classID int32) (repo.Class, error) {
	class, err := s.repo.GetClass(ctx, classID)
	if errors.Is(err, pgx.ErrNoRows) {
		return repo.Class{}, ErrClassNotFound
	}

	return class, err
}

// CreateClass validates and creates a class.
func (s *svc) CreateClass(ctx context.Context, input CreateClassInput) (repo.Class, error) {
	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)
	if name == "" || description == "" || input.TotalSeats <= 0 {
		return repo.Class{}, ErrInvalidClassInput
	}

	return s.repo.CreateClass(ctx, repo.CreateClassParams{
		Name:        name,
		Description: description,
		TotalSeats:  input.TotalSeats,
	})
}

// DeleteClass removes one class by ID.
func (s *svc) DeleteClass(ctx context.Context, classID int32) error {
	rowsAffected, err := s.repo.DeleteClass(ctx, classID)
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrClassNotFound
	}

	return nil
}
