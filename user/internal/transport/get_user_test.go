package user_transport_test

import (
	"context"
	"errors"
	userv1 "shared/pkg/proto/user/v1"
	"testing"
	"time"

	"github.com/qury53/GC_learn/platform/auth"
	"github.com/qury53/GC_learn/platform/logger"
	"github.com/qury53/GC_learn/user/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/user/internal/core/errors"
	user_transport "github.com/qury53/GC_learn/user/internal/transport"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestGetUser(t *testing.T) {
	t1 := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	subscription := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	ctxWithUser := func(id int64) context.Context {
		return auth.WithClaims(context.Background(), &auth.Claims{UserID: id, TokenType: "test"})
	}

	tests := []struct {
		name      string
		ctx       context.Context
		req       *userv1.GetUserByIDRequest
		setupMock func(service *user_transport.MockUserService)
		wantResp  *userv1.GetUserByIDResponse
		wantCode  codes.Code
	}{
		{
			name: "успешное получение своего профиля (ID явно передан)",
			ctx:  ctxWithUser(1),
			req: &userv1.GetUserByIDRequest{
				UserId: int64(1),
			},

			setupMock: func(service *user_transport.MockUserService) {
				service.EXPECT().GetUserByID(mock.Anything, int64(1)).Return(
					domain.UserProfile{
						ID:           int64(1),
						Username:     "qury_test1",
						Email:        "qurytest1@gmail.com",
						State:        domain.StatusActive,
						CreatedAt:    t1,
						Subscription: &subscription,
					}, nil,
				).Once()
			},
			wantResp: &userv1.GetUserByIDResponse{
				User: &userv1.UserProfile{
					Id:           int64(1),
					Username:     "qury_test1",
					Email:        "qurytest1@gmail.com",
					State:        userv1.VerificationStatus_VERIFICATION_STATUS_ACTIVE,
					CreatedAt:    timestamppb.New(t1),
					Subscription: timestamppb.New(subscription),
				},
			},

			wantCode: codes.OK,
		},
		{
			name: "ID из JWT claims не совпадает с переданным, доступ запрещен",
			ctx:  ctxWithUser(2),
			req: &userv1.GetUserByIDRequest{
				UserId: int64(1),
			},

			setupMock: func(service *user_transport.MockUserService) {},
			wantResp:  nil,
			wantCode:  codes.PermissionDenied,
		},
		{
			name: "user_id не передан — берём ID из claims",
			ctx:  ctxWithUser(1),
			req:  &userv1.GetUserByIDRequest{},

			setupMock: func(service *user_transport.MockUserService) {
				service.EXPECT().GetUserByID(mock.Anything, int64(1)).Return(
					domain.UserProfile{
						ID:        int64(1),
						Username:  "qury_test1",
						Email:     "qurytest1@gmail.com",
						State:     domain.StatusActive,
						CreatedAt: t1,
					}, nil,
				).Once()
			},
			wantResp: &userv1.GetUserByIDResponse{
				User: &userv1.UserProfile{
					Id:        int64(1),
					Username:  "qury_test1",
					Email:     "qurytest1@gmail.com",
					State:     userv1.VerificationStatus_VERIFICATION_STATUS_ACTIVE,
					CreatedAt: timestamppb.New(t1),
				},
			},
			wantCode: codes.OK,
		},
		{
			name: "Пользователь не найден",
			ctx:  ctxWithUser(1),
			req: &userv1.GetUserByIDRequest{
				UserId: int64(1),
			},

			setupMock: func(service *user_transport.MockUserService) {
				service.EXPECT().GetUserByID(mock.Anything, int64(1)).Return(
					domain.UserProfile{}, core_errors.ErrNotFound,
				).Once()
			},
			wantResp: nil,
			wantCode: codes.NotFound,
		},
		{
			name: "левая, внутрення ошибка",
			ctx:  ctxWithUser(42),
			req:  &userv1.GetUserByIDRequest{UserId: int64(42)},
			setupMock: func(service *user_transport.MockUserService) {
				service.EXPECT().
					GetUserByID(mock.Anything, int64(42)).
					Return(domain.UserProfile{}, errors.New("unexpected db error")).
					Once()
			},
			wantResp: nil,
			wantCode: codes.Internal,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			serviceMock := user_transport.NewMockUserService(t)
			if test.setupMock != nil {
				test.setupMock(serviceMock)
			}

			transport := user_transport.NewUserTransport(logger.NewNop(), serviceMock)

			resp, err := transport.GetUserByID(test.ctx, test.req)
			if test.wantCode != codes.OK {
				require.Error(t, err)

				assert.Equal(t, test.wantCode, status.Code(err))
				assert.Nil(t, resp)
				return
			}

			require.NoError(t, err)

			assert.Equal(t, test.wantResp, resp)
		})
	}
}
