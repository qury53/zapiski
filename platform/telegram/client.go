package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
)

type Client struct {
	token   string
	baseURL string
	http    *http.Client
}

type sendMessageRequest struct {
	ChatID int64  `json:"chat_id"`
	Text   string `json:"text"`
}

type sendMessageResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
	Parameters  *struct {
		RetryAfter int `json:"retry_after"`
	} `json:"parameters"`
}

func NewClient(config *Config) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if config.APIIP != "" {
		apiIP := config.APIIP
		dialer := &net.Dialer{Timeout: config.Timeout}
		transport.DialContext = func(
			ctx context.Context,
			network string,
			address string,
		) (net.Conn, error) {
			_, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, fmt.Errorf("parse telegram api address: %w", err)
			}

			return dialer.DialContext(
				ctx,
				network,
				net.JoinHostPort(apiIP, port),
			)
		}
	}

	return &Client{
		token:   config.BotToken,
		baseURL: strings.TrimRight(config.APIBase, "/"),
		http: &http.Client{
			Timeout:   config.Timeout,
			Transport: transport,
		},
	}
}

func (c *Client) SendMessage(
	ctx context.Context,
	chatID int64,
	text string,
) error {
	if c.token == "" {
		return fmt.Errorf("telegram bot token is empty")
	}

	if chatID <= 0 {
		return fmt.Errorf("telegram chat id has to be positive")
	}

	body, err := json.Marshal(sendMessageRequest{
		ChatID: chatID,
		Text:   text,
	})
	if err != nil {
		return fmt.Errorf("marshal telegram message: %w", err)
	}

	url := fmt.Sprintf("%s/bot%s/sendMessage", c.baseURL, c.token)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("create telegram request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("telegram request failed: %s", c.hideToken(err.Error()))
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return fmt.Errorf("read telegram response: %w", err)
	}

	var result sendMessageResponse
	if err := json.Unmarshal(raw, &result); err != nil {
		return fmt.Errorf("decode telegram response: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices || !result.OK {
		if result.Parameters != nil && result.Parameters.RetryAfter > 0 {
			return fmt.Errorf(
				"telegram send message: status %d, retry after %ds: %s",
				resp.StatusCode,
				result.Parameters.RetryAfter,
				result.Description,
			)
		}

		return fmt.Errorf(
			"telegram send message: status %d: %s",
			resp.StatusCode,
			result.Description,
		)
	}

	return nil
}

func (c *Client) hideToken(message string) string {
	if c.token == "" {
		return message
	}

	return strings.ReplaceAll(message, c.token, "***")
}
