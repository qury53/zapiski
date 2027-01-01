package users_postgres_repository

import (
	"context"
	"time"
)

//CleanUpPending чистит всех пользователей, которые были созданы
//минимум 5 минут назад и не подтвердили свой email

func (r *UserRepository) CleanUpPending(
	ctx context.Context,
	batchSize int,
) (int64, error) {
	const query = `
		DELETE FROM zapiski.users
		WHERE ctid IN (
			SELECT ctid
			FROM zapiski.users
			WHERE created_at < $1 AND state = 'pending_verification'
			LIMIT $2
		);
	`
	t := time.Now().Add(time.Minute * -5)
	cmdTag, err := r.pool.Exec(ctx, query, t, batchSize)
	if err != nil {
		return 0, err
	}

	return cmdTag.RowsAffected(), nil
}
