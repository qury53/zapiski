package document

import (
	"context"
	"errors"
	"fmt"
	"io"

	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/api/internal/core/ports"
)

const uploadChunkSize = 64 << 10

func (c *DocumentClient) UploadDocument(
	ctx context.Context,
	meta ports.DocumentMeta,
	src io.Reader,
) (ports.Document, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	stream, err := c.client.UploadDocument(ctx)
	if err != nil {
		return ports.Document{}, fmt.Errorf("open upload stream: %w", err)
	}
	defer func() {
		_ = stream.CloseSend()
	}()

	if err := stream.Send(&agentv1.UploadDocumentRequest{
		Payload: &agentv1.UploadDocumentRequest_Meta{
			Meta: &agentv1.DocumentMeta{
				Filename:  meta.Filename,
				MimeType:  meta.MimeType,
				SizeBytes: meta.SizeBytes,
			},
		},
	}); err != nil {
		return ports.Document{}, fmt.Errorf("send document meta: %w", err)
	}

	buf := make([]byte, uploadChunkSize)

	for {
		n, readErr := src.Read(buf)

		if n > 0 {
			chunk := make([]byte, n)
			copy(chunk, buf[:n])

			if err := stream.Send(&agentv1.UploadDocumentRequest{
				Payload: &agentv1.UploadDocumentRequest_Chunk{
					Chunk: chunk,
				},
			}); err != nil {
				return ports.Document{}, fmt.Errorf("send document chunk: %w", err)
			}
		}

		if errors.Is(readErr, io.EOF) {
			break
		}

		if readErr != nil {
			return ports.Document{}, fmt.Errorf("read document body: %w", readErr)
		}
	}

	response, err := stream.CloseAndRecv()
	if err != nil {
		return ports.Document{}, fmt.Errorf("upload document: %w", err)
	}

	return fromProtoDocument(response.GetDocument()), nil
}
