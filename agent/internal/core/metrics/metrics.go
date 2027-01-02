package agent_metrics

import (
	"context"
	"errors"

	"github.com/prometheus/client_golang/prometheus"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	platform_errors "github.com/qury53/GC_learn/platform/errors"
)

type Status string
type Reason string

const (
	StatusSuccess Status = "success"
	StatusFailure Status = "failure"

	ReasonNone                Reason = "none"
	ReasonInvalidInput        Reason = "invalid_input"
	ReasonNotFound            Reason = "not_found"
	ReasonConflict            Reason = "conflict"
	ReasonUnauthorized        Reason = "unauthorized"
	ReasonUnprocessable       Reason = "unprocessable"
	ReasonRateLimited         Reason = "rate_limited"
	ReasonInsufficientBalance Reason = "insufficient_balance"
	ReasonAIError             Reason = "ai_error"
	ReasonParseError          Reason = "parse_error"
	ReasonTimeout             Reason = "timeout"
	ReasonCanceled            Reason = "canceled"
	ReasonInternalError       Reason = "internal_error"

	TokenTypeInput  = "input"
	TokenTypeOutput = "output"
	TokenTypeTotal  = "total"
	TokenTypeCached = "cached"

	QuizSourceNote        = "note"
	QuizSourceDocument    = "document"
	QuizSourceManual      = "manual"
	QuizSourceUnspecified = "unspecified"

	NoteSourceManual      = "manual"
	NoteSourceMessage     = "message"
	NoteSourceUnspecified = "unspecified"
)

type Metrics struct {
	chatCompletions       *prometheus.CounterVec
	aiTokens              *prometheus.CounterVec
	quizGenerations       *prometheus.CounterVec
	quizAnswers           *prometheus.CounterVec
	quizAttemptsStarted   *prometheus.CounterVec
	quizAttemptsSubmitted *prometheus.CounterVec
	quizAttemptScores     prometheus.Histogram
	notesCreated          *prometheus.CounterVec
	notesUpdated          *prometheus.CounterVec
	notesDeleted          *prometheus.CounterVec
	documentsUploaded     *prometheus.CounterVec
	documentUploadSize    prometheus.Histogram
}

func NewMetrics() *Metrics {
	m := &Metrics{
		chatCompletions: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "myapp",
				Subsystem: "agent",
				Name:      "chat_completions_total",
				Help:      "Количество запросов на генерацию ответа AI по статусам и причинам",
			},
			[]string{"status", "reason"},
		),
		aiTokens: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "myapp",
				Subsystem: "agent",
				Name:      "ai_tokens_total",
				Help:      "Количество токенов AI по моделям и типам",
			},
			[]string{"model", "type"},
		),
		quizGenerations: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "myapp",
				Subsystem: "agent",
				Name:      "quiz_generations_total",
				Help:      "Количество попыток генерации тестов по статусам, причинам и источникам",
			},
			[]string{"status", "reason", "source"},
		),
		quizAnswers: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "myapp",
				Subsystem: "agent",
				Name:      "quiz_answers_total",
				Help:      "Количество попыток сохранения ответов на вопросы теста",
			},
			[]string{"status", "reason"},
		),
		quizAttemptsStarted: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "myapp",
				Subsystem: "agent",
				Name:      "quiz_attempts_started_total",
				Help:      "Количество попыток начать прохождение теста по статусам и причинам",
			},
			[]string{"status", "reason"},
		),
		quizAttemptsSubmitted: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "myapp",
				Subsystem: "agent",
				Name:      "quiz_attempts_submitted_total",
				Help:      "Количество попыток завершить прохождение теста по статусам и причинам",
			},
			[]string{"status", "reason"},
		),
		quizAttemptScores: prometheus.NewHistogram(
			prometheus.HistogramOpts{
				Namespace: "myapp",
				Subsystem: "agent",
				Name:      "quiz_attempt_score_percent",
				Help:      "Распределение результатов завершённых попыток теста в процентах",
				Buckets:   []float64{0, 20, 40, 60, 80, 100},
			},
		),
		notesCreated: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "myapp",
				Subsystem: "agent",
				Name:      "notes_created_total",
				Help:      "Количество попыток создания конспектов по статусам, причинам и источникам",
			},
			[]string{"status", "reason", "source"},
		),
		notesUpdated: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "myapp",
				Subsystem: "agent",
				Name:      "notes_updated_total",
				Help:      "Количество попыток обновления конспектов по статусам и причинам",
			},
			[]string{"status", "reason"},
		),
		notesDeleted: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "myapp",
				Subsystem: "agent",
				Name:      "notes_deleted_total",
				Help:      "Количество попыток удаления конспектов по статусам и причинам",
			},
			[]string{"status", "reason"},
		),
		documentsUploaded: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "myapp",
				Subsystem: "agent",
				Name:      "documents_uploaded_total",
				Help:      "Количество попыток загрузки документов по статусам и причинам",
			},
			[]string{"status", "reason"},
		),
		documentUploadSize: prometheus.NewHistogram(
			prometheus.HistogramOpts{
				Namespace: "myapp",
				Subsystem: "agent",
				Name:      "document_upload_size_bytes",
				Help:      "Распределение размеров загруженных документов в байтах",
				Buckets:   []float64{1 << 10, 32 << 10, 256 << 10, 1 << 20, 5 << 20, 10 << 20, 20 << 20},
			},
		),
	}

	m.initSeries()
	return m
}

