package domain

import (
	"time"
)

type AttemptStatus int32

const (
	AttemptStatusUnspecified AttemptStatus = iota
	AttemptStatusInProgress
	AttemptStatusSubmitted
	AttemptStatusAbandoned
)

func (s AttemptStatus) String() string {
	switch s {
	case AttemptStatusInProgress:
		return "in-progress"
	case AttemptStatusSubmitted:
		return "submitted"
	case AttemptStatusAbandoned:
		return "abandoned"
	default:
		return "unspecified"
	}
}

func ParseAttemptStatus(value string) AttemptStatus {
	switch value {
	case "in-progress":
		return AttemptStatusInProgress
	case "submitted":
		return AttemptStatusSubmitted
	case "abandoned":
		return AttemptStatusAbandoned
	default:
		return AttemptStatusUnspecified
	}
}

type Attempt struct {
	Id            int64
	UserId        int64
	QuizId        int64
	Status        AttemptStatus
	StartedAt     time.Time
	FinishedAt    *time.Time
	EarnedPoints  *int32
	MaxPoints     *int32
	ScoredPercent *float64
}

func NewAttemptUninitialized(userID int64, quizID int64) Attempt {
	return Attempt{
		UserId:    userID,
		QuizId:    quizID,
		Status:    AttemptStatusInProgress,
		StartedAt: time.Now(),
	}
}
