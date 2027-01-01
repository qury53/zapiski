import { useMemo, useState } from 'react';
import {
  BookOpen,
  Eye,
  ListChecks,
  MessageSquare,
  NotebookPen,
  Pencil,
  Plus,
  Search,
  Sparkles,
  Trash2,
} from 'lucide-react';
import Badge from '../components/Badge.jsx';
import EmptyState from '../components/EmptyState.jsx';
import Markdown from '../components/Markdown.jsx';
import Modal from '../components/Modal.jsx';
import { useApp } from '../context/AppContext.jsx';
import { cn, formatDateTime, formatRelative, plural } from '../utils/format.js';

const filters = [
  { id: 'all', label: 'Все' },
  { id: 'manual', label: 'Вручную' },
  { id: 'message', label: 'Из чата' },
];

export default function NotesPage() {
  const { notes, startQuizFromNote, deleteNote } = useApp();
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState('all');
  const [editor, setEditor] = useState(null);
  const [viewer, setViewer] = useState(null);

  const filteredNotes = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    return notes.filter((note) => {
      const matchesFilter = filter === 'all' || note.source === filter;
      const matchesQuery =
        !normalized ||
        `${note.title} ${note.content} ${note.subject}`
          .toLowerCase()
          .includes(normalized);
      return matchesFilter && matchesQuery;
    });
  }, [filter, notes, query]);

  const notesFromChat = notes.filter((note) => note.source === 'message').length;
  const subjects = new Set(notes.map((note) => note.subject)).size;

  const handleDelete = (note) => {
    if (window.confirm(`Удалить конспект «${note.title}»?`)) {
      deleteNote(note.id);
    }
  };

  return (
    <div className="stack-lg">
      <div className="page-heading">
        <div>
          <span className="section-label">База знаний</span>
          <h2>Ваши конспекты</h2>
          <p>
            Сохраняйте ответы ассистента и собственные заметки — из любого
            конспекта можно собрать квиз.
          </p>
        </div>
        <button
          className="btn btn-primary"
          onClick={() => setEditor({ mode: 'create', note: null })}
        >
          <Plus size={17} />
          Новый конспект
        </button>
      </div>

      <div className="mini-stat-grid">
        <div className="mini-stat card">
          <span className="mini-stat-icon tone-accent">
            <NotebookPen size={18} />
          </span>
          <div>
            <strong>{notes.length}</strong>
            <span>всего конспектов</span>
          </div>
        </div>
        <div className="mini-stat card">
          <span className="mini-stat-icon tone-purple">
            <MessageSquare size={18} />
          </span>
          <div>
            <strong>{notesFromChat}</strong>
            <span>сохранено из чата</span>
          </div>
        </div>
        <div className="mini-stat card">
          <span className="mini-stat-icon tone-green">
            <BookOpen size={18} />
          </span>
          <div>
            <strong>{subjects}</strong>
            <span>{plural(subjects, ['предмет', 'предмета', 'предметов'])} в базе</span>
          </div>
        </div>
      </div>

      <div className="toolbar">
        <label className="search-field">
          <Search size={17} />
          <input
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Найти конспект по названию или тексту"
          />
        </label>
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
                  ? notes.length
                  : notes.filter((note) => note.source === item.id).length}
              </span>
            </button>
          ))}
        </div>
      </div>

      {filteredNotes.length > 0 ? (
        <div className="notes-grid">
          {filteredNotes.map((note) => (
            <article className="note-card card" key={note.id}>
              <button
                type="button"
                className="note-card-preview"
                onClick={() => setViewer(note)}
                aria-label={`Открыть конспект «${note.title}»`}
              >
                <span className="note-card-top">
                  <Badge
                    variant={note.source === 'message' ? 'accent' : 'neutral'}
                    dot
                  >
                    {note.source === 'message' ? 'Из чата' : 'Вручную'}
                  </Badge>
                  <span className="note-date">
                    {formatRelative(note.updatedAt)}
                  </span>
                </span>

                <span className="note-card-title">{note.title}</span>
                <span className="note-excerpt">{note.content}</span>
                <span className="note-card-read">
                  <Eye size={13} />
                  Читать полностью
                </span>
              </button>

              <div className="note-card-footer">
                <span className="subject-tag">{note.subject}</span>
                <div className="note-actions">
                  <button
                    className="icon-btn icon-btn-sm"
                    onClick={() => setViewer(note)}
                    title="Просмотреть"
                    aria-label="Просмотреть конспект"
                  >
                    <Eye size={15} />
                  </button>
                  <button
                    className="icon-btn icon-btn-sm"
                    onClick={() => setEditor({ mode: 'edit', note })}
                    title="Редактировать"
                    aria-label="Редактировать конспект"
                  >
                    <Pencil size={15} />
                  </button>
                  <button
                    className="icon-btn icon-btn-sm"
                    onClick={() => startQuizFromNote(note)}
                    title="Создать квиз"
                    aria-label="Создать квиз по конспекту"
                  >
                    <ListChecks size={15} />
                  </button>
                  <button
                    className="icon-btn icon-btn-sm icon-btn-danger"
                    onClick={() => handleDelete(note)}
                    title="Удалить"
                    aria-label="Удалить конспект"
                  >
                    <Trash2 size={15} />
                  </button>
                </div>
              </div>
            </article>
          ))}
        </div>
      ) : (
        <div className="card">
          <EmptyState
            icon={Sparkles}
            title="Конспектов пока нет"
            description="Создайте первый конспект вручную или сохраните ответ ассистента из чата."
            action={
              <button
                className="btn btn-primary"
                onClick={() => setEditor({ mode: 'create', note: null })}
              >
                <Plus size={17} />
                Создать конспект
              </button>
            }
          />
        </div>
      )}

      {viewer && (
        <NoteViewModal
          note={viewer}
          onClose={() => setViewer(null)}
          onEdit={() => {
            const note = viewer;
            setViewer(null);
            setEditor({ mode: 'edit', note });
          }}
          onQuiz={() => {
            const note = viewer;
            setViewer(null);
            startQuizFromNote(note);
          }}
          onDelete={() => {
            const note = viewer;
            if (window.confirm(`Удалить конспект «${note.title}»?`)) {
              deleteNote(note.id);
              setViewer(null);
            }
          }}
        />
      )}

      {editor && (
        <NoteEditorModal
          key={`${editor.mode}-${editor.note?.id || 'new'}`}
          editor={editor}
          onClose={() => setEditor(null)}
        />
      )}
    </div>
  );
}

