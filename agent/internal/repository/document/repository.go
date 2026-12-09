package document_repository

import pgx_pool "github.com/qury53/GC_learn/platform/postgres"

type DocumentRepository struct {
	pool *pgx_pool.Pool
}

func NewDocumentRepository(pool *pgx_pool.Pool) *DocumentRepository {
	return &DocumentRepository{
		pool: pool,
	}
}
