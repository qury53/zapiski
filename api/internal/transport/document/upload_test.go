package document

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"testing"

	"github.com/qury53/GC_learn/api/internal/core/ports"
)

type fakeDocumentService struct {
	meta ports.DocumentMeta
	data []byte
}

func (s *fakeDocumentService) Upload(
	_ context.Context,
	meta ports.DocumentMeta,
	src io.Reader,
) (ports.Document, error) {
	s.meta = meta
	s.data, _ = io.ReadAll(src)

	return ports.Document{
		ID:        1,
		Filename:  meta.Filename,
		MimeType:  meta.MimeType,
		SizeBytes: int64(len(s.data)),
		Status:    ports.DocumentStatusPending,
	}, nil
}

func (s *fakeDocumentService) Get(context.Context, int64) (ports.Document, error) {
	return ports.Document{}, nil
}

func (s *fakeDocumentService) Delete(context.Context, int64) error {
	return nil
}

func TestUploadMultipart(t *testing.T) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	metaHeader := textproto.MIMEHeader{}
	metaHeader.Set("Content-Disposition", `form-data; name="meta"`)
	metaHeader.Set("Content-Type", "application/json")

	metaPart, err := writer.CreatePart(metaHeader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := metaPart.Write([]byte(`{"filename":"lecture.pdf","mime_type":"application/pdf","size_bytes":4}`)); err != nil {
		t.Fatal(err)
	}

	filePart, err := writer.CreateFormFile("file", "lecture.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := filePart.Write([]byte("%PDF")); err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/documents", body)
	request.Header.Set("Content-Type", writer.FormDataContentType())

	recorder := httptest.NewRecorder()
	service := &fakeDocumentService{}
	transport := NewDocumentTransport(service, nil)
	transport.Upload(recorder, request)

	if recorder.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s", http.StatusAccepted, recorder.Code, recorder.Body.String())
	}
	if service.meta.Filename != "lecture.pdf" {
		t.Fatalf("unexpected filename: %q", service.meta.Filename)
	}
	if service.meta.MimeType != "application/pdf" {
		t.Fatalf("unexpected mime type: %q", service.meta.MimeType)
	}
	if string(service.data) != "%PDF" {
		t.Fatalf("unexpected body: %q", string(service.data))
	}
}

func TestUploadRejectsWrongPartOrder(t *testing.T) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	filePart, err := writer.CreateFormFile("file", "lecture.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := filePart.Write([]byte("%PDF")); err != nil {
		t.Fatal(err)
	}

	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/documents", body)
	request.Header.Set("Content-Type", writer.FormDataContentType())

	recorder := httptest.NewRecorder()
	service := &fakeDocumentService{}
	transport := NewDocumentTransport(service, nil)
	transport.Upload(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, recorder.Code, recorder.Body.String())
	}
}
