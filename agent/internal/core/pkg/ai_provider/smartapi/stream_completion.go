package ai_provider_smartapi

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

const maxSSELineSize = 1024 * 1024

func (p *SmartAPIProvider) StreamCompletion(
	ctx context.Context,
	request domain.ChatRequest,
	onDelta func(delta string) error,
) (domain.ChatResponse, error) {
	model := strings.TrimSpace(string(request.Model))
	if model == "" {
		model = strings.TrimSpace(p.defaultModel)
	}
	request.Model = domain.ChatModel(model)

	dtoReq := domainReqToDto(request, true)

	p.log.Debug(
		"starting streaming completion generation",
		slog.String("model", dtoReq.Dto),
		slog.Int("messages", len(dtoReq.Messages)),
	)

	payload, err := json.Marshal(dtoReq)
	if err != nil {
		return domain.ChatResponse{}, fmt.Errorf("marshaling failed: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		baseGenerateCompletionURL,
		bytes.NewReader(payload),
	)
	if err != nil {
		return domain.ChatResponse{}, fmt.Errorf("required initialization failed: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+p.secretKey)

	response, err := p.streamClient.Do(req)
	if err != nil {
		return domain.ChatResponse{}, fmt.Errorf("failed to do request: %w", err)
	}
	defer func() { _ = response.Body.Close() }()

	if err := caseStatus(response.StatusCode); err != nil {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		p.log.Warn(
			"smartapi stream request failed",
			slog.Int("status", response.StatusCode),
			slog.String("body", truncate(string(body), 512)),
		)

		return domain.ChatResponse{}, err
	}

	result := domain.ChatResponse{
		Model:     request.Model,
		CreatedAt: time.Now().UTC(),
	}

	var content strings.Builder

	scanner := bufio.NewScanner(response.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), maxSSELineSize)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}

		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" {
			continue
		}
		if data == "[DONE]" {
			break
		}

		var chunk ChatStreamResponseDto
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return domain.ChatResponse{}, fmt.Errorf("failed to unmarshal stream chunk: %w", err)
		}

		if chunk.ID != "" {
			result.ThreadID = chunk.ID
		}
		if chunk.Model != "" {
			result.Model = domain.ChatModel(chunk.Model)
		}
		if chunk.Created != 0 {
			result.CreatedAt = time.Unix(chunk.Created, 0).UTC()
		}
		if chunk.Usage != nil {
			result.Usage = domain.Usage{
				InputTokens:  chunk.Usage.PromptTokens,
				OutputTokens: chunk.Usage.CompletionTokens,
				TotalTokens:  chunk.Usage.TotalTokens,
			}
		}

		if len(chunk.Choices) == 0 {
			continue
		}

		choice := chunk.Choices[0]
		if choice.FinishReason != nil && *choice.FinishReason != "" {
			result.FinishReason = domain.FinishReason(*choice.FinishReason)
		}
		if choice.Delta.Content == "" {
			continue
		}

		content.WriteString(choice.Delta.Content)
		if onDelta != nil {
			if err := onDelta(choice.Delta.Content); err != nil {
				return domain.ChatResponse{}, err
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return domain.ChatResponse{}, fmt.Errorf("read stream error: %w", err)
	}

	result.Content = content.String()

	return result, nil
}
