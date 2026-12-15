package quiz

import (
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/platform/logger"
)

type QuizClient struct {
	client agentv1.QuizServiceClient
	log    *logger.Logger
}

func NewQuizClient(
	client agentv1.QuizServiceClient,
	log *logger.Logger,
) *QuizClient {
	return &QuizClient{
		client: client,
		log:    log,
	}
}
