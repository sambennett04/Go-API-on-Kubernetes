package students

import (
	"context"

	repo "github.com/sambennett04/students/internal/adapters/postgresql/sqlc"
)

type Service interface {
	ListStudents(ctx context.Context) ([]repo.Student, error)
}

type svc struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{repo: repo}
}

func (s *svc) ListStudents(ctx context.Context) ([]repo.Student, error) {
	return s.repo.ListStudents(ctx)

}
