package transport

import (
	goalv1 "shared/pkg/proto/goal/v1"
	"time"

	"github.com/qury53/GC_learn/goal/internal/domain"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func ToPatchGoal(g *domain.Goal) *goalv1.PatchGoalResponse {
	return &goalv1.PatchGoalResponse{
		Goal: ToProtoGoal(g),
	}
}

func ToCreateGoal(g *domain.Goal) *goalv1.CreateGoalResponse {
	return &goalv1.CreateGoalResponse{
		Goal: ToProtoGoal(g),
	}
}

func ToGetGoals(goals []domain.Goal) *goalv1.GetGoalsResponse {
	return &goalv1.GetGoalsResponse{
		Goals: ToProtoGoals(goals),
	}
}

func ToGetGoal(g *domain.Goal) *goalv1.GetGoalResponse {
	return &goalv1.GetGoalResponse{
		Goal: ToProtoGoal(g),
	}
}

func ToProtoGoal(g *domain.Goal) *goalv1.Goal {
	if g == nil {
		return nil
	}

	return &goalv1.Goal{
		Id:          g.ID,
		Version:     g.Version,
		ParentId:    g.ParentID,
		Title:       g.Title,
		Description: g.Description,
		Completed:   g.Completed,
		CreatedAt:   timestamppb.New(g.CreatedAt),
		UpdatedAt:   timestamppb.New(g.UpdatedAt),
		DeletedAt:   toTimestampPtr(g.DeletedAt),
		Reminder:    proto.Bool(g.Reminder),
		RemindAt:    toTimestampPtr(g.RemindAt),
	}
}

func ToProtoGoals(goals []domain.Goal) []*goalv1.Goal {
	if goals == nil {
		return nil
	}

	res := make([]*goalv1.Goal, 0, len(goals))
	for i := range goals {
		res = append(res, ToProtoGoal(&goals[i]))
	}
	return res
}

func toTimestampPtr(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}
	return timestamppb.New(*t)
}
