package domain

import "time"

type QuizStatus int32

const (
	QuizStatusUnspicified QuizStatus = iota
	QuizStatusPending
	QuizStatusReady
	QuizStatusFailed
)

type QuizDifficulty int32

const (
	QuizDifficultyUnspecified QuizDifficulty = iota
	QuizDifficultyEasy
	QuizDifficutyMedium
	QuizDifficultyHard
)

type QuestionType int32

const (
	QuestionTypeUnspecified = iota
	QuestionTypeSingleChoice
	QuestionTypeMultipleChoice
	QuestionTypeTrueFalse
	QuestionTypeShortAnswer
)

type QuizSource = int32

const (
	QuizSourceUnspecified = iota
	QuizSourceNote
	QuizSourceDocument
)

type Quiz struct {
	Summary   QuizSummary
	Questions []Question
}

type QuizSummary struct {
	ID            int64
	Title         string
	Status        QuizStatus
	Difficulty    QuizDifficulty
	Source        QuizSource
	NoteID        *int64
	DocumentID    *int64
	QuestionCount int32
	Error         *string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type CreateQuiz struct {
	UserID   int64
	Source   QuizSource
	SourceID int64
	Settings QuizSettings
}

type QuizSettings struct {
	Title         string
	Difficulty    QuizDifficulty
	QuestionCount int32
	Additions     *string
	QuestionTypes []QuestionType
}

type Question struct {
	ID           int64
	Position     int32
	QuestionType QuestionType
	Prompt       string
	Option       []Option
	Points       int32
	SourcePage   *int32
	SourceQuote  *string
}

type Option struct {
	ID       int64
	Position int32
	Text     string
}

//Attempts

type AttemptStatus = int32

const (
	AttemptStatusUnspicified = iota
	AttemptStatusInProgress
	AttemptStatusSubmitted
	AttemptStatusAbandoned
)

type Attempt struct {
	ID           int64
	QuizID       int64
	Status       AttemptStatus
	StartedAt    time.Time
	FinishedAt   *time.Time
	EarnedPoints *int32
	MaxPoints    *int32
	ScorePercent float64
}

type QuestionsGenResponse struct {
	Notice    *string    `json:"notice"`
	Questions []Question `json:"questions"`
}
