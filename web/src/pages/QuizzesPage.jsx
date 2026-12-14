import { useEffect, useRef, useState } from 'react';
import {
  AlertTriangle,
  CheckCircle2,
  Clock,
  FileText,
  ListChecks,
  NotebookPen,
  Play,
  Plus,
  RotateCcw,
  Sparkles,
  Trash2,
  UploadCloud,
} from 'lucide-react';
import Badge from '../components/Badge.jsx';
import CreateQuizModal from '../components/CreateQuizModal.jsx';
import EmptyState from '../components/EmptyState.jsx';
import QuizRunner from '../components/QuizRunner.jsx';
import { useApp } from '../context/AppContext.jsx';
import { cn, formatBytes, formatRelative, plural } from '../utils/format.js';

const difficultyLabels = {
  easy: 'Лёгкий',
  medium: 'Средний',
  hard: 'Сложный',
};

const difficultyVariants = {
  easy: 'green',
  medium: 'yellow',
  hard: 'red',
};

const filters = [
  { id: 'all', label: 'Все' },
  { id: 'ready', label: 'Готовые' },
  { id: 'pending', label: 'Генерируются' },
  { id: 'failed', label: 'Ошибки' },
];

export default function QuizzesPage() {
  const {
    quizzes,
    documents,
    quizPreset,
    clearQuizPreset,
    deleteQuiz,
    startQuizFromDocument,
    uploadDocument,
    deleteDocument,
    stats,
  } = useApp();

  const [filter, setFilter] = useState('all');
  const [createOpen, setCreateOpen] = useState(false);
  const [preset, setPreset] = useState(null);
  const [runnerQuiz, setRunnerQuiz] = useState(null);
  const fileRef = useRef(null);

  useEffect(() => {
    if (!quizPreset) return;
    setPreset(quizPreset);
    setCreateOpen(true);
    clearQuizPreset();
  }, [clearQuizPreset, quizPreset]);

  const filteredQuizzes = quizzes.filter(
    (quiz) => filter === 'all' || quiz.status === filter,
  );

  const closeCreate = () => {
    setCreateOpen(false);
    setPreset(null);
  };

  const retryQuiz = (quiz) => {
    setPreset({
      sourceType: quiz.source,
      sourceId: quiz.sourceId,
      title: quiz.title,
    });
    setCreateOpen(true);
  };

  const handleFiles = (files) => {
    const file = files?.[0];
    if (file) uploadDocument(file);
  };

  return (
    <div className="stack-lg">
      <div className="page-heading">
        <div>
          <span className="section-label">Практика</span>
          <h2>Проверяйте знания</h2>
          <p>
            Генерируйте квизы из конспектов или загруженных документов и
            смотрите разбор ошибок после сдачи.
          </p>
        </div>
        <button
          className="btn btn-primary"
          onClick={() => {
            setPreset(null);
            setCreateOpen(true);
          }}
        >
          <Plus size={17} />
          Создать квиз
        </button>
      </div>

      <div className="mini-stat-grid four">
        <div className="mini-stat card">
          <span className="mini-stat-icon tone-green">
            <CheckCircle2 size={18} />
          </span>
          <div>
            <strong>{stats.readyQuizzes}</strong>
            <span>готовых квизов</span>
          </div>
        </div>
        <div className="mini-stat card">
          <span className="mini-stat-icon tone-yellow">
            <Clock size={18} />
          </span>
          <div>
            <strong>{stats.pendingQuizzes}</strong>
            <span>в генерации</span>
          </div>
        </div>
        <div className="mini-stat card">
          <span className="mini-stat-icon tone-accent">
            <Sparkles size={18} />
          </span>
          <div>
            <strong>{stats.averageScore}%</strong>
            <span>средний результат</span>
          </div>
        </div>
        <div className="mini-stat card">
          <span className="mini-stat-icon tone-purple">
            <FileText size={18} />
          </span>
          <div>
            <strong>{documents.length}</strong>
            <span>{plural(documents.length, ['материал', 'материала', 'материалов'])}</span>
          </div>
        </div>
      </div>

      <div className="quiz-layout">
        <div className="quiz-main">
          <div className="toolbar toolbar-between">
            <div className="segmented">
              {filters.map((item) => (
                <button
                  key={item.id}
                  className={cn(filter === item.id && 'active')}
                  onClick={() => setFilter(item.id)}
                >
                  {item.label}
                  <span className="segmented-count">
                    {item.id === 'all'
                      ? quizzes.length
                      : quizzes.filter((quiz) => quiz.status === item.id).length}
                  </span>
                </button>
              ))}
            </div>
            <span className="toolbar-note">
              {filteredQuizzes.length} из {quizzes.length}
            </span>
          </div>

          {filteredQuizzes.length > 0 ? (
            <div className="quiz-list">
              {filteredQuizzes.map((quiz) => (
                <QuizCard
                  key={quiz.id}
                  quiz={quiz}
                  onRun={() => setRunnerQuiz(quiz)}
                  onRetry={() => retryQuiz(quiz)}
                  onDelete={() => {
                    if (window.confirm(`Удалить квиз «${quiz.title}»?`)) {
                      deleteQuiz(quiz.id);
                    }
                  }}
                />
              ))}
            </div>
          ) : (
            <div className="card">
              <EmptyState
                icon={ListChecks}
                title="В этой категории пусто"
                description="Создайте квиз из конспекта или документа — вопросы появятся через пару секунд."
                action={
                  <button
                    className="btn btn-primary"
                    onClick={() => {
                      setPreset(null);
                      setCreateOpen(true);
                    }}
                  >
                    <Plus size={17} />
                    Создать квиз
                  </button>
                }
              />
            </div>
          )}
        </div>

        <aside className="quiz-aside">
          <section className="card document-panel">
            <div className="panel-head">
              <div>
                <span className="section-label">Материалы</span>
                <h3>Документы</h3>
              </div>
              <button
                className="icon-btn icon-btn-sm"
                onClick={() => fileRef.current?.click()}
                title="Загрузить документ"
                aria-label="Загрузить документ"
              >
                <UploadCloud size={16} />
              </button>
            </div>

            <div
              className="dropzone"
              onClick={() => fileRef.current?.click()}
              onDragOver={(event) => event.preventDefault()}
              onDrop={(event) => {
                event.preventDefault();
                handleFiles(event.dataTransfer.files);
              }}
              role="button"
              tabIndex={0}
              onKeyDown={(event) => {
                if (event.key === 'Enter' || event.key === ' ') {
                  fileRef.current?.click();
                }
              }}
            >
              <UploadCloud size={20} />
              <strong>Загрузить PDF или текст</strong>
              <span>Перетащите файл сюда или нажмите</span>
            </div>
            <input
              ref={fileRef}
              type="file"
              accept=".pdf,.txt,.doc,.docx,application/pdf,text/plain"
              hidden
              onChange={(event) => {
                handleFiles(event.target.files);
                event.target.value = '';
              }}
            />

            <div className="document-list">
              {documents.map((document) => (
                <div className="document-item" key={document.id}>
                  <span className="document-icon">
                    <FileText size={16} />
                  </span>
                  <div className="document-main">
                    <strong title={document.filename}>{document.filename}</strong>
                    <span>
                      {formatBytes(document.sizeBytes)} ·{' '}
                      {formatRelative(document.createdAt)}
                    </span>
                  </div>
                  {document.status === 'ready' ? (
                    <button
                      className="icon-btn icon-btn-sm"
                      onClick={() => startQuizFromDocument(document)}
                      title="Создать квиз"
                      aria-label="Создать квиз по документу"
                    >
                      <ListChecks size={15} />
                    </button>
                  ) : (
                    <Badge
                      variant={document.status === 'pending' ? 'yellow' : 'red'}
                    >
                      {document.status === 'pending' ? '…' : '!'}
                    </Badge>
                  )}
                  <button
                    className="icon-btn icon-btn-sm icon-btn-danger"
                    onClick={() => deleteDocument(document.id)}
                    title="Удалить документ"
                    aria-label="Удалить документ"
                  >
                    <Trash2 size={14} />
                  </button>
                </div>
              ))}
              {documents.length === 0 && (
                <div className="document-empty">Пока нет загруженных файлов</div>
              )}
            </div>
          </section>

          <section className="card tip-card">
            <span className="tip-icon">
              <Sparkles size={18} />
            </span>
            <h3>Как это работает</h3>
            <ol>
              <li>Выберите конспект или загрузите документ.</li>
              <li>Настройте сложность и типы вопросов.</li>
              <li>Пройдите квиз и разберите ошибки.</li>
            </ol>
          </section>
        </aside>
      </div>

      <CreateQuizModal
        open={createOpen}
        onClose={closeCreate}
        preset={preset}
      />

      {runnerQuiz && (
        <QuizRunner quiz={runnerQuiz} onClose={() => setRunnerQuiz(null)} />
      )}
    </div>
  );
}

