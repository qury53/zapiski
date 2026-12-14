package document_service

import (
	"context"
	"fmt"

	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
)

func (s *DocumentService) DeleteDocument(
	ctx context.Context,
	id int64,
	userID int64,
) error {
	if id <= 0 {
		return fmt.Errorf(
			"delete document: id has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if userID <= 0 {
		return fmt.Errorf(
			"delete document: userID has to be positive: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if err := s.documentRepository.DeleteDocument(ctx, id, userID); err != nil {
		return fmt.Errorf("delete document: %w", err)
	}

	return nil
}
