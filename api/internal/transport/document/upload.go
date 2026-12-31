package document

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"

	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	core_errors "github.com/qury53/GC_learn/api/internal/core/errors"
	core_cookie "github.com/qury53/GC_learn/api/internal/core/http/cookie"
	core_http_response "github.com/qury53/GC_learn/api/internal/core/http/responce"
	"github.com/qury53/GC_learn/api/internal/core/ports"
)

const (
	maxUploadSize = 20 << 20
	maxMetaSize   = 64 << 10
)

func (t *DocumentTransport) Upload(w http.ResponseWriter, r *http.Request) {
	responseWriter := core_http_response.NewHTTPResponseHandler(t.log, w)

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	meta, src, cleanup, err := parseUpload(r)
	if err != nil {
		responseWriter.ErrorResponse(err, "invalid document upload")
		return
	}
	defer cleanup()

	ctx, cancel := context.WithCancel(core_cookie.WithForwardedMetadata(r))
	defer cancel()

	document, err := t.service.Upload(ctx, meta, src)
	if err != nil {
		responseWriter.ErrorResponse(err, "failed to upload document")
		return
	}

	statusCode := http.StatusCreated
	if document.Status == ports.DocumentStatusPending {
		statusCode = http.StatusAccepted
	}

	responseWriter.JSONResponse(document, statusCode)
}

func parseUpload(r *http.Request) (ports.DocumentMeta, io.Reader, func(), error) {
	contentType := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))

	if strings.HasPrefix(contentType, "multipart/form-data") {
		return parseMultipartUpload(r)
	}

	return parseRawUpload(r)
}

func parseMultipartUpload(r *http.Request) (ports.DocumentMeta, io.Reader, func(), error) {
	reader, err := r.MultipartReader()
	if err != nil {
		return ports.DocumentMeta{}, nil, func() {}, fmt.Errorf(
			"multipart reader: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	cleanup := func() {
		_ = r.Body.Close()
	}

	metaPart, err := reader.NextPart()
	if err != nil {
		cleanup()
		return ports.DocumentMeta{}, nil, func() {}, fmt.Errorf(
			"read meta part: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if metaPart.FormName() != "meta" {
		_ = metaPart.Close()
		cleanup()
		return ports.DocumentMeta{}, nil, func() {}, fmt.Errorf(
			"meta part must be first: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	var meta ports.DocumentMeta

	decoder := json.NewDecoder(io.LimitReader(metaPart, maxMetaSize))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&meta); err != nil {
		_ = metaPart.Close()
		cleanup()
		return ports.DocumentMeta{}, nil, func() {}, fmt.Errorf(
			"decode document meta: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	_ = metaPart.Close()

	filePart, err := reader.NextPart()
	if err != nil {
		cleanup()
		return ports.DocumentMeta{}, nil, func() {}, fmt.Errorf(
			"read file part: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if filePart.FormName() != "file" {
		_ = filePart.Close()
		cleanup()
		return ports.DocumentMeta{}, nil, func() {}, fmt.Errorf(
			"file part is required: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	cleanup = func() {
		_ = filePart.Close()
		_ = r.Body.Close()
	}

	if strings.TrimSpace(meta.Filename) == "" {
		meta.Filename = filePart.FileName()
	}

	if strings.TrimSpace(meta.MimeType) == "" {
		meta.MimeType = filePart.Header.Get("Content-Type")
	}

	meta, err = normalizeDocumentMeta(meta)
	if err != nil {
		cleanup()
		return ports.DocumentMeta{}, nil, func() {}, err
	}

	return meta, filePart, cleanup, nil
}

func parseRawUpload(r *http.Request) (ports.DocumentMeta, io.Reader, func(), error) {
	filename := strings.TrimSpace(r.Header.Get("X-Filename"))
	if filename == "" {
		filename = strings.TrimSpace(r.Header.Get("X-File-Name"))
	}

	sizeBytes := r.ContentLength
	if sizeBytes < 0 {
		sizeBytes = 0
	}

	meta, err := normalizeDocumentMeta(ports.DocumentMeta{
		Filename:  filename,
		MimeType:  r.Header.Get("Content-Type"),
		SizeBytes: sizeBytes,
	})
	if err != nil {
		return ports.DocumentMeta{}, nil, func() {}, err
	}

	return meta, r.Body, func() {}, nil
}

func normalizeDocumentMeta(meta ports.DocumentMeta) (ports.DocumentMeta, error) {
	meta.Filename = strings.TrimSpace(meta.Filename)
	meta.MimeType = normalizeMimeType(meta.MimeType)

	if meta.Filename == "" {
		return ports.DocumentMeta{}, fmt.Errorf(
			"filename is required: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if len(meta.Filename) > 255 {
		return ports.DocumentMeta{}, fmt.Errorf(
			"filename is too long: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if strings.ContainsRune(meta.Filename, 0) ||
		strings.ContainsAny(meta.Filename, `/\`) ||
		meta.Filename == "." ||
		meta.Filename == ".." {
		return ports.DocumentMeta{}, fmt.Errorf(
			"invalid filename: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if meta.MimeType == "" {
		return ports.DocumentMeta{}, fmt.Errorf(
			"mime type is required: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if meta.SizeBytes < 0 {
		return ports.DocumentMeta{}, fmt.Errorf(
			"size_bytes must be non-negative: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if meta.SizeBytes > maxUploadSize {
		return ports.DocumentMeta{}, fmt.Errorf(
			"document is too large: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	return meta, nil
}

func normalizeMimeType(value string) string {
	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil {
		return strings.TrimSpace(value)
	}

	return mediaType
}

func documentIDFromPath(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid document id: %w", core_errors.ErrInvalidArgument)
	}

	return id, nil
}