function QuizCard({ quiz, onRun, onRetry, onDelete }) {
  const SourceIcon = quiz.source === 'note' ? NotebookPen : FileText;
  const isPending = quiz.status === 'pending';
  const isFailed = quiz.status === 'failed';

  return (
    <article className={cn('quiz-card card', `quiz-status-${quiz.status}`)}>
      <div className="quiz-card-top">
        <span className="quiz-source">
          <SourceIcon size={15} />
          <span>{quiz.sourceTitle}</span>
        </span>
        <div className="quiz-card-badges">
          <Badge variant={difficultyVariants[quiz.difficulty] || 'neutral'}>
            {difficultyLabels[quiz.difficulty] || 'Средний'}
          </Badge>
          {quiz.status === 'ready' && <Badge variant="green" dot>Готов</Badge>}
          {isPending && <Badge variant="yellow" dot>Генерируется</Badge>}
          {isFailed && <Badge variant="red" dot>Ошибка</Badge>}
        </div>
      </div>

      <h3>{quiz.title}</h3>
      <div className="quiz-card-meta">
        <span>
          <ListChecks size={14} />
          {quiz.questionCount}{' '}
          {plural(quiz.questionCount, ['вопрос', 'вопроса', 'вопросов'])}
        </span>
        <span>
          <Clock size={14} />
          {formatRelative(quiz.createdAt)}
        </span>
        {quiz.attemptsCount > 0 && (
          <span>
            <RotateCcw size={14} />
            {quiz.attemptsCount}{' '}
            {plural(quiz.attemptsCount, ['попытка', 'попытки', 'попыток'])}
          </span>
        )}
      </div>

      {isFailed && quiz.error && (
        <div className="quiz-error">
          <AlertTriangle size={16} />
          <span>{quiz.error}</span>
        </div>
      )}

      {!isFailed && (
        <div className="quiz-score">
          <div className="quiz-score-row">
            <span>Лучший результат</span>
            <strong>
              {quiz.bestScore === null || quiz.bestScore === undefined
                ? 'Ещё не пройден'
                : `${quiz.bestScore}%`}
            </strong>
          </div>
          <div className="progress">
            <span style={{ width: `${quiz.bestScore || 0}%` }} />
          </div>
        </div>
      )}

      <div className="quiz-card-actions">
        {quiz.status === 'ready' && (
          <button className="btn btn-primary btn-sm" onClick={onRun}>
            <Play size={15} />
            {quiz.attemptsCount > 0 ? 'Пройти ещё раз' : 'Пройти квиз'}
          </button>
        )}
        {isPending && (
          <button className="btn btn-secondary btn-sm" disabled>
            <span className="spinner" />
            Собираем вопросы
          </button>
        )}
        {isFailed && (
          <button className="btn btn-secondary btn-sm" onClick={onRetry}>
            <RotateCcw size={15} />
            Попробовать снова
          </button>
        )}
        <button
          className="icon-btn icon-btn-sm icon-btn-danger quiz-delete"
          onClick={onDelete}
          title="Удалить квиз"
          aria-label="Удалить квиз"
        >
          <Trash2 size={15} />
        </button>
      </div>
    </article>
  );
}
