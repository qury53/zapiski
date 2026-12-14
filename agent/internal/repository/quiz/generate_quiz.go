package quiz

import (
	"context"
	"fmt"

	"github.com/qury53/GC_learn/agent/internal/core/domain"
)

func (r *QuizRepository) GenerateQuiz(ctx context.Context, quiz domain.Quiz) (domain.Quiz, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Quiz{}, fmt.Errorf("generate quiz repository: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	row := tx.QueryRow(
		ctx, `INSERT INTO zapiski.quizzes (user_id, note_id, document_id, source, status, title, difficulty, question_count)
	        VALUES ($1, $2, $3, $4::zapiski.quiz_source, $5::zapiski.quiz_status, $6, $7, $8)
	        RETURNING id, version, user_id, note_id, document_id, source, status, title,difficulty, question_count`,
		quiz.UserId, quiz.NoteId, quiz.DocumentId, sourceToModel(quiz.Source), quiz.Status.String(), quiz.Title, quiz.Difficulty, quiz.QuestionCount,
	)

	var quizDomain domain.Quiz // пустой экземпляр

	if err := row.Scan(
		&quizDomain.Id,
		&quizDomain.Version,
		&quizDomain.UserId,
		&quizDomain.NoteId,
		&quizDomain.DocumentId,
		&quizDomain.Source,
		&quizDomain.Status,
		&quizDomain.Title,
		&quizDomain.Difficulty,
		&quizDomain.QuestionCount,
	); err != nil {
		return domain.Quiz{}, fmt.Errorf("generate quiz repository: scan error: %w", err)
	} // все парсим в этот экземпляр, кроме вопросов и вариантов ответов

	quizDomain.Questions = quiz.Questions // здесь происходит замена структр вопросов, вместе с содержимым

	for i := range quizDomain.Questions { // проходимся по кол-ву вопросов
		var questionID int64

		row = tx.QueryRow(ctx, `
        INSERT INTO zapiski.questions
            (quiz_id, position, type, quest, points)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING question_id
    `, quizDomain.Id,
			quizDomain.Questions[i].Position,
			quizDomain.Questions[i].Type,
			quizDomain.Questions[i].Quest,
			quizDomain.Questions[i].Points,
		) // вставляем вопросы в таблицу, возвращаем айди его

		if err := row.Scan(&questionID); err != nil {
			return domain.Quiz{}, err
		}

		quizDomain.Questions[i].Id = questionID // присваиваем структуре айдишник из вопроса в бд

		for j := range quizDomain.Questions[i].Options { // проходимся по кол-ву вариантов ответов в вопросах
			var optionID int64

			row = tx.QueryRow(ctx, `
            INSERT INTO zapiski.options
                (question_id, position, answer, is_correct)
            VALUES ($1, $2, $3, $4)
            RETURNING option_id
        `, questionID, quizDomain.Questions[i].Options[j].Position, quizDomain.Questions[i].Options[j].Answer, quizDomain.Questions[i].Options[j].IsCorrect)

			if err := row.Scan(&optionID); err != nil {
				return domain.Quiz{}, err
			}

			quizDomain.Questions[i].Options[j].Id = optionID
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Quiz{}, fmt.Errorf("generate quiz repository: commit: %w", err)
	}

	return quizDomain, nil
}