// initSeries заранее инициализирует базовые комбинации нулями,
// чтобы графики и алерты в Grafana работали сразу после запуска пода.
func (m *Metrics) initSeries() {
	m.chatCompletions.WithLabelValues(string(StatusSuccess), string(ReasonNone))
	for _, r := range []Reason{
		ReasonInvalidInput, ReasonNotFound, ReasonUnauthorized, ReasonRateLimited,
		ReasonInsufficientBalance, ReasonAIError, ReasonTimeout, ReasonCanceled,
		ReasonInternalError,
	} {
		m.chatCompletions.WithLabelValues(string(StatusFailure), string(r))
	}

	quizFailureReasons := []Reason{
		ReasonInvalidInput, ReasonNotFound, ReasonUnauthorized, ReasonUnprocessable,
		ReasonRateLimited, ReasonInsufficientBalance, ReasonAIError, ReasonParseError,
		ReasonTimeout, ReasonCanceled, ReasonInternalError,
	}
	for _, source := range []string{QuizSourceNote, QuizSourceDocument, QuizSourceManual, QuizSourceUnspecified} {
		m.quizGenerations.WithLabelValues(string(StatusSuccess), string(ReasonNone), source)
		for _, r := range quizFailureReasons {
			m.quizGenerations.WithLabelValues(string(StatusFailure), string(r), source)
		}
	}

	m.quizAnswers.WithLabelValues(string(StatusSuccess), string(ReasonNone))
	for _, r := range []Reason{ReasonInvalidInput, ReasonNotFound, ReasonConflict, ReasonInternalError} {
		m.quizAnswers.WithLabelValues(string(StatusFailure), string(r))
	}

	m.quizAttemptsStarted.WithLabelValues(string(StatusSuccess), string(ReasonNone))
	for _, r := range []Reason{ReasonInvalidInput, ReasonNotFound, ReasonUnauthorized, ReasonUnprocessable, ReasonInternalError} {
		m.quizAttemptsStarted.WithLabelValues(string(StatusFailure), string(r))
	}

	m.quizAttemptsSubmitted.WithLabelValues(string(StatusSuccess), string(ReasonNone))
	for _, r := range []Reason{ReasonInvalidInput, ReasonNotFound, ReasonUnauthorized, ReasonInternalError} {
		m.quizAttemptsSubmitted.WithLabelValues(string(StatusFailure), string(r))
	}

	for _, source := range []string{NoteSourceManual, NoteSourceMessage, NoteSourceUnspecified} {
		m.notesCreated.WithLabelValues(string(StatusSuccess), string(ReasonNone), source)
		for _, r := range []Reason{ReasonInvalidInput, ReasonNotFound, ReasonInternalError} {
			m.notesCreated.WithLabelValues(string(StatusFailure), string(r), source)
		}
	}

	m.notesUpdated.WithLabelValues(string(StatusSuccess), string(ReasonNone))
	for _, r := range []Reason{ReasonInvalidInput, ReasonNotFound, ReasonConflict, ReasonInternalError} {
		m.notesUpdated.WithLabelValues(string(StatusFailure), string(r))
	}

	m.notesDeleted.WithLabelValues(string(StatusSuccess), string(ReasonNone))
	for _, r := range []Reason{ReasonInvalidInput, ReasonNotFound, ReasonConflict, ReasonInternalError} {
		m.notesDeleted.WithLabelValues(string(StatusFailure), string(r))
	}

	m.documentsUploaded.WithLabelValues(string(StatusSuccess), string(ReasonNone))
	for _, r := range []Reason{ReasonInvalidInput, ReasonInternalError} {
		m.documentsUploaded.WithLabelValues(string(StatusFailure), string(r))
	}
}

// ReasonFromError маппит доменную ошибку в причину отказа для метрик.
func ReasonFromError(err error) Reason {
	switch {
	case err == nil:
		return ReasonNone
	case errors.Is(err, core_errors.ErrInvalidArgument):
		return ReasonInvalidInput
	case errors.Is(err, core_errors.ErrNotFound):
		return ReasonNotFound
	case errors.Is(err, core_errors.ErrUnauthorized):
		return ReasonUnauthorized
	case errors.Is(err, platform_errors.ErrConflict):
		return ReasonConflict
	case errors.Is(err, core_errors.ErrUnprocessableEntity):
		return ReasonUnprocessable
	case errors.Is(err, core_errors.ErrTooMantRequest):
		return ReasonRateLimited
	case errors.Is(err, core_errors.InsufficientBalance):
		return ReasonInsufficientBalance
	case errors.Is(err, context.DeadlineExceeded):
		return ReasonTimeout
	case errors.Is(err, context.Canceled):
		return ReasonCanceled
	default:
		return ReasonInternalError
	}
}

