package user_transport

import (
	userv1 "shared/pkg/proto/user/v1"
	"time"

	"github.com/qury53/GC_learn/user/internal/core/domain"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func ToUpdateResponse(user *domain.UserProfile) *userv1.UpdateProfileResponse {
	return &userv1.UpdateProfileResponse{
		Profile: UserProfileDomainToProto(user),
	}
}

// UserProfileDomainToProto конвертирует доменную модель в proto-сообщение.
func UserProfileDomainToProto(u *domain.UserProfile) *userv1.UserProfile {
	if u == nil {
		return nil
	}
	return &userv1.UserProfile{
		Id:           u.ID,
		Username:     u.Username,
		Email:        u.Email,
		State:        verificationStatusDomainToProto(u.State),
		CreatedAt:    timeDomainToProto(u.CreatedAt),
		Subscription: timePtrDomainToProto(u.Subscription),
	}
}

// UserProfilesDomainToProto конвертирует срез доменных моделей в GetUsersResponse.
func UserProfilesDomainToProto(users []domain.UserProfile) *userv1.GetUsersResponse {
	resp := &userv1.GetUsersResponse{
		Users: make([]*userv1.UserProfile, 0, len(users)),
	}
	for i := range users {
		resp.Users = append(resp.Users, UserProfileDomainToProto(&users[i]))
	}

	return resp
}

// verificationStatusDomainToProto маппит доменный статус в proto-enum.
func verificationStatusDomainToProto(s domain.VerificationStatus) userv1.VerificationStatus {
	switch s {
	case domain.StatusActive:
		return userv1.VerificationStatus_VERIFICATION_STATUS_ACTIVE
	case domain.StatusPendingVerification:
		return userv1.VerificationStatus_VERIFICATION_STATUS_PENDING_VERIFICATION
	case domain.StatusBlocked:
		return userv1.VerificationStatus_VERIFICATION_STATUS_BLOCKED
	case domain.StatusUnknown:
		fallthrough
	default:
		return userv1.VerificationStatus_VERIFICATION_STATUS_UNSPECIFIED
	}
}

// timeDomainToProto безопасно конвертирует time.Time в *timestamppb.Timestamp.
// Нулевое время возвращается как nil, чтобы не сериализовать 1970-01-01.
func timeDomainToProto(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t)
}

// timePtrDomainToProto безопасно конвертирует *time.Time в *timestamppb.Timestamp.
// nil и нулевое время возвращаются как nil.
func timePtrDomainToProto(t *time.Time) *timestamppb.Timestamp {
	if t == nil || t.IsZero() {
		return nil
	}
	return timestamppb.New(*t)
}

// StatisticsToProto конвертирует доменную структуру Statistics в proto-сообщение UserStatistics.
func StatisticsToProto(s *domain.Statistics) *userv1.UserStatistics {
	var avgCompletionTime *timestamppb.Timestamp
	if !s.AvgQuizCompletionTime.IsZero() {
		avgCompletionTime = timestamppb.New(s.AvgQuizCompletionTime)
	}

	return &userv1.UserStatistics{
		TotalNotes:            s.TotalNotes,
		TokenSpent:            s.TokenSpent,
		QuizesCompleted:       s.QuizesCompleted,
		AvgRightQuiz:          s.AvgRightQuiz.GetValue(),
		AvgQuizCompletionTime: avgCompletionTime,
	}
}

// StatisticsPeriodToProto конвертирует доменный enum в proto enum.
func StatisticsPeriodToProto(p domain.StatisticsPeriod) userv1.StatisticsPeriod {
	switch p {
	case domain.StatisticsPeriodDay:
		return userv1.StatisticsPeriod_STATISTICS_PERIOD_DAY
	case domain.StatisticsPeriodWeek:
		return userv1.StatisticsPeriod_STATISTICS_PERIOD_WEEK
	case domain.StatisticsPeriodMonth:
		return userv1.StatisticsPeriod_STATISTICS_PERIOD_MONTH
	case domain.StatisticsPeriodYear:
		return userv1.StatisticsPeriod_STATISTICS_PERIOD_YEAR
	case domain.StatisticsPeriodTotal:
		return userv1.StatisticsPeriod_STATISTICS_PERIOD_TOTAL
	default:
		return userv1.StatisticsPeriod_STATISTICS_PERIOD_UNSPECIFIED
	}
}

// StatisticsPeriodFromProto конвертирует proto enum из запроса в доменный enum.
func StatisticsPeriodFromProto(p userv1.StatisticsPeriod) domain.StatisticsPeriod {
	switch p {
	case userv1.StatisticsPeriod_STATISTICS_PERIOD_DAY:
		return domain.StatisticsPeriodDay
	case userv1.StatisticsPeriod_STATISTICS_PERIOD_WEEK:
		return domain.StatisticsPeriodWeek
	case userv1.StatisticsPeriod_STATISTICS_PERIOD_MONTH:
		return domain.StatisticsPeriodMonth
	case userv1.StatisticsPeriod_STATISTICS_PERIOD_YEAR:
		return domain.StatisticsPeriodYear
	case userv1.StatisticsPeriod_STATISTICS_PERIOD_TOTAL:
		return domain.StatisticsPeriodTotal
	default:
		return domain.StatisticsPeriodUnspecified
	}
}
