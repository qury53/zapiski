import { useEffect, useMemo, useState } from 'react';
import {
  ArrowLeft,
  ArrowRight,
  Check,
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  Clock,
  FileText,
  ListChecks,
  Sparkles,
  XCircle,
} from 'lucide-react';
import Badge from './Badge.jsx';
import Modal from './Modal.jsx';
import ProgressRing from './ProgressRing.jsx';
import { useApp } from '../context/AppContext.jsx';
import { cn, normalizeAnswer, plural } from '../utils/format.js';

const typeLabels = {
  single_choice: 'Один ответ',
  multiple_choice: 'Несколько ответов',
  true_false: 'Верно / неверно',
  short_answer: 'Короткий ответ',
};

const difficultyLabels = {
  easy: 'Лёгкий',
  medium: 'Средний',
  hard: 'Сложный',
};

function isAnswered(question, answer) {
  if (!question) return false;
  if (question.type === 'short_answer') {
    return typeof answer === 'string' && answer.trim().length > 0;
  }
  return Array.isArray(answer) && answer.length > 0;
}

function optionText(question, ids = []) {
  return question.options
    .filter((option) => ids.includes(option.id))
    .map((option) => option.text)
    .join(', ');
}

function answerText(question, answer) {
  if (!question) return '—';
  if (question.type === 'short_answer') {
    return typeof answer === 'string' && answer.trim() ? answer : '—';
  }
  return optionText(question, Array.isArray(answer) ? answer : []) || '—';
}

function correctAnswerText(question) {
  if (!question) return '—';
  if (question.type === 'short_answer') {
    return question.correctText || '—';
  }
  return optionText(question, question.correctOptionIds || []) || '—';
}

function formatDuration(seconds = 0) {
  const minutes = Math.floor(seconds / 60);
  const rest = seconds % 60;
  if (minutes === 0) return `${rest} сек`;
  return `${minutes} мин ${rest} сек`;
}

