package quiz

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (r *QuizRepository) GenerateQuiz(ctx context.Context, quiz domain.Quiz) (domain.Quiz, error) {
	row := r.pool.QueryRow(
		ctx, `INSERT INTO zapiski.quizzes (user_id, note_id, document_id, source, status, title, difficulty, question_count)
	        VALUES ($1, $2, $3, $4::zapiski.quiz_source, $5::zapiski.quiz_status, $6, $7, $8)
	        RETURNING id, version, user_id, note_id, document_id, source, status, title,difficulty, question_count`,
		quiz.UserId, quiz.NoteId, quiz.DocumentId, sourceToModel(quiz.Source), quiz.Status.String(), quiz.Title, quiz.Difficulty, quiz.QuestionCount,
	)

	var quizModel QuizModel

	if err := row.Scan(
		&quizModel.ID,
		&quizModel.Version,
		&quizModel.UserID,
		&quizModel.NoteID,
		&quizModel.DocumentID,
		&quizModel.Source,
		&quizModel.Status,
		&quizModel.Title,
		&quizModel.Difficulty,
		&quizModel.QuestionCount,
	); err != nil {
		return domain.Quiz{}, fmt.Errorf("generate quiz repository: scan error: %w", err)
	}

	for i := range quiz.Questions {
		question := quiz.Questions[i]
		var questionId int64

		row = r.pool.QueryRow(ctx, `INSERT INTO zapiski.questions VALUES ($1, $2, $3, $4, $5) RETURNING question_id`, quizModel.ID, question.Position,
			question.Type, question.Quest, question.Points)
		row.Scan(&questionId)

		for j := range question.Options {
			option := question.Options[j]
			row = r.pool.QueryRow(ctx, `INSERT INTO zapiski.options VALUES ($1, $2, $3, $4)`, questionId, option.Position, option.Answer, option.IsCorrect)

		}
	}

	return modelToDomain(quizModel), nil
}

// TODO: подумать, нужно ли отсюда возвращать вообще что-то, покумекать над отдачей ответов юзеру, возможно переделать модель
