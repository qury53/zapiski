package file

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/ledongthuc/pdf"
)

const (
	maxPages = 200
)

func ExtractText(
	ctx context.Context,
	file *os.File,
	size int64,
) (string, error) {
	reader, err := pdf.NewReader(file, size)
	if err != nil {
		return "", fmt.Errorf("open pdf: %w", err)
	}

	pages := reader.NumPage()
	if pages == 0 {
		return "", fmt.Errorf("pdf has no pages")
	}

	if pages > maxPages {
		return "", fmt.Errorf("too many pages, max = 200")
	}

	var text strings.Builder

	for pageNumber := 1; pageNumber <= pages; pageNumber++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		page := reader.Page(pageNumber)
		if page.V.IsNull() {
			continue
		}

		pageText, err := page.GetPlainText(nil)
		if err != nil {
			return "", fmt.Errorf("extract page %d: %w", pageNumber, err)
		}

		text.WriteString(pageText)
		text.WriteByte('\n')
	}

	result := strings.TrimSpace(text.String())
	if result == "" {
		return "", fmt.Errorf("pdf has no text layer")
	}

	return result, nil
}
