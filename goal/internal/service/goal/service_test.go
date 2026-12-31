package service_test

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/qury53/GC_learn/goal/internal/domain"
	goal_service "github.com/qury53/GC_learn/goal/internal/service/goal"
	platform_errors "github.com/qury53/GC_learn/platform/errors"
	"github.com/qury53/GC_learn/platform/logger"
	"github.com/qury53/GC_learn/platform/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newTestService(
	t *testing.T,
) (*goal_service.GoalService, *goal_service.MockGoalRepository, *goal_service.MockCacheClient) {
	t.Helper()

	repo := goal_service.NewMockGoalRepository(t)
	cache := goal_service.NewMockCacheClient(t)

	return goal_service.NewGoalService(logger.NewNop(), repo, cache), repo, cache
}

func expectGoalsCacheKey(cache *goal_service.MockCacheClient, userID int64, key string) {
	cache.EXPECT().
		GenerateCacheKey(mock.MatchedBy(func(got []string) bool {
			return assert.ObjectsAreEqual(
				[]string{"goals", "user_id", strconv.FormatInt(userID, 10)},
				got,
			)
		})).
		Return(key).
		Once()
}

func expectGoalCacheKey(
	cache *goal_service.MockCacheClient,
	userID int64,
	goalID int64,
	key string,
) {
	cache.EXPECT().
		GenerateCacheKey(mock.MatchedBy(func(got []string) bool {
			return assert.ObjectsAreEqual(
				[]string{
					"goals",
					"user_id",
					strconv.FormatInt(userID, 10),
					"id",
					strconv.FormatInt(goalID, 10),
				},
				got,
			)
		})).
		Return(key).
		Once()
}

func TestCreateGoal(t *testing.T) {
	future := time.Now().Add(24 * time.Hour)
	past := time.Now().Add(-24 * time.Hour)
	desc := "description"
	longTitle := ""
	for range 101 {
		longTitle += "a"
	}
	longDesc := ""
	for range 2501 {
		longDesc += "a"
	}

	validGoal := domain.Goal{
		UserID:      1,
		Title:       "Goal title",
		Description: &desc,
		Reminder:    true,
		RemindAt:    &future,
	}
	createdGoal := validGoal
	createdGoal.ID = 10
	createdGoal.Version = 1

	errDB := errors.New("some internal db error")

	tests := []struct {
		name     string
		goal     domain.Goal
		setup    func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient)
		wantGoal domain.Goal
		wantErr  error
	}{
		{
			name:    "некорректный userID — репозиторий и кэш не вызываются",
			goal:    domain.Goal{UserID: 0, Title: "Goal title"},
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:    "пустой title не проходит валидацию",
			goal:    domain.Goal{UserID: 1, Title: ""},
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:    "слишком длинный title не проходит валидацию",
			goal:    domain.Goal{UserID: 1, Title: longTitle},
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name: "слишком длинное description не проходит валидацию",
			goal: domain.Goal{
				UserID:      1,
				Title:       "Goal title",
				Description: &longDesc,
			},
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name: "reminder включен без remindAt",
			goal: domain.Goal{
				UserID:   1,
				Title:    "Goal title",
				Reminder: true,
			},
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name: "reminder выключен, но remindAt задан",
			goal: domain.Goal{
				UserID:   1,
				Title:    "Goal title",
				Reminder: false,
				RemindAt: &future,
			},
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name: "remindAt в прошлом не проходит валидацию",
			goal: domain.Goal{
				UserID:   1,
				Title:    "Goal title",
				Reminder: true,
				RemindAt: &past,
			},
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name: "ошибка репозитория при создании",
			goal: validGoal,
			setup: func(repo *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {
				repo.EXPECT().
					CreateGoal(mock.Anything, validGoal).
					Return(domain.Goal{}, errDB).
					Once()
			},
			wantErr: errDB,
		},
		{
			name: "успешное создание — сбрасывается список и обновляется кэш цели",
			goal: validGoal,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				repo.EXPECT().
					CreateGoal(mock.Anything, validGoal).
					Return(createdGoal, nil).
					Once()

				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().Del(mock.Anything, "goals:1").Return(nil).Once()

				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Set(mock.Anything, "goals:1:10", createdGoal).
					Return(nil).
					Once()
			},
			wantGoal: createdGoal,
		},
		{
			name: "ошибки кэша при создании не фатальны",
			goal: validGoal,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				repo.EXPECT().
					CreateGoal(mock.Anything, validGoal).
					Return(createdGoal, nil).
					Once()

				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().
					Del(mock.Anything, "goals:1").
					Return(errors.New("redis down")).
					Once()

				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Set(mock.Anything, "goals:1:10", createdGoal).
					Return(errors.New("redis down")).
					Once()
			},
			wantGoal: createdGoal,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc, repo, cache := newTestService(t)
			test.setup(repo, cache)

			got, err := svc.CreateGoal(context.Background(), test.goal)
			if test.wantErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, test.wantGoal, got)
		})
	}
}

