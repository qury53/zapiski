import { useEffect, useMemo, useRef, useState } from 'react';
import {
  Check,
  FileText,
  NotebookPen,
  Sparkles,
  UploadCloud,
} from 'lucide-react';
import Badge from './Badge.jsx';
import Modal from './Modal.jsx';
import ModelPicker from './ModelPicker.jsx';
import { useApp } from '../context/AppContext.jsx';
import { cn, formatBytes } from '../utils/format.js';

const difficultyOptions = [
  { id: 'easy', label: 'Лёгкий', hint: 'Базовые понятия' },
  { id: 'medium', label: 'Средний', hint: 'Понимание и связи' },
  { id: 'hard', label: 'Сложный', hint: 'Анализ и детали' },
];

const typeOptions = [
  { id: 'single_choice', label: 'Один ответ', hint: 'Выбор одного варианта' },
  { id: 'multiple_choice', label: 'Несколько ответов', hint: 'Выбор нескольких вариантов' },
  { id: 'true_false', label: 'Верно / неверно', hint: 'Проверка утверждения' },
  { id: 'short_answer', label: 'Короткий ответ', hint: 'Ввод слова или формулы' },
];

export default function CreateQuizModal({ open, onClose, preset }) {
  const { notes, documents, createQuiz, uploadDocument } = useApp();
  const [sourceType, setSourceType] = useState('note');
  const [sourceId, setSourceId] = useState('');
  const [model, setModel] = useState('');
  const [difficulty, setDifficulty] = useState('medium');
  const [questionCount, setQuestionCount] = useState(5);
  const [types, setTypes] = useState([
    'single_choice',
    'multiple_choice',
    'true_false',
  ]);
  const [additions, setAdditions] = useState('');
  const [title, setTitle] = useState('');
  const [busy, setBusy] = useState(false);
  const fileRef = useRef(null);

  const readyDocuments = useMemo(
    () => documents.filter((document) => document.status === 'ready'),
    [documents],
  );
  const sources = sourceType === 'note' ? notes : readyDocuments;

  useEffect(() => {
    if (!open) return;
    const nextType = preset?.sourceType || 'note';
    const nextSources = nextType === 'note' ? notes : readyDocuments;
    const presetSourceIsValid = nextSources.some(
      (source) => source.id === preset?.sourceId,
    );

    setSourceType(nextType);
    setSourceId(presetSourceIsValid ? preset.sourceId : nextSources[0]?.id || '');
    setTitle(preset?.title || '');
    setModel('');
    setDifficulty('medium');
    setQuestionCount(5);
    setTypes(['single_choice', 'multiple_choice', 'true_false']);
    setAdditions('');
  }, [open, preset]);

  const handleSourceType = (type) => {
    const nextSources = type === 'note' ? notes : readyDocuments;
    setSourceType(type);
    setSourceId(nextSources[0]?.id || '');
  };

  const selectedSource = sources.find((source) => source.id === sourceId);

  const toggleType = (type) => {
    setTypes((current) =>
      current.includes(type)
        ? current.filter((item) => item !== type)
        : [...current, type],
    );
  };

  const handleUpload = async (event) => {
    const file = event.target.files?.[0];
    if (file) {
      const uploaded = await uploadDocument(file);
      setSourceType('document');
      if (uploaded) setSourceId(uploaded.id);
    }
    event.target.value = '';
  };

  const handleSubmit = async (event) => {
    event.preventDefault();
    if (!selectedSource || busy) return;
    setBusy(true);
    try {
      await createQuiz({
        sourceType,
        sourceId,
        difficulty,
        questionCount,
        types,
        additions,
        title,
        model,
      });
      onClose();
    } catch {
      // Error toast is shown by AppContext.
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Создать квиз"
      subtitle="Выберите материал и настройте сложность — вопросы сгенерируются автоматически."
      size="lg"
    >
      <form className="form" onSubmit={handleSubmit}>
        <div className="field">
          <span>Источник</span>
          <div className="source-type-tabs">
            <button
              type="button"
              className={cn('source-type-tab', sourceType === 'note' && 'active')}
              onClick={() => handleSourceType('note')}
            >
              <NotebookPen size={17} />
              Конспект
            </button>
            <button
              type="button"
              className={cn(
                'source-type-tab',
                sourceType === 'document' && 'active',
              )}
              onClick={() => handleSourceType('document')}
            >
              <FileText size={17} />
              Документ
            </button>
          </div>
        </div>

        {sourceType === 'note' ? (
          <div className="source-list">
            {notes.length === 0 && (
              <div className="inline-empty">
                <NotebookPen size={20} />
                <span>Сначала создайте конспект в разделе «Конспекты».</span>
              </div>
            )}
            {notes.map((note) => (
              <button
                type="button"
                key={note.id}
                className={cn('source-option', sourceId === note.id && 'active')}
                onClick={() => setSourceId(note.id)}
              >
                <span className="source-option-icon">
                  <NotebookPen size={17} />
                </span>
                <span className="source-option-main">
                  <strong>{note.title}</strong>
                  <small>
                    {note.subject} · {note.content.length} символов
                  </small>
                </span>
                <span className="source-check">
                  {sourceId === note.id && <Check size={15} />}
                </span>
              </button>
            ))}
          </div>
        ) : (
          <div className="source-list">
            {documents.length === 0 && (
              <div className="inline-empty">
                <FileText size={20} />
                <span>Загрузите PDF или текстовый документ.</span>
              </div>
            )}
            {documents.map((document) => (
              <button
                type="button"
                key={document.id}
                className={cn(
                  'source-option',
                  sourceId === document.id && 'active',
                  document.status !== 'ready' && 'disabled',
                )}
                onClick={() => document.status === 'ready' && setSourceId(document.id)}
                disabled={document.status !== 'ready'}
              >
                <span className="source-option-icon">
                  <FileText size={17} />
                </span>
                <span className="source-option-main">
                  <strong>{document.filename}</strong>
                  <small>
                    {formatBytes(document.sizeBytes)} ·{' '}
                    {document.status === 'ready'
                      ? 'готов к генерации'
                      : document.status === 'pending'
                        ? 'обрабатывается'
                        : 'ошибка обработки'}
                  </small>
                </span>
                {document.status === 'ready' ? (
                  <span className="source-check">
                    {sourceId === document.id && <Check size={15} />}
                  </span>
                ) : (
                  <Badge variant={document.status === 'pending' ? 'yellow' : 'red'}>
                    {document.status === 'pending' ? 'Обработка' : 'Ошибка'}
                  </Badge>
                )}
              </button>
            ))}
            <button
              type="button"
              className="upload-inline"
              onClick={() => fileRef.current?.click()}
            >
              <UploadCloud size={18} />
              Загрузить документ
            </button>
            <input
              ref={fileRef}
              type="file"
              accept=".pdf,.txt,.doc,.docx,application/pdf,text/plain"
              hidden
              onChange={handleUpload}
            />
          </div>
        )}

        <div className="field">
          <span>Модель генерации</span>
          <ModelPicker
            value={model}
            onChange={setModel}
            label=""
          />
          <span className="field-hint">
            Оставьте «По умолчанию», чтобы использовать модель сервера.
          </span>
        </div>

        <div className="form-grid two">
          <label className="field">
            <span>Название квиза</span>
            <input
              className="input"
              value={title}
              onChange={(event) => setTitle(event.target.value)}
              placeholder="Соберём из источника"
            />
          </label>
          <div className="field">
            <span>Количество вопросов</span>
            <div className="segmented segmented-stretch">
              {[5, 10, 15].map((count) => (
                <button
                  type="button"
                  key={count}
                  className={cn(questionCount === count && 'active')}
                  onClick={() => setQuestionCount(count)}
                >
                  {count}
                </button>
              ))}
            </div>
          </div>
        </div>

        <div className="field">
          <span>Сложность</span>
          <div className="choice-grid three">
            {difficultyOptions.map((option) => (
              <button
                type="button"
                key={option.id}
                className={cn(
                  'choice-card',
                  difficulty === option.id && 'active',
                )}
                onClick={() => setDifficulty(option.id)}
              >
                <strong>{option.label}</strong>
                <small>{option.hint}</small>
              </button>
            ))}
          </div>
        </div>

        <div className="field">
          <span>Типы вопросов</span>
          <div className="choice-grid two">
            {typeOptions.map((option) => (
              <button
                type="button"
                key={option.id}
                className={cn('choice-card', types.includes(option.id) && 'active')}
                onClick={() => toggleType(option.id)}
                aria-pressed={types.includes(option.id)}
              >
                <span className="choice-card-check">
                  {types.includes(option.id) && <Check size={13} />}
                </span>
                <strong>{option.label}</strong>
                <small>{option.hint}</small>
              </button>
            ))}
          </div>
          <span className="field-hint">
            Если ничего не выбрать, сервер подберёт типы автоматически.
          </span>
        </div>

        <label className="field">
          <span>Дополнительные пожелания</span>
          <textarea
            className="textarea"
            rows={3}
            value={additions}
            onChange={(event) => setAdditions(event.target.value)}
            placeholder="Например: больше вопросов на формулы и задачи"
          />
        </label>

        <div className="modal-actions">
          <button type="button" className="btn btn-ghost" onClick={onClose}>
            Отмена
          </button>
          <button type="submit" className="btn btn-primary" disabled={!selectedSource || busy}>
            <Sparkles size={16} />
            {busy ? 'Генерируем…' : 'Сгенерировать квиз'}
          </button>
        </div>
      </form>
    </Modal>
  );
}
