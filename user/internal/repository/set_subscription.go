package user_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/qury53/GC_learn/user/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/user/internal/core/errors"
)

func (r *UserRepository) SetSubscription(
	ctx context.Context,
	userID int64,
	days int64,
) (domain.UserProfile, error) {
	const query = `
	UPDATE zapiski.users
	SET
		subscription = GREATEST(now(), COALESCE(subscription, now())) + make_interval(days => $1::int),
		version = version + 1,
		updated_at = now()
	WHERE id = $2
	RETURNING ` + userColumns

	row := r.pool.QueryRow(ctx, query, days, userID)

	var model UserProfileModel
	if err := row.Scan(
		&model.ID,
		&model.Version,
		&model.Username,
		&model.Email,
		&model.State,
		&model.CreatedAt,
		&model.Subscription,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.UserProfile{}, fmt.Errorf("SetSubscription repository: %w", core_errors.ErrNotFound)
		}

		return domain.UserProfile{}, fmt.Errorf("SetSubscription repository: scan error; %w", err)
	}

	return modelToDomain(model), nil
}
