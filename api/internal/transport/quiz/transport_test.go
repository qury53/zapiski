package quiz

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/qury53/GC_learn/api/internal/core/ports"
	"github.com/qury53/GC_learn/platform/auth"
)

type fakeQuizService struct {
	generateRequest ports.GenerateQuizRequest

	userID int64
	limit  int32
	offset int32
}

func (s *fakeQuizService) GenerateQuiz(_ context.Context, req ports.GenerateQuizRequest) (ports.Quiz, error) {
	s.generateRequest = req

	return ports.Quiz{
		ID:            10,
		Title:         "Generated quiz",
		Source:        ports.QuizSourceNote,
		Status:        ports.QuizStatusReady,
		Difficulty:    ports.QuizDifficultyMedium,
		QuestionCount: 1,
		Version:       1,
		Questions: []ports.Question{
			{
				QuestionID: 100,
				Position:   1,
				Type:       ports.QuestionTypeSingleChoice,
				Quest:      "Question?",
				Points:     1,
				Options: []ports.Option{
					{OptionID: 1000, Position: 1, Answer: "Answer"},
				},
			},
		},
	}, nil
}

func (s *fakeQuizService) GetQuiz(context.Context, int64) (ports.Quiz, error) {
	return ports.Quiz{}, nil
}

func (s *fakeQuizService) StartAttempt(context.Context, int64) (int64, error) {
	return 0, nil
}

func (s *fakeQuizService) SubmitAnswer(context.Context, int64, int64, []int64, string) error {
	return nil
}

func (s *fakeQuizService) SubmitAttempt(context.Context, int64) (ports.Attempt, []ports.GradedQuestion, error) {
	return ports.Attempt{}, nil, nil
}

func (s *fakeQuizService) GetAttempt(context.Context, int64) (ports.Attempt, []ports.UserAnswer, []ports.GradedQuestion, error) {
	return ports.Attempt{}, nil, nil, nil
}

func (s *fakeQuizService) ListUserAttempts(_ context.Context, userID int64, limit int32, offset int32) ([]ports.Attempt, error) {
	s.userID = userID
	s.limit = limit
	s.offset = offset

	return []ports.Attempt{}, nil
}

func TestGenerateQuiz(t *testing.T) {
	service := &fakeQuizService{}
	transport := NewQuizTransport(service, nil)

	router := chi.NewRouter()
	router.Post("/quizzes/generate", transport.GenerateQuiz)

	request := httptest.NewRequest(
		http.MethodPost,
		"/quizzes/generate",
		strings.NewReader(`{"note_id":12,"question_count":5,"model":"test","chat_mode":2}`),
	)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, recorder.Code, recorder.Body.String())
	}

	if service.generateRequest.NoteID == nil || *service.generateRequest.NoteID != 12 {
		t.Fatalf("unexpected note id: %v", service.generateRequest.NoteID)
	}

	var response ports.Quiz
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.ID != 10 || response.Status != ports.QuizStatusReady {
		t.Fatalf("unexpected quiz response: %+v", response)
	}
}

func TestListUserAttemptsUsesIdentityFromContext(t *testing.T) {
	service := &fakeQuizService{}
	transport := NewQuizTransport(service, nil)

	router := chi.NewRouter()
	router.Get("/attempts", transport.ListUserAttempts)

	request := httptest.NewRequest(http.MethodGet, "/attempts?limit=20&offset=3", nil)
	request = request.WithContext(auth.WithClaims(request.Context(), &auth.Claims{UserID: 42}))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}

	if service.userID != 42 || service.limit != 20 || service.offset != 3 {
		t.Fatalf("unexpected list arguments: userID=%d limit=%d offset=%d", service.userID, service.limit, service.offset)
	}
}
