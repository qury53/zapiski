package user_service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/qury53/GC_learn/platform/logger"
	"github.com/qury53/GC_learn/platform/types"
	"github.com/qury53/GC_learn/user/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/user/internal/core/errors"
	user_service "github.com/qury53/GC_learn/user/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUpdateProfile(t *testing.T) {
	t1 := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	existingUser := domain.UserProfile{
		ID:        1,
		Version:   3,
		Username:  "qurytest",
		Email:     "qury@yandex.ru",
		State:     domain.StatusActive,
		CreatedAt: t1,
	}

	patchedUser := existingUser
	patchedUser.Username = "new_qury"
	patchedUser.Email = "new_qury@yandex.ru"

	updatedUser := patchedUser
	updatedUser.Version = 4

	errDB := errors.New("some internal db error")

	tests := []struct {
		name     string
		userID   int64
		patch    domain.UserPatch
		setup    func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient)
		wantUser domain.UserProfile
		wantErr  error
	}{
		{
			name:   "успешное обновление username и email",
			userID: 1,
			patch: domain.UserPatch{
				Username: types.ToNullable("new_qury"),
				Email:    types.ToNullable("new_qury@yandex.ru"),
			},
			setup: func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				repo.EXPECT().
					GetUserByID(mock.Anything, int64(1)).
					Return(existingUser, nil).
					Once()
				repo.EXPECT().
					UpdateProfile(mock.Anything, int64(1), patchedUser).
					Return(updatedUser, nil).
					Once()
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile:1").Once()
				cache.EXPECT().
					Set(mock.Anything, "profile:1", updatedUser).
					Return(nil).
					Once()
			},
			wantUser: updatedUser,
		},
		{
			name:   "обновление только username сохраняет email",
			userID: 1,
			patch: domain.UserPatch{
				Username: types.ToNullable("new_qury"),
			},
			setup: func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				expected := existingUser
				expected.Username = "new_qury"

				repo.EXPECT().
					GetUserByID(mock.Anything, int64(1)).
					Return(existingUser, nil).
					Once()
				repo.EXPECT().
					UpdateProfile(mock.Anything, int64(1), expected).
					Return(expected, nil).
					Once()
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile:1").Once()
				cache.EXPECT().
					Set(mock.Anything, "profile:1", expected).
					Return(nil).
					Once()
			},
			wantUser: func() domain.UserProfile {
				u := existingUser
				u.Username = "new_qury"
				return u
			}(),
		},
		{
			name:   "пустой патч сохраняет поля пользователя",
			userID: 1,
			patch:  domain.UserPatch{},
			setup: func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				repo.EXPECT().
					GetUserByID(mock.Anything, int64(1)).
					Return(existingUser, nil).
					Once()
				repo.EXPECT().
					UpdateProfile(mock.Anything, int64(1), existingUser).
					Return(existingUser, nil).
					Once()
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile:1").Once()
				cache.EXPECT().
					Set(mock.Anything, "profile:1", existingUser).
					Return(nil).
					Once()
			},
			wantUser: existingUser,
		},
		{
			name:   "ошибка записи в кэш не фатальна",
			userID: 1,
			patch: domain.UserPatch{
				Username: types.ToNullable("new_qury"),
				Email:    types.ToNullable("new_qury@yandex.ru"),
			},
			setup: func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				repo.EXPECT().
					GetUserByID(mock.Anything, int64(1)).
					Return(existingUser, nil).
					Once()
				repo.EXPECT().
					UpdateProfile(mock.Anything, int64(1), patchedUser).
					Return(updatedUser, nil).
					Once()
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile:1").Once()
				cache.EXPECT().
					Set(mock.Anything, "profile:1", updatedUser).
					Return(errors.New("redis down")).
					Once()
			},
			wantUser: updatedUser,
		},
		{
			name:    "некорректный userID — репозиторий и кэш не вызываются",
			userID:  0,
			patch:   domain.UserPatch{},
			setup:   func(_ *user_service.MockUserRepository, _ *user_service.MockCacheClient) {},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name:    "отрицательный userID — репозиторий и кэш не вызываются",
			userID:  -5,
			patch:   domain.UserPatch{},
			setup:   func(_ *user_service.MockUserRepository, _ *user_service.MockCacheClient) {},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name:   "пользователь не найден",
			userID: 1,
			patch:  domain.UserPatch{},
			setup: func(repo *user_service.MockUserRepository, _ *user_service.MockCacheClient) {
				repo.EXPECT().
					GetUserByID(mock.Anything, int64(1)).
					Return(domain.UserProfile{}, core_errors.ErrNotFound).
					Once()
			},
			wantErr: core_errors.ErrNotFound,
		},
		{
			name:   "внутренняя ошибка получения пользователя",
			userID: 1,
			patch:  domain.UserPatch{},
			setup: func(repo *user_service.MockUserRepository, _ *user_service.MockCacheClient) {
				repo.EXPECT().
					GetUserByID(mock.Anything, int64(1)).
					Return(domain.UserProfile{}, errDB).
					Once()
			},
			wantErr: errDB,
		},
		{
			name:   "невалидный username после патча — обновление и кэш не вызываются",
			userID: 1,
			patch: domain.UserPatch{
				Username: types.ToNullable("ab"),
			},
			setup: func(repo *user_service.MockUserRepository, _ *user_service.MockCacheClient) {
				repo.EXPECT().
					GetUserByID(mock.Anything, int64(1)).
					Return(existingUser, nil).
					Once()
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name:   "слишком длинный username после патча",
			userID: 1,
			patch: domain.UserPatch{
				Username: types.ToNullable("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"),
			},
			setup: func(repo *user_service.MockUserRepository, _ *user_service.MockCacheClient) {
				repo.EXPECT().
					GetUserByID(mock.Anything, int64(1)).
					Return(existingUser, nil).
					Once()
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name:   "невалидный email после патча — обновление и кэш не вызываются",
			userID: 1,
			patch: domain.UserPatch{
				Email: types.ToNullable("not-an-email"),
			},
			setup: func(repo *user_service.MockUserRepository, _ *user_service.MockCacheClient) {
				repo.EXPECT().
					GetUserByID(mock.Anything, int64(1)).
					Return(existingUser, nil).
					Once()
			},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name:   "ошибка обновления в репозитории — кэш не обновляется",
			userID: 1,
			patch: domain.UserPatch{
				Username: types.ToNullable("new_qury"),
				Email:    types.ToNullable("new_qury@yandex.ru"),
			},
			setup: func(repo *user_service.MockUserRepository, _ *user_service.MockCacheClient) {
				repo.EXPECT().
					GetUserByID(mock.Anything, int64(1)).
					Return(existingUser, nil).
					Once()
				repo.EXPECT().
					UpdateProfile(mock.Anything, int64(1), patchedUser).
					Return(domain.UserProfile{}, errDB).
					Once()
			},
			wantErr: errDB,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := user_service.NewMockUserRepository(t)
			cache := user_service.NewMockCacheClient(t)
			test.setup(repo, cache)

			svc := user_service.NewUserService(logger.NewNop(), repo, cache)

			got, err := svc.UpdateProfile(context.Background(), test.userID, test.patch)
			if test.wantErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, test.wantUser, got)
		})
	}
}
