package agent_service

import (
	"fmt"
	"strings"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func buildChatDocumentsPrompt(documents []domain.Document) string {
	var builder strings.Builder

	builder.WriteString(
		"Пользователь прикрепил к этому чату документы. " +
			"Используй их содержимое как основной контекст для ответов на вопросы. " +
			"Если информации в документах недостаточно, прямо скажи об этом.\n",
	)

	remaining := maxDocumentsContextChars

	for _, document := range documents {
		text := strings.TrimSpace(document.ExtractedText)
		if text == "" || remaining <= 0 {
			continue
		}

		limit := min(maxSingleDocumentContextChars, remaining)
		truncated := false
		runes := []rune(text)
		if len(runes) > limit {
			runes = runes[:limit]
			truncated = true
		}

		filename := strings.TrimSpace(document.Filename)
		if filename == "" {
			filename = fmt.Sprintf("document-%d", document.ID)
		}

		header := fmt.Sprintf("\n=== Документ: %s ===\n", filename)
		footer := "\n=== Конец документа ===\n"
		if truncated {
			footer = "\n[Текст документа обрезан из-за ограничения размера]\n" + footer
		}

		builder.WriteString(header)
		builder.WriteString(string(runes))
		builder.WriteString(footer)

		remaining -= len(runes) + len([]rune(header)) + len([]rune(footer))
	}

	return builder.String()
}
