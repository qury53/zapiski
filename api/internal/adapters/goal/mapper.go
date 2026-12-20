package goal

import (
	"time"

	goalv1 "shared/pkg/proto/goal/v1"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func fromProtoGoal(goal *goalv1.Goal) ports.Goal {
	if goal == nil {
		return ports.Goal{}
	}

	var description *string
	if goal.Description != nil {
		value := *goal.Description
		description = &value
	}

	var parentID *int64
	if goal.ParentId != nil {
		value := *goal.ParentId
		parentID = &value
	}

	createdAt := time.Time{}
	if goal.GetCreatedAt() != nil {
		createdAt = goal.GetCreatedAt().AsTime()
	}

	updatedAt := time.Time{}
	if goal.GetUpdatedAt() != nil {
		updatedAt = goal.GetUpdatedAt().AsTime()
	}

	return ports.Goal{
		ID:          goal.GetId(),
		Version:     goal.GetVersion(),
		ParentID:    parentID,
		Title:       goal.GetTitle(),
		Description: description,
		Completed:   goal.GetCompleted(),
		Reminder:    goal.GetReminder(),
		RemindAt:    protoTimePtr(goal.GetRemindAt()),
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
		DeletedAt:   protoTimePtr(goal.GetDeletedAt()),
	}
}

func protoTimePtr(value *timestamppb.Timestamp) *time.Time {
	if value == nil {
		return nil
	}

	result := value.AsTime()
	return &result
}
