package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/qury53/GC_learn/platform/errors"
	"github.com/qury53/GC_learn/platform/types"
)

type Goal struct {
	ID          int64
	Version     int64
	ParentID    *int64
	UserID      int64
	Title       string
	Description *string
	Completed   bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	Reminder    bool
	RemindAt    *time.Time
}

type GoalPatch struct {
	Title       types.Nullable[string]
	Description types.Nullable[string]
	Completed   types.Nullable[bool]
	Reminder    types.Nullable[bool]
	RemindAt    types.Nullable[time.Time]
}

// GoalRemind — минимальные данные, нужные для отправки напоминания.
type GoalRemind struct {
	GoalID         int64
	UserID         int64
	TelegramChatID int64
	Title          string
	RemindAt       time.Time
}

func (g *Goal) ApplyPatch(patch GoalPatch) error {
	tmp := *g

	if patch.Title.Set && patch.Title.Value != nil {
		tmp.Title = *patch.Title.Value
	}

	if patch.Description.Set {
		if patch.Description.Value == nil || strings.TrimSpace(*patch.Description.Value) == "" {
			tmp.Description = nil
		} else {
			tmp.Description = patch.Description.Value
		}
	}

	if patch.Completed.Set && patch.Completed.Value != nil {
		tmp.Completed = *patch.Completed.Value
	}

	if patch.Reminder.Set && patch.Reminder.Value != nil {
		tmp.Reminder = *patch.Reminder.Value

		// Выключение напоминания должно очищать время напоминания,
		// иначе нарушается инвариант reminder=false => remind_at IS NULL.
		if !tmp.Reminder {
			tmp.RemindAt = nil
		}
	}

	if patch.RemindAt.Set {
		tmp.RemindAt = patch.RemindAt.Value
	}

	*g = tmp

	return nil
}

func (g *Goal) Validate() error {
	titleLen := utf8.RuneCountInString(g.Title)
	if titleLen < 1 || titleLen > 100 {
		return fmt.Errorf(
			"goal title has to be between 1 and 100: %w",
			errors.ErrInvalidArgument,
		)
	}

	if g.Description != nil {
		descLen := utf8.RuneCountInString(*g.Description)
		if descLen < 1 || descLen > 2500 {
			return fmt.Errorf(
				"goal description has be between 1 and 2500: %w",
				errors.ErrInvalidArgument,
			)
		}
	}

	if g.Reminder {
		if g.RemindAt == nil {
			return fmt.Errorf(
				"goal remindAt has to be not NULL if reminder set: %w",
				errors.ErrInvalidArgument,
			)
		}
	} else if g.RemindAt != nil {
		return fmt.Errorf(
			"goal remindAt has to be NULL if reminder is off: %w",
			errors.ErrInvalidArgument,
		)
	}

	return nil
}

// ValidateRemindAtFuture проверяет, что новое/изменённое напоминание не в прошлом.
func (g *Goal) ValidateRemindAtFuture() error {
	if !g.Reminder || g.RemindAt == nil {
		return nil
	}

	if g.RemindAt.Before(time.Now()) {
		return fmt.Errorf(
			"goal remindAt cannot be in past: %w",
			errors.ErrInvalidArgument,
		)
	}

	return nil
}

func NewGoalUninitialized(
	parentID *int64,
	userID int64,
	title string,
	description *string,
	completed bool,
	reminder bool,
	remindAt *time.Time,
) Goal {
	now := time.Now()
	return Goal{
		ID:          -1,
		Version:     -1,
		UserID:      userID,
		ParentID:    parentID,
		Title:       title,
		Description: description,
		Completed:   completed,
		CreatedAt:   now,
		UpdatedAt:   now,
		Reminder:    reminder,
		RemindAt:    remindAt,
	}
}
