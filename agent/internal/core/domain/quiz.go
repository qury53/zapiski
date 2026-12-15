package domain

type QuizSource int32

const (
	QuizSourceUnspecified QuizSource = iota
	QuizSourceNote
	QuizSourceDocument
	QuizSourceManual
)

type QuestionType int32

const (
	QuestionTypeUnspecified QuestionType = iota
	QuestionTypeSingleChoice
	QuestionTypeMultipleChoice
	QuestionTypeTrueFalse
	QuestionTypeShortAnswer
)

type Quiz struct {
	Id            int64      `json:"id"`
	Version       int64      `json:"version"`
	UserId        int64      `json:"-"`
	NoteId        *int64     `json:"-"`
	DocumentId    *int64     `json:"-"`
	Title         string     `json:"title"`
	Source        QuizSource `json:"-"`
	Status        QuizStatus `json:"status"`
	Difficulty    string     `json:"difficulty"`
	QuestionCount int32      `json:"questionCount"`
	Questions     []Question `json:"questions"`
}

type Question struct {
	Id       int64    `json:"id"`
	Position int32    `json:"position"`
	Type     string   `json:"type"`
	Quest    string   `json:"quest"`
	Points   int32    `json:"points"`
	Options  []Option `json:"options"`
}

type Option struct {
	Id        int64  `json:"id"`
	Position  int32  `json:"position"`
	Answer    string `json:"answer"`
	IsCorrect bool   `json:"is_correct"`
}

type GradedQuestion struct {
	QuestionId    int64          `json:"question"`
	Position      int32          `json:"position"`
	Quest         string         `json:"quest"`
	Type          QuestionType   `json:"type"`
	TextAnswer    string         `json:"text_answer"`
	GradedOptions []GradedOption `json:"graded_options"`
	IsCorrect     bool           `json:"is_correct"`
	PointsAwarded int32          `json:"points_awarded"`
	MaxPoints     int32          `json:"max_points"`
}

type GradedOption struct {
	OptionId    int64  `json:"option"`
	Position    int32  `json:"position"`
	Answer      string `json:"answer"`
	IsCorrect   bool   `json:"is_correct"`
	WasSelected bool   `json:"was_selected"`
}

type UserAnswer struct {
	QuestionID        int64
	SelectedOptionIDs []int64
	TextAnswer        string
}

type QuestionForGrading struct {
	QuestionID int64
	Position   int32
	Type       string
	Quest      string
	MaxPoints  int32
	TextAnswer string
	Options    []OptionForGrading
}

type OptionForGrading struct {
	OptionID    int64
	Position    int32
	Answer      string
	IsCorrect   bool
	WasSelected bool
}

type QuizStatus int32

const (
	QuizStatusUnspecified QuizStatus = iota
	QuizStatusPending
	QuizStatusReady
	QuizStatusFailed
)

func (s QuizStatus) String() string {
	switch s {
	case QuizStatusPending:
		return "pending"
	case QuizStatusReady:
		return "ready"
	case QuizStatusFailed:
		return "failed"
	default:
		return "unspecified"
	}
}

func ParseQuizStatus(value string) QuizStatus {
	switch value {
	case "pending":
		return QuizStatusPending
	case "ready":
		return QuizStatusReady
	case "failed":
		return QuizStatusFailed
	default:
		return QuizStatusUnspecified
	}
}

func ParseQuizSource(value string) QuizSource {
	switch value {
	case "note":
		return QuizSourceNote
	case "document":
		return QuizSourceDocument
	case "manual":
		return QuizSourceManual
	default:
		return QuizSourceUnspecified
	}
}

func ParseQuestionType(value string) QuestionType {
	switch value {
	case "single-choice":
		return QuestionTypeSingleChoice
	case "multiple-choice":
		return QuestionTypeMultipleChoice
	case "true-false":
		return QuestionTypeTrueFalse
	case "short-answer":
		return QuestionTypeShortAnswer
	default:
		return QuestionTypeUnspecified
	}
}

func ParseQuestionTypeToString(value QuestionType) string {
	switch value {
	case QuestionTypeSingleChoice:
		return "single-choice"
	case QuestionTypeMultipleChoice:
		return "multiple-choice"
	case QuestionTypeTrueFalse:
		return "true-false"
	case QuestionTypeShortAnswer:
		return "short-answer"
	default:
		return "QuestionTypeUnspecified"
	}
}

var (
	Prompt = `Ты — генератор тестов. По конспекту ниже верни СТРОГО JSON без markdown и пояснений.

Формат:
{
  "title": "краткое название теста",
  "difficulty": "easy | medium | hard",
  "questions": [
    {
      "type": "single-choice | multiple-choice | true-false",
      "quest": "текст вопроса",
      "points": 1,
      "options": [
        {"answer": "вариант 1", "is_correct": false},
        {"answer": "вариант 2", "is_correct": true},
        {"answer": "вариант 3", "is_correct": false}
      ]
    }
  ]
}

Правила:
- type="single-choice" или "true-false" → РОВНО один вариант с "is_correct": true;
- type="multiple-choice" → минимум два верных;
- тип строго из списка выше, с дефисом;
- вариантов в вопросе — от 2 до 5.
`
)
