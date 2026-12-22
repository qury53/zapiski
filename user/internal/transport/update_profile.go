package user_transport

import (
	"context"
	userv1 "shared/pkg/proto/user/v1"

	"github.com/qury53/GC_learn/platform/auth"
	"github.com/qury53/GC_learn/platform/errors"
	"github.com/qury53/GC_learn/platform/types"
	"github.com/qury53/GC_learn/user/internal/core/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (t *UserTransport) UpdateProfile(
	ctx context.Context,
	req *userv1.UpdateProfileRequest,
) (*userv1.UpdateProfileResponse, error) {
	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no identity")
	}

	user, err := t.service.UpdateProfile(ctx, userID, toPatch(req))
	if err != nil {
		return nil, errors.ToGRPCError(err)
	}

	return ToUpdateResponse(&user), nil
}

func toPatch(req *userv1.UpdateProfileRequest) domain.UserPatch {
	return domain.UserPatch{
		Username: types.ToNullableFromPtr(req.Username),
		Email:    types.ToNullableFromPtr(req.Email),
	}
}
