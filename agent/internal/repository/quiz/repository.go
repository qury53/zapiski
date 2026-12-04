package quiz_repository

import (
	pgx_pool "github.com/qury53/GC_learn/platform/postgres"
)

type QuizRepository struct {
	pool *pgx_pool.Pool
}

func NewQuizRepository(pool *pgx_pool.Pool) *QuizRepository {
	return &QuizRepository{
		pool: pool,
	}
}