func TestGetGoal(t *testing.T) {
	t1 := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)

	goal := domain.Goal{
		ID:        10,
		Version:   1,
		UserID:    1,
		Title:     "Goal title",
		CreatedAt: t1,
		UpdatedAt: t1,
	}
	foreignGoal := goal
	foreignGoal.UserID = 2

	errDB := errors.New("some internal db error")

	tests := []struct {
		name     string
		id       int64
		userID   int64
		setup    func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient)
		wantGoal domain.Goal
		wantErr  error
	}{
		{
			name:    "некорректный id",
			id:      0,
			userID:  1,
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:    "некорректный userID",
			id:      10,
			userID:  0,
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:   "cache hit — репозиторий не вызывается",
			id:     10,
			userID: 1,
			setup: func(_ *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Get(mock.Anything, "goals:1:10", mock.Anything).
					RunAndReturn(func(_ context.Context, _ string, dst any) (bool, error) {
						*dst.(*domain.Goal) = goal

						return true, nil
					}).
					Once()
			},
			wantGoal: goal,
		},
		{
			name:   "cache miss — идём в репозиторий и пишем в кэш",
			id:     10,
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Get(mock.Anything, "goals:1:10", mock.Anything).
					Return(false, nil).
					Once()
				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(goal, nil).
					Once()
				cache.EXPECT().
					Set(mock.Anything, "goals:1:10", goal).
					Return(nil).
					Once()
			},
			wantGoal: goal,
		},
		{
			name:   "в кэше лежит цель другого пользователя — идём в репозиторий",
			id:     10,
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Get(mock.Anything, "goals:1:10", mock.Anything).
					RunAndReturn(func(_ context.Context, _ string, dst any) (bool, error) {
						*dst.(*domain.Goal) = foreignGoal

						return true, nil
					}).
					Once()
				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(goal, nil).
					Once()
				cache.EXPECT().
					Set(mock.Anything, "goals:1:10", goal).
					Return(nil).
					Once()
			},
			wantGoal: goal,
		},
		{
			name:   "ошибка чтения кэша не фатальна — идём в репозиторий",
			id:     10,
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Get(mock.Anything, "goals:1:10", mock.Anything).
					Return(false, errors.New("redis down")).
					Once()
				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(goal, nil).
					Once()
				cache.EXPECT().
					Set(mock.Anything, "goals:1:10", goal).
					Return(nil).
					Once()
			},
			wantGoal: goal,
		},
		{
			name:   "ошибка записи в кэш не фатальна",
			id:     10,
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Get(mock.Anything, "goals:1:10", mock.Anything).
					Return(false, nil).
					Once()
				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(goal, nil).
					Once()
				cache.EXPECT().
					Set(mock.Anything, "goals:1:10", goal).
					Return(errors.New("redis down")).
					Once()
			},
			wantGoal: goal,
		},
		{
			name:   "цель не найдена",
			id:     10,
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Get(mock.Anything, "goals:1:10", mock.Anything).
					Return(false, nil).
					Once()
				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(domain.Goal{}, platform_errors.ErrNotFound).
					Once()
			},
			wantErr: platform_errors.ErrNotFound,
		},
		{
			name:   "внутренняя ошибка репозитория",
			id:     10,
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Get(mock.Anything, "goals:1:10", mock.Anything).
					Return(false, nil).
					Once()
				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(domain.Goal{}, errDB).
					Once()
			},
			wantErr: errDB,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc, repo, cache := newTestService(t)
			test.setup(repo, cache)

			got, err := svc.GetGoal(context.Background(), test.id, test.userID)
			if test.wantErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, test.wantGoal, got)
		})
	}
}

