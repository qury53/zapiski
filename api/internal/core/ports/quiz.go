package ports

import (
	"context"
	"time"
)

// QuizSource describes where a quiz was generated from.
type QuizSource string

const (
	QuizSourceUnspecified QuizSource = "unspecified"
	QuizSourceNote        QuizSource = "note"
	QuizSourceDocument    QuizSource = "document"
	QuizSourceManual      QuizSource = "manual"
)

// QuizStatus is the lifecycle state of a quiz.
type QuizStatus string

const (
	QuizStatusUnspecified QuizStatus = "unspecified"
	QuizStatusPending     QuizStatus = "pending"
	QuizStatusReady       QuizStatus = "ready"
	QuizStatusFailed      QuizStatus = "failed"
)

// QuizDifficulty is the difficulty declared by the generator.
type QuizDifficulty string

const (
	QuizDifficultyUnspecified QuizDifficulty = "unspecified"
	QuizDifficultyEasy        QuizDifficulty = "easy"
	QuizDifficultyMedium      QuizDifficulty = "medium"
	QuizDifficultyHard        QuizDifficulty = "hard"
)

// QuestionType is the answer format of a question.
type QuestionType string

const (
	QuestionTypeUnspecified    QuestionType = "unspecified"
	QuestionTypeSingleChoice   QuestionType = "single-choice"
	QuestionTypeMultipleChoice QuestionType = "multiple-choice"
	QuestionTypeTrueFalse      QuestionType = "true-false"
	QuestionTypeShortAnswer    QuestionType = "short-answer"
)

// AttemptStatus is the lifecycle state of a quiz attempt.
type AttemptStatus string

const (
	AttemptStatusUnspecified AttemptStatus = "unspecified"
	AttemptStatusInProgress  AttemptStatus = "in-progress"
	AttemptStatusSubmitted   AttemptStatus = "submitted"
	AttemptStatusAbandoned   AttemptStatus = "abandoned"
)

// GenerateQuizRequest is the gateway input for quiz generation.
// Exactly one of NoteID or DocumentID must be set.
type GenerateQuizRequest struct {
	NoteID        *int64 `json:"note_id,omitempty"`
	DocumentID    *int64 `json:"document_id,omitempty"`
	QuestionCount int32  `json:"question_count,omitempty"`
	Model         string `json:"model,omitempty"`
	ChatMode      int64  `json:"chat_mode,omitempty"`
}

type Option struct {
	OptionID int64  `json:"option_id"`
	Position int32  `json:"position"`
	Answer   string `json:"answer"`
}

type Question struct {
	QuestionID int64        `json:"question_id"`
	Position   int32        `json:"position"`
	Type       QuestionType `json:"type"`
	Quest      string       `json:"quest"`
	Points     int32        `json:"points"`
	Options    []Option     `json:"options"`
}

type Quiz struct {
	ID            int64          `json:"id"`
	Title         string         `json:"title"`
	Source        QuizSource     `json:"source"`
	Status        QuizStatus     `json:"status"`
	Difficulty    QuizDifficulty `json:"difficulty"`
	QuestionCount int32          `json:"question_count"`
	Version       int64          `json:"version"`
	Questions     []Question     `json:"questions"`
}

type GradedOption struct {
	OptionID    int64  `json:"option_id"`
	Position    int32  `json:"position"`
	Answer      string `json:"answer"`
	IsCorrect   bool   `json:"is_correct"`
	WasSelected bool   `json:"was_selected"`
}

type GradedQuestion struct {
	QuestionID    int64          `json:"question_id"`
	Position      int32          `json:"position"`
	Quest         string         `json:"quest"`
	Type          QuestionType   `json:"type"`
	TextAnswer    string         `json:"text_answer"`
	Options       []GradedOption `json:"options"`
	IsCorrect     bool           `json:"is_correct"`
	PointsAwarded int32          `json:"points_awarded"`
	MaxPoints     int32          `json:"max_points"`
}

type Attempt struct {
	AttemptID     int64         `json:"attempt_id"`
	QuizID        int64         `json:"quiz_id"`
	Status        AttemptStatus `json:"status"`
	StartedAt     time.Time     `json:"started_at"`
	FinishedAt    *time.Time    `json:"finished_at,omitempty"`
	EarnedPoints  int32         `json:"earned_points"`
	MaxPoints     int32         `json:"max_points"`
	ScoredPercent float64       `json:"scored_percent"`
}

type UserAnswer struct {
	QuestionID        int64   `json:"question_id"`
	SelectedOptionIDs []int64 `json:"selected_option_ids"`
	TextAnswer        string  `json:"text_answer"`
}

// QuizClient is the gateway port for the agent QuizService.
type QuizClient interface {
	GenerateQuiz(ctx context.Context, req GenerateQuizRequest) (Quiz, error)
	GetQuiz(ctx context.Context, quizID int64) (Quiz, error)
	StartAttempt(ctx context.Context, quizID int64) (int64, error)
	SubmitAnswer(
		ctx context.Context,
		attemptID int64,
		questionID int64,
		selectedOptionIDs []int64,
		textAnswer string,
	) error
	SubmitAttempt(ctx context.Context, attemptID int64) (Attempt, []GradedQuestion, error)
	GetAttempt(ctx context.Context, attemptID int64) (Attempt, []UserAnswer, []GradedQuestion, error)
	ListUserAttempts(ctx context.Context, userID int64, limit int32, offset int32) ([]Attempt, error)
}
