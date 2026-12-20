package repository

import pgx_pool "github.com/qury53/GC_learn/platform/postgres"

type GoalRepository struct {
	pool *pgx_pool.Pool
}

func NewGoalRepository(pool *pgx_pool.Pool) *GoalRepository {
	return &GoalRepository{
		pool: pool,
	}
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanGoal(row rowScanner) (GoalModel, error) {
	var m GoalModel
	err := row.Scan(
		&m.ID, &m.Version, &m.ParentID, &m.UserID,
		&m.Title, &m.Description, &m.Completed,
		&m.CreatedAt, &m.UpdatedAt, &m.DeletedAt,
		&m.Reminder, &m.RemindAt,
	)
	return m, err
}
