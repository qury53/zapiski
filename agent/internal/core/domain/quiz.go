package domain

type QuizSource int32

const (
	QuizSourceUnspecified QuizSource = iota
	QuizSourceNote
	QuizSourceDocument
	QuizSourceManual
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

// добавить крутой скилл
