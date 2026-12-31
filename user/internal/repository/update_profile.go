package user_repository

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/user/internal/core/domain"
)

func (r *UserRepository) UpdateProfile(
	ctx context.Context,
	userID int64,
	user domain.UserProfile,
) (domain.UserProfile, error) {

	const query = `
	UPDATE zapiski.users
	SET
		username=$1,
		email=$2,
		version=version+1,
		updated_at=now()
	WHERE id=$3 AND version=$4
	RETURNING ` + userColumns

	row := r.pool.QueryRow(
		ctx,
		query,
		user.Username,
		user.Email,
		userID,
		user.Version,
	)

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
		return domain.UserProfile{}, fmt.Errorf("update failed: %w", err)
	}

	return modelToDomain(model), nil
}
