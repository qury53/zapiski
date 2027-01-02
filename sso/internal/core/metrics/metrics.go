package sso_metrics

import "github.com/prometheus/client_golang/prometheus"

type AuthStatus string
type AuthReason string

const (
	StatusSuccess AuthStatus = "success"
	StatusFailure AuthStatus = "failure"

	ReasonNone               AuthReason = "none" // для успешных операций
	ReasonAlreadyExists      AuthReason = "already_exists"
	ReasonInvalidInput       AuthReason = "invalid_input"
	ReasonInvalidCredentials AuthReason = "invalid_credentials"
	ReasonUserNotFound       AuthReason = "user_not_found"
	ReasonUserBlocked        AuthReason = "user_blocked"
	ReasonNotVerified        AuthReason = "not_verified"
	ReasonCodeExpired        AuthReason = "code_expired"
	ReasonInvalidCode        AuthReason = "invalid_code"
	ReasonInternalError      AuthReason = "internal_error"
)

type AuthMetrics struct {
	registrations *prometheus.CounterVec
	logins        *prometheus.CounterVec
	verifications *prometheus.CounterVec
}

func NewAuthMetrics() *AuthMetrics {
	labels := []string{"status", "reason"}

	m := &AuthMetrics{
		registrations: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "zapiski",
				Subsystem: "auth",
				Name:      "registrations_total",
				Help:      "Количество попыток регистрации по статусам и причинам",
			},
			labels,
		),
		logins: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "zapiski",
				Subsystem: "auth",
				Name:      "logins_total",
				Help:      "Количество попыток входа по статусам и причинам",
			},
			labels,
		),
		verifications: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "zapiski",
				Subsystem: "auth",
				Name:      "verifications_total",
				Help:      "Количество попыток верификации по статусам и причинам",
			},
			labels,
		),
	}

	m.initSeries()
	return m
}

// initSeries заранее инициализирует базовые комбинации нулями,
// чтобы графики и алерты в Grafana работали сразу после запуска пода
func (m *AuthMetrics) initSeries() {
	m.registrations.WithLabelValues(string(StatusSuccess), string(ReasonNone))
	for _, r := range []AuthReason{ReasonAlreadyExists, ReasonInvalidInput, ReasonInternalError} {
		m.registrations.WithLabelValues(string(StatusFailure), string(r))
	}

	m.logins.WithLabelValues(string(StatusSuccess), string(ReasonNone))
	for _, r := range []AuthReason{ReasonInvalidCredentials, ReasonUserNotFound, ReasonUserBlocked, ReasonNotVerified, ReasonInternalError} {
		m.logins.WithLabelValues(string(StatusFailure), string(r))
	}

	m.verifications.WithLabelValues(string(StatusSuccess), string(ReasonNone))
	for _, r := range []AuthReason{ReasonCodeExpired, ReasonInvalidCode, ReasonUserNotFound, ReasonInternalError} {
		m.verifications.WithLabelValues(string(StatusFailure), string(r))
	}
}

// Хелпер-методы для чистого вызова из бизнес-логики

func (m *AuthMetrics) IncRegisterSuccess() {
	m.registrations.WithLabelValues(string(StatusSuccess), string(ReasonNone)).Inc()
}

func (m *AuthMetrics) IncRegisterFailure(reason AuthReason) {
	m.registrations.WithLabelValues(string(StatusFailure), string(reason)).Inc()
}

func (m *AuthMetrics) IncLoginSuccess() {
	m.logins.WithLabelValues(string(StatusSuccess), string(ReasonNone)).Inc()
}

func (m *AuthMetrics) IncLoginFailure(reason AuthReason) {
	m.logins.WithLabelValues(string(StatusFailure), string(reason)).Inc()
}

func (m *AuthMetrics) IncVerificationSuccess() {
	m.verifications.WithLabelValues(string(StatusSuccess), string(ReasonNone)).Inc()
}

func (m *AuthMetrics) IncVerificationFailure(reason AuthReason) {
	m.verifications.WithLabelValues(string(StatusFailure), string(reason)).Inc()
}

// Collectors для передачи в ваш NewRegistry(WithCollectors(...))
func (m *AuthMetrics) Collectors() []prometheus.Collector {
	return []prometheus.Collector{
		m.registrations,
		m.logins,
		m.verifications,
	}
}