export default function QuizRunner({ quiz, onClose }) {
  const { submitQuizAttempt } = useApp();
  const [phase, setPhase] = useState('intro');
  const [index, setIndex] = useState(0);
  const [answers, setAnswers] = useState({});
  const [result, setResult] = useState(null);
  const [startedAt, setStartedAt] = useState(null);

  const questions = quiz?.questions ?? [];

  useEffect(() => {
    setPhase('intro');
    setIndex(0);
    setAnswers({});
    setResult(null);
    setStartedAt(null);
  }, [quiz?.id]);

  const totalPoints = useMemo(
    () => questions.reduce((sum, question) => sum + (question.points || 1), 0),
    [questions],
  );

  if (!quiz) return null;

  const currentQuestion = questions[index];
  const answeredCount = questions.filter((question) =>
    isAnswered(question, answers[question.id]),
  ).length;
  const progress = questions.length
    ? Math.round(((index + 1) / questions.length) * 100)
    : 0;

  const startQuiz = () => {
    setPhase('quiz');
    setIndex(0);
    setAnswers({});
    setResult(null);
    setStartedAt(Date.now());
  };

  const selectOption = (question, optionId) => {
    setAnswers((current) => {
      const existing = current[question.id];
      if (question.type === 'multiple_choice') {
        const list = Array.isArray(existing) ? existing : [];
        return {
          ...current,
          [question.id]: list.includes(optionId)
            ? list.filter((id) => id !== optionId)
            : [...list, optionId],
        };
      }
      return { ...current, [question.id]: [optionId] };
    });
  };

  const setTextAnswer = (question, value) => {
    setAnswers((current) => ({ ...current, [question.id]: value }));
  };

  const handleSubmit = () => {
    const unanswered = questions.length - answeredCount;
    if (
      unanswered > 0 &&
      !window.confirm(
        `Вы ответили на ${answeredCount} из ${questions.length} вопросов. Завершить квиз?`,
      )
    ) {
      return;
    }

    const results = questions.map((question) => {
      const answer = answers[question.id];

      if (question.type === 'short_answer') {
        const text = typeof answer === 'string' ? answer : '';
        const accepted = [
          question.correctText,
          ...(question.acceptedAnswers || []),
        ].filter(Boolean);
        const correct = accepted.some(
          (item) => normalizeAnswer(item) === normalizeAnswer(text),
        );
        return {
          questionId: question.id,
          correct,
          pointsAwarded: correct ? question.points : 0,
          selectedOptionIds: [],
          textAnswer: text,
          correctOptionIds: question.correctOptionIds || [],
          correctText: question.correctText,
          explanation: question.explanation,
        };
      }

      const selected = Array.isArray(answer) ? [...answer].sort() : [];
      const correctIds = [...(question.correctOptionIds || [])].sort();
      const correct =
        selected.length === correctIds.length &&
        selected.every((id, position) => id === correctIds[position]);

      return {
        questionId: question.id,
        correct,
        pointsAwarded: correct ? question.points : 0,
        selectedOptionIds: selected,
        textAnswer: null,
        correctOptionIds: question.correctOptionIds || [],
        correctText: null,
        explanation: question.explanation,
      };
    });

    const earnedPoints = results.reduce(
      (sum, item) => sum + item.pointsAwarded,
      0,
    );
    const maxPoints = totalPoints;
    const scorePercent = maxPoints
      ? Math.round((earnedPoints / maxPoints) * 100)
      : 0;
    const durationSec = startedAt
      ? Math.round((Date.now() - startedAt) / 1000)
      : 0;

    const attempt = submitQuizAttempt(quiz.id, {
      results,
      earnedPoints,
      maxPoints,
      scorePercent,
    });

    setResult({
      ...attempt,
      results,
      earnedPoints,
      maxPoints,
      scorePercent,
      durationSec,
    });
    setPhase('result');
  };

  const handleClose = () => {
    if (
      phase === 'quiz' &&
      answeredCount > 0 &&
      !window.confirm('Выйти из квиза? Ответы не сохранятся.')
    ) {
      return;
    }
    onClose();
  };

  return (
    <Modal
      open
      onClose={handleClose}
      title={phase === 'result' ? 'Результат квиза' : quiz.title}
      subtitle={
        phase === 'result'
          ? 'Разбор ответов и объяснения уже внутри'
          : `${questions.length} ${plural(questions.length, [
              'вопрос',
              'вопроса',
              'вопросов',
            ])} · ${difficultyLabels[quiz.difficulty] || 'Средний'}`
      }
      size="xl"
      className="quiz-modal"
    >
      {phase === 'intro' && (
        <div className="quiz-intro">
          <div className="quiz-intro-icon">
            <Sparkles size={30} />
          </div>
          <h3>{quiz.title}</h3>
          <p>
            Проверьте понимание темы. После сдачи вы увидите правильные ответы и
            объяснения к каждому вопросу.
          </p>

          <div className="quiz-intro-meta">
            <div>
              <span>Вопросов</span>
              <strong>{questions.length}</strong>
            </div>
            <div>
              <span>Максимум баллов</span>
              <strong>{totalPoints}</strong>
            </div>
            <div>
              <span>Сложность</span>
              <strong>{difficultyLabels[quiz.difficulty] || 'Средний'}</strong>
            </div>
            <div>
              <span>Лучший результат</span>
              <strong>
                {quiz.bestScore === null || quiz.bestScore === undefined
                  ? '—'
                  : `${quiz.bestScore}%`}
              </strong>
            </div>
          </div>

          <div className="quiz-intro-tip">
            <ListChecks size={17} />
            <span>
              Можно отвечать в любом порядке и возвращаться к вопросам. Вопросы
              с несколькими ответами требуют выбрать все верные варианты.
            </span>
          </div>

          <div className="modal-actions modal-actions-center">
            <button className="btn btn-primary btn-lg" onClick={startQuiz}>
              Начать квиз
              <ArrowRight size={18} />
            </button>
          </div>
        </div>
      )}

      {phase === 'quiz' && currentQuestion && (
        <div className="quiz-runner">
          <div className="quiz-progress-row">
            <div>
              <span className="section-label">Прогресс</span>
              <strong>
                Вопрос {index + 1} из {questions.length}
              </strong>
            </div>
            <span className="quiz-progress-percent">{progress}%</span>
          </div>
          <div className="progress">
            <span style={{ width: `${progress}%` }} />
          </div>

          <div className="question-card">
            <div className="question-meta">
              <Badge variant="accent">{typeLabels[currentQuestion.type]}</Badge>
              <Badge variant="neutral">
                {currentQuestion.points}{' '}
                {plural(currentQuestion.points, ['балл', 'балла', 'баллов'])}
              </Badge>
              {currentQuestion.sourcePage && (
                <span className="question-source">
                  <FileText size={13} />
                  стр. {currentQuestion.sourcePage}
                </span>
              )}
            </div>

            <h3 className="question-prompt">{currentQuestion.prompt}</h3>

            {currentQuestion.type === 'short_answer' ? (
              <label className="field">
                <span>Ваш ответ</span>
                <input
                  className="input input-lg"
                  value={answers[currentQuestion.id] || ''}
                  onChange={(event) =>
                    setTextAnswer(currentQuestion, event.target.value)
                  }
                  placeholder="Введите ответ"
                  autoFocus
                />
              </label>
            ) : (
              <div className="answer-list">
                {currentQuestion.options.map((option) => {
                  const selected = (
                    answers[currentQuestion.id] || []
                  ).includes(option.id);
                  const multiple =
                    currentQuestion.type === 'multiple_choice';
                  return (
                    <button
                      key={option.id}
                      type="button"
                      className={cn(
                        'answer-option',
                        selected && 'selected',
                        multiple && 'multi',
                      )}
                      onClick={() => selectOption(currentQuestion, option.id)}
                    >
                      <span className="answer-marker">
                        {selected && <Check size={12} />}
                      </span>
                      <span>{option.text}</span>
                    </button>
                  );
                })}
              </div>
            )}
          </div>

          <div className="question-nav">
            {questions.map((question, questionIndex) => (
              <button
                key={question.id}
                className={cn(
                  'question-dot',
                  questionIndex === index && 'current',
                  isAnswered(question, answers[question.id]) && 'answered',
                )}
                onClick={() => setIndex(questionIndex)}
                aria-label={`Вопрос ${questionIndex + 1}`}
              >
                {questionIndex + 1}
              </button>
            ))}
          </div>

          <div className="quiz-runner-actions">
            <button
              className="btn btn-ghost"
              onClick={() => setIndex((current) => Math.max(current - 1, 0))}
              disabled={index === 0}
            >
              <ChevronLeft size={17} />
              Назад
            </button>
            <span className="quiz-answered-count">
              Отвечено: {answeredCount} из {questions.length}
            </span>
            {index < questions.length - 1 ? (
              <button
                className="btn btn-primary"
                onClick={() =>
                  setIndex((current) =>
                    Math.min(current + 1, questions.length - 1),
                  )
                }
              >
                Далее
                <ChevronRight size={17} />
              </button>
            ) : (
              <button className="btn btn-primary" onClick={handleSubmit}>
                Завершить квиз
                <CheckCircle2 size={17} />
              </button>
            )}
          </div>
        </div>
      )}

      {phase === 'result' && result && (
        <div className="quiz-result">
          <div className="result-hero">
            <ProgressRing value={result.scorePercent} size={150} stroke={12}>
              <strong>{result.scorePercent}%</strong>
              <span>результат</span>
            </ProgressRing>
            <div className="result-summary">
              <span className="section-label">Квиз завершён</span>
              <h3>
                {result.scorePercent >= 90
                  ? 'Отличный результат!'
                  : result.scorePercent >= 70
                    ? 'Хорошая работа'
                    : 'Есть что повторить'}
              </h3>
              <p>
                Вы набрали {result.earnedPoints} из {result.maxPoints} баллов.
                {result.scorePercent < 70
                  ? ' Загляните в разбор ниже и попробуйте ещё раз.'
                  : ' Так держать — закрепите тему ещё одним квизом.'}
              </p>
              <div className="result-meta">
                <span>
                  <Clock size={15} />
                  {formatDuration(result.durationSec)}
                </span>
                <span>
                  <CheckCircle2 size={15} />
                  {result.results.filter((item) => item.correct).length} из{' '}
                  {result.results.length} верно
                </span>
              </div>
            </div>
          </div>

          <div className="review-list">
            {result.results.map((item, itemIndex) => {
              const question = questions.find(
                (entry) => entry.id === item.questionId,
              );
              if (!question) return null;
              const answer = answers[question.id];
              return (
                <div
                  key={item.questionId}
                  className={cn(
                    'review-item',
                    item.correct ? 'correct' : 'wrong',
                  )}
                >
                  <div className="review-head">
                    <span className="review-number">{itemIndex + 1}</span>
                    <div>
                      <Badge variant={item.correct ? 'green' : 'red'} dot>
                        {item.correct ? 'Верно' : 'Ошибка'}
                      </Badge>
                      <span className="review-points">
                        {item.pointsAwarded} / {question.points}{' '}
                        {plural(question.points, ['балл', 'балла', 'баллов'])}
                      </span>
                    </div>
                    {item.correct ? (
                      <CheckCircle2 size={20} className="review-icon correct" />
                    ) : (
                      <XCircle size={20} className="review-icon wrong" />
                    )}
                  </div>
                  <p className="review-prompt">{question.prompt}</p>
                  <div className="review-answers">
                    <span>
                      Ваш ответ: <strong>{answerText(question, answer)}</strong>
                    </span>
                    {!item.correct && (
                      <span>
                        Правильный ответ:{' '}
                        <strong>{correctAnswerText(question)}</strong>
                      </span>
                    )}
                  </div>
                  {question.explanation && (
                    <p className="review-explanation">{question.explanation}</p>
                  )}
                </div>
              );
            })}
          </div>

          <div className="modal-actions">
            <button className="btn btn-ghost" onClick={onClose}>
              <ArrowLeft size={17} />
              К списку квизов
            </button>
            <button className="btn btn-primary" onClick={startQuiz}>
              <Sparkles size={17} />
              Пройти ещё раз
            </button>
          </div>
        </div>
      )}
    </Modal>
  );
}