// AIReasonFromError маппит ошибку AI-провайдера в причину отказа.
func AIReasonFromError(err error) Reason {
	switch {
	case errors.Is(err, core_errors.InsufficientBalance):
		return ReasonInsufficientBalance
	case errors.Is(err, core_errors.ErrTooMantRequest):
		return ReasonRateLimited
	case errors.Is(err, core_errors.ErrUnauthorized):
		return ReasonUnauthorized
	case errors.Is(err, context.DeadlineExceeded):
		return ReasonTimeout
	case errors.Is(err, context.Canceled):
		return ReasonCanceled
	default:
		return ReasonAIError
	}
}

func (m *Metrics) ChatCompletionSuccess() {
	m.chatCompletions.WithLabelValues(string(StatusSuccess), string(ReasonNone)).Inc()
}

func (m *Metrics) ChatCompletionFailure(reason Reason) {
	m.chatCompletions.WithLabelValues(string(StatusFailure), string(reason)).Inc()
}

func (m *Metrics) ObserveTokenUsage(model string, input, output, total, cached int) {
	if model == "" {
		model = "unspecified"
	}

	if total == 0 && input+output > 0 {
		total = input + output
	}

	add := func(tokenType string, value int) {
		if value > 0 {
			m.aiTokens.WithLabelValues(model, tokenType).Add(float64(value))
		}
	}

	add(TokenTypeInput, input)
	add(TokenTypeOutput, output)
	add(TokenTypeTotal, total)
	add(TokenTypeCached, cached)
}

func (m *Metrics) QuizGenerationSuccess(source string) {
	m.quizGenerations.WithLabelValues(string(StatusSuccess), string(ReasonNone), source).Inc()
}

func (m *Metrics) QuizGenerationFailure(reason Reason, source string) {
	m.quizGenerations.WithLabelValues(string(StatusFailure), string(reason), source).Inc()
}

func (m *Metrics) QuizAnswerSuccess() {
	m.quizAnswers.WithLabelValues(string(StatusSuccess), string(ReasonNone)).Inc()
}

func (m *Metrics) QuizAnswerFailure(reason Reason) {
	m.quizAnswers.WithLabelValues(string(StatusFailure), string(reason)).Inc()
}

func (m *Metrics) QuizAttemptStartedSuccess() {
	m.quizAttemptsStarted.WithLabelValues(string(StatusSuccess), string(ReasonNone)).Inc()
}

func (m *Metrics) QuizAttemptStartedFailure(reason Reason) {
	m.quizAttemptsStarted.WithLabelValues(string(StatusFailure), string(reason)).Inc()
}

func (m *Metrics) QuizAttemptSubmittedSuccess(scorePercent float64) {
	m.quizAttemptsSubmitted.WithLabelValues(string(StatusSuccess), string(ReasonNone)).Inc()
	m.quizAttemptScores.Observe(scorePercent)
}

func (m *Metrics) QuizAttemptSubmittedFailure(reason Reason) {
	m.quizAttemptsSubmitted.WithLabelValues(string(StatusFailure), string(reason)).Inc()
}

func (m *Metrics) NoteCreatedSuccess(source string) {
	m.notesCreated.WithLabelValues(string(StatusSuccess), string(ReasonNone), source).Inc()
}

func (m *Metrics) NoteCreatedFailure(reason Reason, source string) {
	m.notesCreated.WithLabelValues(string(StatusFailure), string(reason), source).Inc()
}

func (m *Metrics) NoteUpdatedSuccess() {
	m.notesUpdated.WithLabelValues(string(StatusSuccess), string(ReasonNone)).Inc()
}

func (m *Metrics) NoteUpdatedFailure(reason Reason) {
	m.notesUpdated.WithLabelValues(string(StatusFailure), string(reason)).Inc()
}

func (m *Metrics) NoteDeletedSuccess() {
	m.notesDeleted.WithLabelValues(string(StatusSuccess), string(ReasonNone)).Inc()
}

func (m *Metrics) NoteDeletedFailure(reason Reason) {
	m.notesDeleted.WithLabelValues(string(StatusFailure), string(reason)).Inc()
}

func (m *Metrics) DocumentUploadSuccess(sizeBytes int64) {
	m.documentsUploaded.WithLabelValues(string(StatusSuccess), string(ReasonNone)).Inc()
	m.documentUploadSize.Observe(float64(sizeBytes))
}

func (m *Metrics) DocumentUploadFailure(reason Reason) {
	m.documentsUploaded.WithLabelValues(string(StatusFailure), string(reason)).Inc()
}

func (m *Metrics) Collectors() []prometheus.Collector {
	return []prometheus.Collector{
		m.chatCompletions,
		m.aiTokens,
		m.quizGenerations,
		m.quizAnswers,
		m.quizAttemptsStarted,
		m.quizAttemptsSubmitted,
		m.quizAttemptScores,
		m.notesCreated,
		m.notesUpdated,
		m.notesDeleted,
		m.documentsUploaded,
		m.documentUploadSize,
	}
}