func TestGetGoals(t *testing.T) {
	t1 := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)

	goals := []domain.Goal{
		{
			ID:        10,
			Version:   1,
			UserID:    1,
			Title:     "Goal 1",
			CreatedAt: t1,
			UpdatedAt: t1,
		},
		{
			ID:        11,
			Version:   1,
			UserID:    1,
			Title:     "Goal 2",
			CreatedAt: t1,
			UpdatedAt: t1,
		},
	}

	errDB := errors.New("some internal db error")

	tests := []struct {
		name      string
		userID    int64
		setup     func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient)
		wantGoals []domain.Goal
		wantErr   error
	}{
		{
			name:    "некорректный userID",
			userID:  0,
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:   "cache hit — репозиторий не вызывается",
			userID: 1,
			setup: func(_ *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().
					Get(mock.Anything, "goals:1", mock.Anything).
					RunAndReturn(func(_ context.Context, _ string, dst any) (bool, error) {
						*dst.(*[]domain.Goal) = goals

						return true, nil
					}).
					Once()
			},
			wantGoals: goals,
		},
		{
			name:   "cache miss — идём в репозиторий и пишем в кэш",
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().
					Get(mock.Anything, "goals:1", mock.Anything).
					Return(false, nil).
					Once()
				repo.EXPECT().
					GetGoals(mock.Anything, int64(1)).
					Return(goals, nil).
					Once()
				cache.EXPECT().
					Set(mock.Anything, "goals:1", goals).
					Return(nil).
					Once()
			},
			wantGoals: goals,
		},
		{
			name:   "ошибка чтения кэша не фатальна — идём в репозиторий",
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().
					Get(mock.Anything, "goals:1", mock.Anything).
					Return(false, errors.New("redis down")).
					Once()
				repo.EXPECT().
					GetGoals(mock.Anything, int64(1)).
					Return(goals, nil).
					Once()
				cache.EXPECT().
					Set(mock.Anything, "goals:1", goals).
					Return(nil).
					Once()
			},
			wantGoals: goals,
		},
		{
			name:   "ошибка записи в кэш не фатальна",
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().
					Get(mock.Anything, "goals:1", mock.Anything).
					Return(false, nil).
					Once()
				repo.EXPECT().
					GetGoals(mock.Anything, int64(1)).
					Return(goals, nil).
					Once()
				cache.EXPECT().
					Set(mock.Anything, "goals:1", goals).
					Return(errors.New("redis down")).
					Once()
			},
			wantGoals: goals,
		},
		{
			name:   "внутренняя ошибка репозитория",
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().
					Get(mock.Anything, "goals:1", mock.Anything).
					Return(false, nil).
					Once()
				repo.EXPECT().
					GetGoals(mock.Anything, int64(1)).
					Return(nil, errDB).
					Once()
			},
			wantErr: errDB,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc, repo, cache := newTestService(t)
			test.setup(repo, cache)

			got, err := svc.GetGoals(context.Background(), test.userID)
			if test.wantErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, test.wantGoals, got)
		})
	}
}

