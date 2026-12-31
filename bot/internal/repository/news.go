package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/qury53/GC_learn/bot/internal/core/domain"
)

const newsColumns = `
	id,
	title,
	description,
	created_at
`

type NewsModel struct {
	ID          int64
	Title       string
	Description string
	CreatedAt   time.Time
}

func ToDomain(model NewsModel) domain.News {
	return domain.News{
		ID:          model.ID,
		Title:       model.Title,
		Description: model.Description,
		CreatedAt:   model.CreatedAt,
	}
}

func scanNews(row pgx.Row) (NewsModel, error) {
	var model NewsModel
	if err := row.Scan(
		&model.ID,
		&model.Title,
		&model.Description,
		&model.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return NewsModel{}, fmt.Errorf("news not found: %w", err)
		}

		return NewsModel{}, fmt.Errorf("create news error: %w", err)
	}

	return model, nil
}

// GetNews возвращает все новости, опционально ограниченные периодом
// [from, to]. Если from или to равны nil, соответствующая граница не
// применяется.
func (r *TelegramRepository) GetNews(
	ctx context.Context,
	from *time.Time,
	to *time.Time,
) ([]domain.News, error) {
	const query = `
	SELECT ` + newsColumns + `
	FROM zapiski.news
	WHERE ($1::timestamptz IS NULL OR created_at >= $1)
		AND ($2::timestamptz IS NULL OR created_at <= $2)
	ORDER BY created_at DESC, id DESC`

	rows, err := r.pool.Query(ctx, query, from, to)
	if err != nil {
		return nil, fmt.Errorf("get news error: %w", err)
	}
	defer rows.Close()

	news := make([]domain.News, 0)
	for rows.Next() {
		model, err := scanNews(rows)
		if err != nil {
			return nil, err
		}

		news = append(news, ToDomain(model))
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get news rows error: %w", err)
	}

	return news, nil
}

func (r *TelegramRepository) CreateNews(
	ctx context.Context,
	news domain.News,
) (domain.News, error) {
	const query = `
	INSERT INTO zapiski.news (title, description)
	VALUES ($1, $2)
	RETURNING ` + newsColumns

	row := r.pool.QueryRow(ctx, query, news.Title, news.Description)
	model, err := scanNews(row)
	if err != nil {
		return domain.News{}, err
	}

	return ToDomain(model), nil
}

func (r *TelegramRepository) GetLatest(
	ctx context.Context,
) (domain.News, error) {
	const query = `
	SELECT ` + newsColumns + `
	FROM zapiski.news
	ORDER BY created_at DESC
	LIMIT 1;
	`

	row := r.pool.QueryRow(ctx, query)
	model, err := scanNews(row)
	if err != nil {
		return domain.News{}, err
	}

	return ToDomain(model), nil
}
