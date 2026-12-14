package user_service

import (
	"context"

	"github.com/qury53/GC_learn/user/internal/core/domain"
)

func (s *UserService) GetUserStatistics(
	ctx context.Context,
	period domain.StatisticsPeriod,
) (domain.Statistics, error) {

	//TODO: Без квизов глупо начинать писать
	return domain.Statistics{}, nil
}
