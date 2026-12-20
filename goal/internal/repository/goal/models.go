package repository

import (
	"time"

	"github.com/qury53/GC_learn/goal/internal/domain"
)

const goalColumns = `
	id,
	version,
	parent_id,
	user_id,
	title,
	description,
	completed,
	created_at,
	updated_at,
	deleted_at,
	reminder,
	remind_at
`

type GoalModel struct {
	ID          int64      `db:"id"`
	Version     int64      `db:"version"`
	ParentID    *int64     `db:"parent_id"`
	UserID      int64      `db:"user_id"`
	Title       string     `db:"title"`
	Description *string    `db:"description"`
	Completed   bool       `db:"completed"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
	DeletedAt   *time.Time `db:"deleted_at"`
	Reminder    bool       `db:"reminder"`
	RemindAt    *time.Time `db:"remind_at"`
}

func ToDomain(model GoalModel) domain.Goal {
	return domain.Goal{
		ID:          model.ID,
		Version:     model.Version,
		ParentID:    model.ParentID,
		UserID:      model.UserID,
		Title:       model.Title,
		Description: model.Description,
		Completed:   model.Completed,
		CreatedAt:   model.CreatedAt,
		UpdatedAt:   model.UpdatedAt,
		DeletedAt:   model.DeletedAt,
		Reminder:    model.Reminder,
		RemindAt:    model.RemindAt,
	}
}

func ToDomains(models []GoalModel) []domain.Goal {
	domains := make([]domain.Goal, 0, len(models))
	for _, model := range models {
		domains = append(domains, ToDomain(model))
	}

	return domains
}