func TestPatchGoal(t *testing.T) {
	t1 := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	future := time.Now().Add(24 * time.Hour)
	past := time.Now().Add(-24 * time.Hour)
	desc := "description"

	baseGoal := domain.Goal{
		ID:          10,
		Version:     1,
		UserID:      1,
		Title:       "Goal title",
		Description: &desc,
		Completed:   false,
		CreatedAt:   t1,
		UpdatedAt:   t1,
	}
	goalWithPastReminder := baseGoal
	goalWithPastReminder.Reminder = true
	goalWithPastReminder.RemindAt = &past
	goalWithFutureReminder := baseGoal
	goalWithFutureReminder.Reminder = true
	goalWithFutureReminder.RemindAt = &future

	errDB := errors.New("some internal db error")

	tests := []struct {
		name     string
		id       int64
		userID   int64
		patch    domain.GoalPatch
		setup    func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient)
		wantGoal domain.Goal
		wantErr  error
	}{
		{
			name:    "некорректный id",
			id:      0,
			userID:  1,
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:    "некорректный userID",
			id:      10,
			userID:  0,
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:   "ошибка получения цели из репозитория",
			id:     10,
			userID: 1,
			patch:  domain.GoalPatch{Title: types.ToNullable("New title")},
			setup: func(repo *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {
				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(domain.Goal{}, platform_errors.ErrNotFound).
					Once()
			},
			wantErr: platform_errors.ErrNotFound,
		},
		{
			name:   "невалидный патч (пустой title)",
			id:     10,
			userID: 1,
			patch:  domain.GoalPatch{Title: types.ToNullable("")},
			setup: func(repo *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {
				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(baseGoal, nil).
					Once()
			},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:   "включение reminder без remindAt не проходит валидацию",
			id:     10,
			userID: 1,
			patch:  domain.GoalPatch{Reminder: types.ToNullable(true)},
			setup: func(repo *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {
				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(baseGoal, nil).
					Once()
			},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:   "remindAt в прошлом при включении reminder не проходит валидацию",
			id:     10,
			userID: 1,
			patch: domain.GoalPatch{
				Reminder: types.ToNullable(true),
				RemindAt: types.ToNullable(past),
			},
			setup: func(repo *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {
				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(baseGoal, nil).
					Once()
			},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:   "обновление title",
			id:     10,
			userID: 1,
			patch:  domain.GoalPatch{Title: types.ToNullable("New title")},
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expected := baseGoal
				expected.Title = "New title"

				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(baseGoal, nil).
					Once()
				repo.EXPECT().
					PatchGoal(mock.Anything, int64(10), int64(1), expected).
					Return(expected, nil).
					Once()

				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Set(mock.Anything, "goals:1:10", expected).
					Return(nil).
					Once()

				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().Del(mock.Anything, "goals:1").Return(nil).Once()
			},
			wantGoal: func() domain.Goal {
				g := baseGoal
				g.Title = "New title"
				return g
			}(),
		},
		{
			name:   "изменение completed у цели с прошедшим reminder не проверяет remindAt",
			id:     10,
			userID: 1,
			patch:  domain.GoalPatch{Completed: types.ToNullable(true)},
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expected := goalWithPastReminder
				expected.Completed = true

				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(goalWithPastReminder, nil).
					Once()
				repo.EXPECT().
					PatchGoal(mock.Anything, int64(10), int64(1), expected).
					Return(expected, nil).
					Once()

				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Set(mock.Anything, "goals:1:10", expected).
					Return(nil).
					Once()

				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().Del(mock.Anything, "goals:1").Return(nil).Once()
			},
			wantGoal: func() domain.Goal {
				g := goalWithPastReminder
				g.Completed = true
				return g
			}(),
		},
		{
			name:   "выключение reminder очищает remindAt",
			id:     10,
			userID: 1,
			patch:  domain.GoalPatch{Reminder: types.ToNullable(false)},
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expected := goalWithFutureReminder
				expected.Reminder = false
				expected.RemindAt = nil

				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(goalWithFutureReminder, nil).
					Once()
				repo.EXPECT().
					PatchGoal(mock.Anything, int64(10), int64(1), expected).
					Return(expected, nil).
					Once()

				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Set(mock.Anything, "goals:1:10", expected).
					Return(nil).
					Once()

				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().Del(mock.Anything, "goals:1").Return(nil).Once()
			},
			wantGoal: func() domain.Goal {
				g := goalWithFutureReminder
				g.Reminder = false
				g.RemindAt = nil
				return g
			}(),
		},
		{
			name:   "очистка description через nil",
			id:     10,
			userID: 1,
			patch: domain.GoalPatch{
				Description: types.Nullable[string]{Set: true, Value: nil},
			},
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expected := baseGoal
				expected.Description = nil

				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(baseGoal, nil).
					Once()
				repo.EXPECT().
					PatchGoal(mock.Anything, int64(10), int64(1), expected).
					Return(expected, nil).
					Once()

				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Set(mock.Anything, "goals:1:10", expected).
					Return(nil).
					Once()

				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().Del(mock.Anything, "goals:1").Return(nil).Once()
			},
			wantGoal: func() domain.Goal {
				g := baseGoal
				g.Description = nil
				return g
			}(),
		},
		{
			name:   "ошибка репозитория при обновлении",
			id:     10,
			userID: 1,
			patch:  domain.GoalPatch{Title: types.ToNullable("New title")},
			setup: func(repo *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {
				expected := baseGoal
				expected.Title = "New title"

				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(baseGoal, nil).
					Once()
				repo.EXPECT().
					PatchGoal(mock.Anything, int64(10), int64(1), expected).
					Return(domain.Goal{}, errDB).
					Once()
			},
			wantErr: errDB,
		},
		{
			name:   "ошибки кэша при обновлении не фатальны",
			id:     10,
			userID: 1,
			patch:  domain.GoalPatch{Title: types.ToNullable("New title")},
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				expected := baseGoal
				expected.Title = "New title"

				repo.EXPECT().
					GetGoal(mock.Anything, int64(10), int64(1)).
					Return(baseGoal, nil).
					Once()
				repo.EXPECT().
					PatchGoal(mock.Anything, int64(10), int64(1), expected).
					Return(expected, nil).
					Once()

				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Set(mock.Anything, "goals:1:10", expected).
					Return(errors.New("redis down")).
					Once()

				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().
					Del(mock.Anything, "goals:1").
					Return(errors.New("redis down")).
					Once()
			},
			wantGoal: func() domain.Goal {
				g := baseGoal
				g.Title = "New title"
				return g
			}(),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc, repo, cache := newTestService(t)
			test.setup(repo, cache)

			got, err := svc.PatchGoal(
				context.Background(),
				test.id,
				test.userID,
				test.patch,
			)
			if test.wantErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, test.wantGoal, got)
		})
	}
}

