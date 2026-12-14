package user_transport

import (
	"context"
	userv1 "shared/pkg/proto/user/v1"

	"github.com/qury53/GC_learn/user/internal/core/domain"
	transport_grpc_response "github.com/qury53/GC_learn/user/internal/core/transport/grpc"
	"google.golang.org/grpc/status"
)

func (t *UserTransport) GetUserStatistics(
	ctx context.Context,
	req *userv1.GetUserStatisticsRequest,
) (*userv1.GetUserStatisticsResponse, error) {
	statistics, err := t.service.GetUserStatistics(
		ctx,
		domain.StatisticsPeriod(req.GetPeriod()),
	)

	if err != nil {
		return nil, status.Error(
			transport_grpc_response.RespondCode(err),
			"GetUserStatistics error",
		)
	}

	return &userv1.GetUserStatisticsResponse{Statistics: StatisticsToProto(&statistics)}, nil
}
