package document_transport

import (
	"crypto/sha256"
	"errors"
	"io"
	"os"
	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
	core_errors "github.com/qury53/GC_learn/agent/internal/core/errors"
	"github.com/qury53/GC_learn/platform/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	maxUploadSize = 20 << 20
)

func (t *DocumentTransport) UploadDocument(
	stream agentv1.DocumentService_UploadDocumentServer,
) error {
	ctx := stream.Context()

	userID, ok := auth.UserIDFrom(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "no identity")
	}

	first, err := stream.Recv()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return status.Error(codes.InvalidArgument, "empty document stream")
		}

		return err
	}

	meta := first.GetMeta()
	if meta == nil {
		return status.Error(codes.InvalidArgument, "first message must be meta")
	}

	tmp, err := os.CreateTemp("", "document-*")
	if err != nil {
		return status.Error(codes.Internal, "failed to create temp file")
	}

	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
	}()

	hash := sha256.New()
	dst := io.MultiWriter(tmp, hash)

	var total int64

	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}

		if msg.GetMeta() != nil {
			return status.Error(codes.InvalidArgument, "meta must be first")
		}

		chunk := msg.GetChunk()
		if len(chunk) == 0 {
			continue
		}

		total += int64(len(chunk))
		if total > maxUploadSize {
			return status.Error(codes.ResourceExhausted, "document too large")
		}

		if _, err := dst.Write(chunk); err != nil {
			return status.Error(codes.Internal, "write temp file")
		}
	}

	if total == 0 {
		return status.Error(codes.InvalidArgument, "empty document")
	}

	if meta.GetSizeBytes() > 0 && meta.GetSizeBytes() != total {
		return status.Error(codes.InvalidArgument, "size mismatch")
	}

	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return status.Error(codes.Internal, "seek temp file")
	}

	document, err := t.documentService.UploadDocument(ctx, userID, domain.UploadDocument{
		Filename:  meta.GetFilename(),
		MimeType:  meta.GetMimeType(),
		SizeBytes: total,
		Reader:    tmp,
	})

	if err != nil {
		return status.Error(core_errors.RespondCode(err), "upload document")
	}

	// 4. Для client-streaming обязательно SendAndClose.
	return stream.SendAndClose(&agentv1.UploadDocumentResponse{
		Document: DocumentToProto(&document),
	})
}