func TestDeleteGoal(t *testing.T) {
	errDB := errors.New("some internal db error")

	tests := []struct {
		name    string
		id      int64
		userID  int64
		setup   func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient)
		wantErr error
	}{
		{
			name:    "некорректный id",
			id:      0,
			userID:  1,
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:    "некорректный userID",
			id:      10,
			userID:  0,
			setup:   func(_ *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:   "ошибка репозитория",
			id:     10,
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository, _ *goal_service.MockCacheClient) {
				repo.EXPECT().
					DeleteGoal(mock.Anything, int64(10), int64(1)).
					Return(errDB).
					Once()
			},
			wantErr: errDB,
		},
		{
			name:   "успешное удаление — сбрасываются цель и список",
			id:     10,
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				repo.EXPECT().
					DeleteGoal(mock.Anything, int64(10), int64(1)).
					Return(nil).
					Once()

				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().Del(mock.Anything, "goals:1:10").Return(nil).Once()

				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().Del(mock.Anything, "goals:1").Return(nil).Once()
			},
		},
		{
			name:   "ошибки кэша при удалении не фатальны",
			id:     10,
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository, cache *goal_service.MockCacheClient) {
				repo.EXPECT().
					DeleteGoal(mock.Anything, int64(10), int64(1)).
					Return(nil).
					Once()

				expectGoalCacheKey(cache, 1, 10, "goals:1:10")
				cache.EXPECT().
					Del(mock.Anything, "goals:1:10").
					Return(errors.New("redis down")).
					Once()

				expectGoalsCacheKey(cache, 1, "goals:1")
				cache.EXPECT().
					Del(mock.Anything, "goals:1").
					Return(errors.New("redis down")).
					Once()
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc, repo, cache := newTestService(t)
			test.setup(repo, cache)

			err := svc.DeleteGoal(context.Background(), test.id, test.userID)
			if test.wantErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestGetTelegramChatID(t *testing.T) {
	chatID := int64(123456)
	errDB := errors.New("some internal db error")

	tests := []struct {
		name       string
		userID     int64
		setup      func(repo *goal_service.MockGoalRepository)
		wantChatID *int64
		wantErr    error
	}{
		{
			name:    "некорректный userID",
			userID:  0,
			setup:   func(_ *goal_service.MockGoalRepository) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:   "успешное получение chatID",
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository) {
				repo.EXPECT().
					GetTelegramChatID(mock.Anything, int64(1)).
					Return(&chatID, nil).
					Once()
			},
			wantChatID: &chatID,
		},
		{
			name:   "chatID не задан",
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository) {
				repo.EXPECT().
					GetTelegramChatID(mock.Anything, int64(1)).
					Return(nil, nil).
					Once()
			},
			wantChatID: nil,
		},
		{
			name:   "ошибка репозитория",
			userID: 1,
			setup: func(repo *goal_service.MockGoalRepository) {
				repo.EXPECT().
					GetTelegramChatID(mock.Anything, int64(1)).
					Return(nil, errDB).
					Once()
			},
			wantErr: errDB,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc, repo, _ := newTestService(t)
			test.setup(repo)

			got, err := svc.GetTelegramChatID(context.Background(), test.userID)
			if test.wantErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, test.wantChatID, got)
		})
	}
}

