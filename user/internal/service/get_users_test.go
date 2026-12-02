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

func TestGetUsers(t *testing.T) {
	t1 := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

	users := []domain.UserProfile{
		{
			ID:        1,
			Username:  "qury1",
			Email:     "qury1@yandex.ru",
			State:     domain.StatusActive,
			CreatedAt: t1,
		},
		{
			ID:        2,
			Username:  "qury2",
			Email:     "qury2@yandex.ru",
			State:     domain.StatusPendingVerification,
			CreatedAt: t1,
		},
	}

	errDB := errors.New("some internal db error")

	limit := int64(10)
	offset := int64(20)

	tests := []struct {
		name      string
		limit     *int64
		offset    *int64
		setup     func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient)
		wantUsers []domain.UserProfile
		wantErr   error
	}{
		{
			name: "cache hit без фильтров — репозиторий не вызывается",
			setup: func(_ *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile").Once()
				cache.EXPECT().
					Get(mock.Anything, "profile", mock.Anything).
					RunAndReturn(func(_ context.Context, _ string, dst any) (bool, error) {
						*dst.(*[]domain.UserProfile) = users

						return true, nil
					}).
					Once()
			},
			wantUsers: users,
		},
		{
			name: "cache miss без фильтров",
			setup: func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile").Once()
				cache.EXPECT().Get(mock.Anything, "profile", mock.Anything).Return(false, nil).Once()
				repo.EXPECT().
					GetUsers(mock.Anything, (*int64)(nil), (*int64)(nil)).
					Return(users, nil).
					Once()
				cache.EXPECT().Set(mock.Anything, "profile", users).Return(nil).Once()
			},
			wantUsers: users,
		},
		{
			name:   "cache miss с limit и offset",
			limit:  &limit,
			offset: &offset,
			setup: func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile").Times(3)
				cache.EXPECT().Get(mock.Anything, "profile", mock.Anything).Return(false, nil).Once()
				repo.EXPECT().
					GetUsers(mock.Anything, &limit, &offset).
					Return(users, nil).
					Once()
				cache.EXPECT().Set(mock.Anything, "profile", users).Return(nil).Once()
			},
			wantUsers: users,
		},
		{
			name: "ошибка чтения кэша не фатальна — идём в репозиторий",
			setup: func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile").Once()
				cache.EXPECT().
					Get(mock.Anything, "profile", mock.Anything).
					Return(false, errors.New("redis down")).
					Once()
				repo.EXPECT().
					GetUsers(mock.Anything, (*int64)(nil), (*int64)(nil)).
					Return(users, nil).
					Once()
				cache.EXPECT().Set(mock.Anything, "profile", users).Return(nil).Once()
			},
			wantUsers: users,
		},
		{
			name: "внутренняя ошибка репозитория",
			setup: func(repo *user_service.MockUserRepository, cache *user_service.MockCacheClient) {
				cache.EXPECT().GenerateCacheKey(mock.Anything).Return("profile").Once()
				cache.EXPECT().Get(mock.Anything, "profile", mock.Anything).Return(false, nil).Once()
				repo.EXPECT().
					GetUsers(mock.Anything, (*int64)(nil), (*int64)(nil)).
					Return(nil, errDB).
					Once()
			},
			wantErr: errDB,
		},
		{
			name:    "limit = 0 — невалиден",
			limit:   int64Ptr(0),
			setup:   func(_ *user_service.MockUserRepository, _ *user_service.MockCacheClient) {},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name:    "limit больше максимума — невалиден",
			limit:   int64Ptr(201),
			setup:   func(_ *user_service.MockUserRepository, _ *user_service.MockCacheClient) {},
			wantErr: core_errors.ErrInvalidArgument,
		},
		{
			name:    "отрицательный offset — невалиден",
			offset:  int64Ptr(-1),
			setup:   func(_ *user_service.MockUserRepository, _ *user_service.MockCacheClient) {},
			wantErr: core_errors.ErrInvalidArgument,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := user_service.NewMockUserRepository(t)
			cache := user_service.NewMockCacheClient(t)
			test.setup(repo, cache)

			svc := user_service.NewUserService(logger.NewNop(), repo, cache)

			got, err := svc.GetUsers(context.Background(), test.limit, test.offset)
			if test.wantErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, test.wantUsers, got)
		})
	}
}

func int64Ptr(v int64) *int64 {
	return &v
}
