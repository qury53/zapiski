package document_service

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (s *DocumentService) GetDocument(
	ctx context.Context,
	id int64,
	userID int64,
) (domain.Document, error) {
	if id <= 0 {
		return domain.Document{}, fmt.Errorf(
			"get document: id has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if userID <= 0 {
		return domain.Document{}, fmt.Errorf(
			"get document: userID has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	document, err := s.documentRepository.GetDocument(ctx, id, userID)
	if err != nil {
		return domain.Document{}, fmt.Errorf("get document: %w", err)
	}

	return document, nil
}