func TestSetTelegramChatID(t *testing.T) {
	chatID := int64(123456)
	zero := int64(0)
	negative := int64(-10)
	errDB := errors.New("some internal db error")

	tests := []struct {
		name       string
		userID     int64
		chatID     *int64
		setup      func(repo *goal_service.MockGoalRepository)
		wantChatID *int64
		wantErr    error
	}{
		{
			name:    "некорректный userID",
			userID:  0,
			chatID:  &chatID,
			setup:   func(_ *goal_service.MockGoalRepository) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:    "нулевой chatID невалиден",
			userID:  1,
			chatID:  &zero,
			setup:   func(_ *goal_service.MockGoalRepository) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:    "отрицательный chatID невалиден",
			userID:  1,
			chatID:  &negative,
			setup:   func(_ *goal_service.MockGoalRepository) {},
			wantErr: platform_errors.ErrInvalidArgument,
		},
		{
			name:   "успешное сохранение chatID",
			userID: 1,
			chatID: &chatID,
			setup: func(repo *goal_service.MockGoalRepository) {
				repo.EXPECT().
					SetTelegramChatID(mock.Anything, int64(1), &chatID).
					Return(&chatID, nil).
					Once()
			},
			wantChatID: &chatID,
		},
		{
			name:   "сброс chatID через nil",
			userID: 1,
			chatID: nil,
			setup: func(repo *goal_service.MockGoalRepository) {
				repo.EXPECT().
					SetTelegramChatID(mock.Anything, int64(1), (*int64)(nil)).
					Return(nil, nil).
					Once()
			},
			wantChatID: nil,
		},
		{
			name:   "ошибка репозитория",
			userID: 1,
			chatID: &chatID,
			setup: func(repo *goal_service.MockGoalRepository) {
				repo.EXPECT().
					SetTelegramChatID(mock.Anything, int64(1), &chatID).
					Return(nil, errDB).
					Once()
			},
			wantErr: errDB,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc, repo, _ := newTestService(t)
			test.setup(repo)

			got, err := svc.SetTelegramChatID(context.Background(), test.userID, test.chatID)
			if test.wantErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, test.wantChatID, got)
		})
	}
}

func TestRequestTelegramVerification(t *testing.T) {
	errDB := errors.New("some internal db error")
	codePattern := regexp.MustCompile(`^\d{6}$`)
	future := time.Now().Add(5 * time.Minute).UTC()

	tests := []struct {
		name       string
		userID     int64
		telegramID int64
		setup      func(repo *goal_service.MockGoalRepository)
		want       domain.TelegramVerification
		wantErr    error
	}{
		{
			name:       "некорректный userID",
			userID:     0,
			telegramID: 123456,
			setup:      func(_ *goal_service.MockGoalRepository) {},
			wantErr:    platform_errors.ErrInvalidArgument,
		},
		{
			name:       "некорректный telegramID",
			userID:     1,
			telegramID: 0,
			setup:      func(_ *goal_service.MockGoalRepository) {},
			wantErr:    platform_errors.ErrInvalidArgument,
		},
		{
			name:       "ошибка репозитория",
			userID:     1,
			telegramID: 123456,
			setup: func(repo *goal_service.MockGoalRepository) {
				repo.EXPECT().
					CreateTelegramVerification(
						mock.Anything,
						int64(1),
						int64(123456),
						mock.MatchedBy(codePattern.MatchString),
						mock.Anything,
					).
					Return(domain.TelegramVerification{}, errDB).
					Once()
			},
			wantErr: errDB,
		},
		{
			name:       "успешная генерация кода",
			userID:     1,
			telegramID: 123456,
			setup: func(repo *goal_service.MockGoalRepository) {
				repo.EXPECT().
					CreateTelegramVerification(
						mock.Anything,
						int64(1),
						int64(123456),
						mock.MatchedBy(codePattern.MatchString),
						mock.MatchedBy(func(expiresAt time.Time) bool {
							return expiresAt.After(time.Now()) &&
								expiresAt.Before(time.Now().Add(11*time.Minute))
						}),
					).
					Return(domain.TelegramVerification{
						Code:      "123456",
						ExpiresAt: future,
					}, nil).
					Once()
			},
			want: domain.TelegramVerification{
				Code:      "123456",
				ExpiresAt: future,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			svc, repo, _ := newTestService(t)
			test.setup(repo)

			got, err := svc.RequestTelegramVerification(
				context.Background(),
				test.userID,
				test.telegramID,
			)
			if test.wantErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, test.want, got)
		})
	}
}
