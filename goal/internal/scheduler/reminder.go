package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/qury53/GC_learn/goal/internal/domain"
	goal_rabbitmq "github.com/qury53/GC_learn/goal/internal/transport/rabbitmq"
	"github.com/qury53/GC_learn/platform/logger"
)

const tickTimeout = 30 * time.Second

type ReminderScheduler struct {
	remindGetter RemindGetter
	publisher    EventPublisher
	log          *logger.Logger
	interval     time.Duration
}

type EventPublisher interface {
	PublishGoalReminder(ctx context.Context, msg goal_rabbitmq.ReminderDue) error
}

// RemindGetter отдаёт цели, время напоминания которых уже наступило,
// и умеет помечать их опубликованными.
type RemindGetter interface {
	GetToRemind(ctx context.Context) ([]domain.GoalRemind, error)
	MarkReminded(ctx context.Context, goalIDs []int64) error
}

func NewReminderScheduler(
	log *logger.Logger,
	interval time.Duration,
	remindGetter RemindGetter,
	publisher EventPublisher,
) *ReminderScheduler {
	if interval <= 0 {
		interval = time.Minute
	}

	return &ReminderScheduler{
		remindGetter: remindGetter,
		publisher:    publisher,
		log:          log,
		interval:     interval,
	}
}

func (s *ReminderScheduler) Run(ctx context.Context) error {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	s.log.Info(
		"goal reminder scheduler started",
		slog.Duration("interval", s.interval),
	)

	s.runOnce(ctx)

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.runOnce(ctx)
		}
	}
}

func (s *ReminderScheduler) runOnce(parentCtx context.Context) {
	ctx, cancel := context.WithTimeout(parentCtx, tickTimeout)
	defer cancel()

	reminders, err := s.remindGetter.GetToRemind(ctx)
	if err != nil {
		s.log.Warn(
			"failed to get goals to remind",
			slog.Any("error", err),
		)

		return
	}

	if len(reminders) == 0 {
		return
	}

	publishedIDs := make([]int64, 0, len(reminders))

	for _, reminder := range reminders {
		event := goal_rabbitmq.ReminderDue{
			EventID: fmt.Sprintf(
				"%d:%d",
				reminder.GoalID,
				reminder.RemindAt.Unix(),
			),
			GoalID:         reminder.GoalID,
			UserID:         reminder.UserID,
			TelegramChatID: reminder.TelegramChatID,
			Title:          reminder.Title,
			RemindAt:       reminder.RemindAt,
		}

		if err := s.publisher.PublishGoalReminder(ctx, event); err != nil {
			s.log.Error(
				"failed to publish goal reminder",
				slog.Int64("goal_id", reminder.GoalID),
				slog.Int64("user_id", reminder.UserID),
				slog.Any("error", err),
			)

			continue
		}

		publishedIDs = append(publishedIDs, reminder.GoalID)
	}

	if len(publishedIDs) == 0 {
		return
	}

	if err := s.remindGetter.MarkReminded(ctx, publishedIDs); err != nil {
		s.log.Error(
			"failed to mark goals reminded",
			slog.Int("published", len(publishedIDs)),
			slog.Any("error", err),
		)

		return
	}

	s.log.Info(
		"goal reminders published",
		slog.Int("count", len(publishedIDs)),
	)
}
