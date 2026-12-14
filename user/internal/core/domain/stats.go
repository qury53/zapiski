package domain

import (
	"time"

	"google.golang.org/genproto/googleapis/type/decimal"
)

// статистика
type Statistics struct {
	TotalNotes            int64
	TokenSpent            int64
	QuizesCompleted       int64
	AvgRightQuiz          decimal.Decimal
	AvgQuizCompletionTime time.Time
}

type StatisticsPeriod int32

const (
	StatisticsPeriodUnspecified StatisticsPeriod = iota
	StatisticsPeriodDay
	StatisticsPeriodWeek
	StatisticsPeriodMonth
	StatisticsPeriodYear
	StatisticsPeriodTotal
)

func (p StatisticsPeriod) String() string {
	switch p {
	case StatisticsPeriodUnspecified:
		return "STATISTICS_PERIOD_UNSPECIFIED"
	case StatisticsPeriodDay:
		return "STATISTICS_PERIOD_DAY"
	case StatisticsPeriodWeek:
		return "STATISTICS_PERIOD_WEEK"
	case StatisticsPeriodMonth:
		return "STATISTICS_PERIOD_MONTH"
	case StatisticsPeriodYear:
		return "STATISTICS_PERIOD_YEAR"
	case StatisticsPeriodTotal:
		return "STATISTICS_PERIOD_TOTAL"
	default:
		return "UNKNOWN"
	}
}