function NoteViewModal({ note, onClose, onEdit, onQuiz, onDelete }) {
  const isFromChat = note.source === 'message';
  const updatedAt = formatDateTime(note.updatedAt);
  const createdAt = formatDateTime(note.createdAt);

  return (
    <Modal
      open
      onClose={onClose}
      title={note.title}
      subtitle={`${isFromChat ? 'Сохранено из чата' : 'Личный конспект'} · ${note.subject}`}
      size="lg"
      className="note-view-modal"
    >
      <div className="note-view-meta">
        <Badge variant={isFromChat ? 'accent' : 'neutral'} dot>
          {isFromChat ? 'Из чата' : 'Вручную'}
        </Badge>
        <span className="subject-tag">{note.subject}</span>
        <span className="note-view-dates">
          {updatedAt && `Обновлён ${updatedAt}`}
          {createdAt && createdAt !== updatedAt && ` · создан ${createdAt}`}
        </span>
      </div>

      <div className="note-view-content">
        <Markdown>{note.content}</Markdown>
      </div>

      <div className="modal-actions note-view-actions">
        <button
          type="button"
          className="btn btn-ghost note-view-delete"
          onClick={onDelete}
        >
          <Trash2 size={16} />
          Удалить
        </button>
        <button type="button" className="btn btn-secondary" onClick={onQuiz}>
          <ListChecks size={16} />
          Создать квиз
        </button>
        <button type="button" className="btn btn-primary" onClick={onEdit}>
          <Pencil size={16} />
          Редактировать
        </button>
      </div>
    </Modal>
  );
}

function NoteEditorModal({ editor, onClose }) {
  const { createNote, updateNote } = useApp();
  const [title, setTitle] = useState(editor.note?.title || '');
  const [subject, setSubject] = useState(editor.note?.subject || '');
  const [content, setContent] = useState(editor.note?.content || '');

  const isCreate = editor.mode === 'create';
  const canSubmit = title.trim().length > 0 && content.trim().length > 0;

  const [busy, setBusy] = useState(false);

  const handleSubmit = async (event) => {
    event.preventDefault();
    if (!canSubmit || busy) return;
    setBusy(true);
    const saved = isCreate
      ? await createNote({ title, content, subject })
      : await updateNote(editor.note.id, {
          title,
          content,
          subject,
          version: editor.note.version,
        });
    setBusy(false);
    if (saved) onClose();
  };

  return (
    <Modal
      open
      onClose={onClose}
      title={isCreate ? 'Новый конспект' : 'Редактировать конспект'}
      subtitle={
        isCreate
          ? 'Запишите главное — из конспекта можно сразу собрать квиз.'
          : `Версия ${editor.note.version} · изменения сохранятся автоматически`
      }
      size="lg"
    >
      <form className="form" onSubmit={handleSubmit}>
        <div className="form-grid two">
          <label className="field">
            <span>Название</span>
            <input
              className="input"
              value={title}
              onChange={(event) => setTitle(event.target.value)}
              placeholder="Например, «Законы Ньютона»"
              autoFocus
            />
          </label>
          <label className="field">
            <span>Предмет</span>
            <input
              className="input"
              value={subject}
              onChange={(event) => setSubject(event.target.value)}
              placeholder="Физика"
              list="note-subjects"
            />
            <datalist id="note-subjects">
              <option value="Физика" />
              <option value="Математика" />
              <option value="Алгоритмы" />
              <option value="Учёба" />
            </datalist>
          </label>
        </div>

        <label className="field">
          <span>Текст конспекта</span>
          <textarea
            className="textarea textarea-lg"
            value={content}
            onChange={(event) => setContent(event.target.value)}
            placeholder="Основные определения, формулы, примеры и выводы…"
            rows={12}
          />
          <span className="field-hint">{content.length} символов</span>
        </label>

        <div className="modal-actions">
          <button type="button" className="btn btn-ghost" onClick={onClose}>
            Отмена
          </button>
          <button type="submit" className="btn btn-primary" disabled={!canSubmit || busy}>
            {busy ? 'Сохраняем…' : isCreate ? 'Создать конспект' : 'Сохранить изменения'}
          </button>
        </div>
      </form>
    </Modal>
  );
}
