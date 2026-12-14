package user_transport_test

import (
	"context"
	"errors"
	"testing"
	"time"

	userv1 "shared/pkg/proto/user/v1"

	"github.com/qury53/GC_learn/platform/logger"
	"github.com/qury53/GC_learn/user/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/user/internal/core/errors"
	user_transport "github.com/qury53/GC_learn/user/internal/transport"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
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

	limit := int64(10)
	offset := int64(20)

	errDB := errors.New("some internal db error")

	tests := []struct {
		name     string
		req      *userv1.GetUsersRequest
		setup    func(service *user_transport.MockUserService)
		wantResp *userv1.GetUsersResponse
		wantCode codes.Code
	}{
		{
			name: "успешное получение списка",
			req: &userv1.GetUsersRequest{
				Limit:  &limit,
				Offset: &offset,
			},
			setup: func(service *user_transport.MockUserService) {
				service.EXPECT().
					GetUsers(mock.Anything, &limit, &offset).
					Return(users, nil).
					Once()
			},
			wantResp: &userv1.GetUsersResponse{
				Users: []*userv1.UserProfile{
					{
						Id:        1,
						Username:  "qury1",
						Email:     "qury1@yandex.ru",
						State:     userv1.VerificationStatus_VERIFICATION_STATUS_ACTIVE,
						CreatedAt: timestamppb.New(t1),
					},
					{
						Id:        2,
						Username:  "qury2",
						Email:     "qury2@yandex.ru",
						State:     userv1.VerificationStatus_VERIFICATION_STATUS_PENDING_VERIFICATION,
						CreatedAt: timestamppb.New(t1),
					},
				},
			},
			wantCode: codes.OK,
		},
		{
			name: "пустой список — не-nil ответ с пустым списком",
			req:  &userv1.GetUsersRequest{},
			setup: func(service *user_transport.MockUserService) {
				service.EXPECT().
					GetUsers(mock.Anything, (*int64)(nil), (*int64)(nil)).
					Return([]domain.UserProfile{}, nil).
					Once()
			},
			wantResp: &userv1.GetUsersResponse{
				Users: []*userv1.UserProfile{},
			},
			wantCode: codes.OK,
		},
		{
			name: "невалидные параметры",
			req:  &userv1.GetUsersRequest{},
			setup: func(service *user_transport.MockUserService) {
				service.EXPECT().
					GetUsers(mock.Anything, (*int64)(nil), (*int64)(nil)).
					Return(nil, core_errors.ErrInvalidArgument).
					Once()
			},
			wantResp: nil,
			wantCode: codes.InvalidArgument,
		},
		{
			name: "внутренняя ошибка",
			req:  &userv1.GetUsersRequest{},
			setup: func(service *user_transport.MockUserService) {
				service.EXPECT().
					GetUsers(mock.Anything, (*int64)(nil), (*int64)(nil)).
					Return(nil, errDB).
					Once()
			},
			wantResp: nil,
			wantCode: codes.Internal,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := user_transport.NewMockUserService(t)
			test.setup(service)

			transport := user_transport.NewUserTransport(logger.NewNop(), service)

			resp, err := transport.GetUsers(context.Background(), test.req)
			if test.wantCode != codes.OK {
				require.Error(t, err)
				assert.Equal(t, test.wantCode, status.Code(err))
				assert.Nil(t, resp)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, resp)
			assert.True(
				t,
				proto.Equal(test.wantResp, resp),
				"got %v, want %v",
				resp,
				test.wantResp,
			)
		})
	}
}
