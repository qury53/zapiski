package user_service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/qury53/GC_learn/platform/logger"
	"github.com/qury53/GC_learn/user/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/user/internal/core/errors"
	user_service "github.com/qury53/GC_learn/user/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetUserByID(t *testing.T) {
	t1 := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	user := domain.UserProfile{
		ID:        1,
		Username:  "qurytest",
		Email:     "qury@yandex.ru",
		State:     domain.StatusActive,
		CreatedAt: t1,
	}

	errDB := errors.New("some internal db error")

	tests := []struct {
		name     string
		userID   int64
		setup    func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient)
		wantUser domain.UserProfile
		wantErr  error
	}{
		{
			name:   "cache hit — репозиторий не вызывается",
			userID: 1,
			setup: func(_ *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile:1").Once()
				cache.EXPECT().
					Get(mock.Anything, "profile:1", mock.Anything).
					RunAndReturn(func(_ context.Context, _ string, dst any) (bool, error) {
						*dst.(*domain.UserProfile) = user

						return true, nil
					}).
					Once()
			},
			wantUser: user,
		},
		{
			name:   "cache miss — идём в репозиторий и пишем в кэш",
			userID: 1,
			setup: func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile:1").Once()
				cache.EXPECT().Get(mock.Anything, "profile:1", mock.Anything).Return(false, nil).Once()
				repo.EXPECT().GetUserByID(mock.Anything, int64(1)).Return(user, nil).Once()
				cache.EXPECT().Set(mock.Anything, "profile:1", user).Return(nil).Once()
			},
			wantUser: user,
		},
		{
			name:   "ошибка чтения кэша не фатальна — идём в репозиторий",
			userID: 1,
			setup: func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile:1").Once()
				cache.EXPECT().
					Get(mock.Anything, "profile:1", mock.Anything).
					Return(false, errors.New("redis down")).
					Once()
				repo.EXPECT().GetUserByID(mock.Anything, int64(1)).Return(user, nil).Once()
				cache.EXPECT().Set(mock.Anything, "profile:1", user).Return(nil).Once()
			},
			wantUser: user,
		},
		{
			name:   "ошибка записи в кэш не фатальна — результат возвращается",
			userID: 1,
			setup: func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile:1").Once()
				cache.EXPECT().Get(mock.Anything, "profile:1", mock.Anything).Return(false, nil).Once()
				repo.EXPECT().GetUserByID(mock.Anything, int64(1)).Return(user, nil).Once()
				cache.EXPECT().
					Set(mock.Anything, "profile:1", user).
					Return(errors.New("redis down")).
					Once()
			},
			wantUser: user,
		},
		{
			name:   "пользователь не найден",
			userID: 1,
			setup: func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile:1").Once()
				cache.EXPECT().Get(mock.Anything, "profile:1", mock.Anything).Return(false, nil).Once()
				repo.EXPECT().
					GetUserByID(mock.Anything, int64(1)).
					Return(domain.UserProfile{}, core_errors.ErrNotFound).
					Once()
			},
			wantErr: core_errors.ErrNotFound,
		},
		{
			name:   "внутренняя ошибка репозитория",
			userID: 1,
			setup: func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile:1").Once()
				cache.EXPECT().Get(mock.Anything, "profile:1", mock.Anything).Return(false, nil).Once()
				repo.EXPECT().
					GetUserByID(mock.Anything, int64(1)).
					Return(domain.UserProfile{}, errDB).
					Once()
			},
			wantErr: errDB,
		},
		{
			name:     "некорректный userID — кэш и репозиторий не вызываются",
			userID:   0,
			setup:    func(_ *user_service.MockUserRepository, _ *user_service.MockCacheClient) {},
			wantUser: domain.UserProfile{},
			wantErr:  core_errors.ErrInvalidArgument,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := user_service.NewMockUserRepository(t)
			cache := user_service.NewMockCacheClient(t)
			test.setup(repo, cache)

			svc := user_service.NewUserService(logger.NewNop(), repo, cache)

			got, err := svc.GetUserByID(context.Background(), test.userID)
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
