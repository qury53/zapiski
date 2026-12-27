import { useEffect, useMemo, useState } from 'react';
import {
  Bell,
  CheckCircle2,
  Circle,
  Pencil,
  Plus,
  Search,
  Send,
  Target,
  Trash2,
} from 'lucide-react';
import Badge from '../components/Badge.jsx';
import EmptyState from '../components/EmptyState.jsx';
import Modal from '../components/Modal.jsx';
import { useApp } from '../context/AppContext.jsx';
import { cn, formatDateTime, formatRelative, plural } from '../utils/format.js';

const filters = [
  { id: 'all', label: 'Все' },
  { id: 'active', label: 'Активные' },
  { id: 'completed', label: 'Выполненные' },
  { id: 'reminders', label: 'С напоминанием' },
];

export default function GoalsPage() {
  const { goals, updateGoal, deleteGoal } = useApp();
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState('all');
  const [editor, setEditor] = useState(null);

  const activeCount = goals.filter((goal) => !goal.completed).length;
  const completedCount = goals.length - activeCount;
  const reminderCount = goals.filter((goal) => goal.reminder && !goal.completed).length;

  const filteredGoals = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    const list = goals.filter((goal) => {
      const matchesFilter =
        filter === 'all' ||
        (filter === 'active' && !goal.completed) ||
        (filter === 'completed' && goal.completed) ||
        (filter === 'reminders' && goal.reminder);
      const matchesQuery =
        !normalized ||
        `${goal.title} ${goal.description}`.toLowerCase().includes(normalized);
      return matchesFilter && matchesQuery;
    });

    return [...list].sort((left, right) => {
      if (left.completed !== right.completed) return left.completed ? 1 : -1;
      if (left.reminder !== right.reminder) return left.reminder ? -1 : 1;
      if (left.reminder && right.reminder && left.remindAt && right.remindAt) {
        return new Date(left.remindAt) - new Date(right.remindAt);
      }
      return new Date(right.updatedAt || 0) - new Date(left.updatedAt || 0);
    });
  }, [filter, goals, query]);

  const handleToggle = async (goal) => {
    const nextCompleted = !goal.completed;
    await updateGoal(
      goal.id,
      { completed: nextCompleted },
      nextCompleted ? 'Цель выполнена' : 'Цель возвращена в работу',
    );
  };

  const handleDelete = (goal) => {
    if (window.confirm(`Удалить цель «${goal.title}»?`)) {
      deleteGoal(goal.id);
    }
  };

  const filterCount = (id) => {
    if (id === 'active') return activeCount;
    if (id === 'completed') return completedCount;
    if (id === 'reminders') return goals.filter((goal) => goal.reminder).length;
    return goals.length;
  };

  return (
    <div className="stack-lg">
      <div className="page-heading">
        <div>
          <span className="section-label">Планирование</span>
          <h2>Ваши цели</h2>
          <p>
            Ставьте цели, отмечайте прогресс и добавляйте напоминания — они
            приходят в Telegram в назначенное время.
          </p>
        </div>
        <button
          className="btn btn-primary"
          onClick={() => setEditor({ mode: 'create', goal: null })}
        >
          <Plus size={17} />
          Новая цель
        </button>
      </div>

      <TelegramRemindersCard />

      <div className="mini-stat-grid four">
        <div className="mini-stat card">
          <span className="mini-stat-icon tone-accent">
            <Target size={18} />
          </span>
          <div>
            <strong>{goals.length}</strong>
            <span>{plural(goals.length, ['цель', 'цели', 'целей'])} всего</span>
          </div>
        </div>
        <div className="mini-stat card">
          <span className="mini-stat-icon tone-purple">
            <Circle size={18} />
          </span>
          <div>
            <strong>{activeCount}</strong>
            <span>в работе</span>
          </div>
        </div>
        <div className="mini-stat card">
          <span className="mini-stat-icon tone-green">
            <CheckCircle2 size={18} />
          </span>
          <div>
            <strong>{completedCount}</strong>
            <span>{plural(completedCount, ['выполнена', 'выполнены', 'выполнено'])}</span>
          </div>
        </div>
        <div className="mini-stat card">
          <span className="mini-stat-icon tone-yellow">
            <Bell size={18} />
          </span>
          <div>
            <strong>{reminderCount}</strong>
            <span>с напоминанием</span>
          </div>
        </div>
      </div>

      <div className="toolbar">
        <label className="search-field">
          <Search size={17} />
          <input
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Найти цель по названию или описанию"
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
              <span className="segmented-count">{filterCount(item.id)}</span>
            </button>
          ))}
        </div>
      </div>

      {filteredGoals.length > 0 ? (
        <div className="notes-grid">
          {filteredGoals.map((goal) => (
            <GoalCard
              key={goal.id}
              goal={goal}
              onToggle={() => handleToggle(goal)}
              onEdit={() => setEditor({ mode: 'edit', goal })}
              onDelete={() => handleDelete(goal)}
            />
          ))}
        </div>
      ) : (
        <div className="card">
          <EmptyState
            icon={goals.length > 0 ? Search : Target}
            title={goals.length > 0 ? 'Ничего не найдено' : 'Целей пока нет'}
            description={
              goals.length > 0
                ? 'Попробуйте изменить фильтр или поисковый запрос.'
                : 'Создайте первую цель — можно сразу поставить напоминание в Telegram.'
            }
            action={
              goals.length > 0 ? (
                <button
                  className="btn btn-secondary"
                  onClick={() => {
                    setQuery('');
                    setFilter('all');
                  }}
                >
                  Сбросить фильтры
                </button>
              ) : (
                <button
                  className="btn btn-primary"
                  onClick={() => setEditor({ mode: 'create', goal: null })}
                >
                  <Plus size={17} />
                  Создать цель
                </button>
              )
            }
          />
        </div>
      )}

      {editor && (
        <GoalEditorModal
          key={`${editor.mode}-${editor.goal?.id || 'new'}`}
          editor={editor}
          onClose={() => setEditor(null)}
        />
      )}
    </div>
  );
}

function TelegramRemindersCard() {
  const {
    telegramChatId,
    saveTelegramChatId,
    requestTelegramVerification,
    refreshTelegramChatId,
    notify,
  } = useApp();
  const [value, setValue] = useState('');
  const [busy, setBusy] = useState(false);
  const [pending, setPending] = useState(null);

  const linked = telegramChatId !== null && telegramChatId !== undefined;

  useEffect(() => {
    if (linked) {
      setPending(null);
      setValue('');
    }
  }, [linked]);

  useEffect(() => {
    if (!pending) return undefined;

    let cancelled = false;

    const checkStatus = async () => {
      const saved = await refreshTelegramChatId();
      if (!cancelled && saved) {
        setPending(null);
        notify('Telegram подтверждён и подключён к напоминаниям', 'success');
      }
    };

    const timer = setInterval(checkStatus, 3000);

    return () => {
      cancelled = true;
      clearInterval(timer);
    };
  }, [notify, pending, refreshTelegramChatId]);

  const handleSubmit = async (event) => {
    event.preventDefault();
    const raw = value.trim();
    const telegramId = Number(raw);

    if (!/^\d+$/.test(raw) || !Number.isSafeInteger(telegramId) || telegramId <= 0) {
      notify('Telegram ID должен быть положительным числом', 'warning');
      return;
    }

    setBusy(true);
    const verification = await requestTelegramVerification(telegramId);
    setBusy(false);

    if (!verification?.code) return;

    setPending({ telegramId, ...verification });
    notify('Код подтверждения готов — отправьте его боту', 'info');
  };

  const handleDisconnect = async () => {
    setBusy(true);
    await saveTelegramChatId(null);
    setBusy(false);
  };

  return (
    <section className="card goal-channel">
      <div className="goal-channel-head">
        <span className="mini-stat-icon tone-accent">
          <Send size={18} />
        </span>
        <div className="goal-channel-copy">
          <div className="goal-channel-title">
            <h3>Telegram для напоминаний</h3>
            <Badge variant={linked ? 'green' : 'yellow'} dot>
              {linked ? 'Подключён' : 'Не подключён'}
            </Badge>
          </div>
          <p>
            Укажите свой Telegram ID (его показывает, например, бот
            @userinfobot), получите код и отправьте его боту — после
            подтверждения напоминания будут приходить в Telegram.
          </p>
        </div>
      </div>

      {linked ? (
        <div className="goal-channel-form">
          <span className="goal-channel-linked">
            Telegram ID: <strong>{telegramChatId}</strong>
          </span>
          <button
            type="button"
            className="btn btn-ghost"
            onClick={handleDisconnect}
            disabled={busy}
          >
            Отключить
          </button>
        </div>
      ) : (
        <>
          <form className="goal-channel-form" onSubmit={handleSubmit}>
            <input
              className="input"
              inputMode="numeric"
              value={value}
              onChange={(event) => setValue(event.target.value)}
              placeholder="Например, 123456789"
              aria-label="Telegram ID"
            />
            <button type="submit" className="btn btn-primary" disabled={busy}>
              {busy
                ? 'Генерируем…'
                : pending
                  ? 'Получить новый код'
                  : 'Получить код'}
            </button>
          </form>

          {pending && (
            <div className="goal-channel-code">
              <div className="goal-channel-code-main">
                <span>Код для Telegram ID {pending.telegramId}</span>
                <strong>{pending.code}</strong>
              </div>
              <p>
                Отправьте код Telegram-боту: нажмите /start → «✅ Подтвердить
                аккаунт» и отправьте код.
                {pending.expiresAt
                  ? ` Код действует до ${formatDateTime(pending.expiresAt)}.`
                  : ''}
              </p>
            </div>
          )}
        </>
      )}
    </section>
  );
}

function GoalCard({ goal, onToggle, onEdit, onDelete }) {
  const reminderOverdue =
    goal.reminder &&
    goal.remindAt &&
    !goal.completed &&
    new Date(goal.remindAt).getTime() < Date.now();

  return (
    <article className={cn('note-card goal-card card', goal.completed && 'goal-card-completed')}>
      <div className="goal-card-head">
        <button
          type="button"
          className={cn('goal-check', goal.completed && 'checked')}
          onClick={onToggle}
          title={goal.completed ? 'Вернуть в работу' : 'Отметить выполненной'}
          aria-label={goal.completed ? 'Вернуть цель в работу' : 'Отметить цель выполненной'}
        >
          {goal.completed ? <CheckCircle2 size={23} /> : <Circle size={23} />}
        </button>
        <div className="goal-card-badges">
          <Badge variant={goal.completed ? 'green' : 'neutral'} dot>
            {goal.completed ? 'Выполнена' : 'Активна'}
          </Badge>
          {reminderOverdue && (
            <Badge variant="yellow" dot>
              Время вышло
            </Badge>
          )}
        </div>
      </div>

      <h3>{goal.title}</h3>
      {goal.description ? (
        <p className="note-excerpt goal-description">{goal.description}</p>
      ) : (
        <p className="note-excerpt goal-description empty">Без описания</p>
      )}

      <div className={cn('goal-reminder-row', reminderOverdue && 'overdue')}>
        <Bell size={14} />
        <span>
          {goal.reminder && goal.remindAt
            ? `Напоминание: ${formatDateTime(goal.remindAt)}`
            : 'Без напоминания'}
        </span>
      </div>

      <div className="note-card-footer">
        <span className="note-date">
          {goal.completed
            ? 'Цель выполнена'
            : `Обновлено ${formatRelative(goal.updatedAt)}`}
        </span>
        <div className="note-actions">
          <button
            className="icon-btn icon-btn-sm"
            onClick={onEdit}
            title="Редактировать"
            aria-label="Редактировать цель"
          >
            <Pencil size={15} />
          </button>
          <button
            className="icon-btn icon-btn-sm icon-btn-danger"
            onClick={onDelete}
            title="Удалить"
            aria-label="Удалить цель"
          >
            <Trash2 size={15} />
          </button>
        </div>
      </div>
    </article>
  );
}

function GoalEditorModal({ editor, onClose }) {
  const { createGoal, updateGoal, telegramChatId } = useApp();
  const goal = editor.goal;
  const isCreate = editor.mode === 'create';

  const [title, setTitle] = useState(goal?.title || '');
  const [description, setDescription] = useState(goal?.description || '');
  const [reminder, setReminder] = useState(Boolean(goal?.reminder));
  const initialRemindAt = goal?.remindAt ? toDateTimeLocal(goal.remindAt) : '';
  const [remindAt, setRemindAt] = useState(
    initialRemindAt || defaultRemindAt(),
  );
  const [busy, setBusy] = useState(false);

  const titleLength = title.trim().length;
  const descriptionLength = description.trim().length;
  const remindDate = remindAt ? new Date(remindAt) : null;
  const validRemindDate = remindDate && !Number.isNaN(remindDate.getTime());
  const reminderChanged =
    !isCreate &&
    (reminder !== Boolean(goal?.reminder) ||
      (reminder && remindAt !== initialRemindAt));
  const unchangedOverdueReminder =
    !isCreate &&
    Boolean(goal?.reminder) &&
    reminder &&
    remindAt === initialRemindAt &&
    Boolean(goal?.remindAt) &&
    new Date(goal.remindAt).getTime() <= Date.now();
  const reminderInFuture = validRemindDate && remindDate.getTime() > Date.now();
  const reminderValid =
    !reminder || (validRemindDate && (reminderInFuture || unchangedOverdueReminder));

  const canSubmit =
    titleLength >= 1 &&
    titleLength <= 100 &&
    descriptionLength <= 2500 &&
    reminderValid &&
    !busy;

  const handleReminderToggle = (event) => {
    const checked = event.target.checked;
    setReminder(checked);
    if (checked && !remindAt) setRemindAt(defaultRemindAt());
  };

  const handleSubmit = async (event) => {
    event.preventDefault();
    if (!canSubmit || busy) return;

    setBusy(true);
    const remindAtIso =
      reminder && validRemindDate ? remindDate.toISOString() : null;
    let saved;

    if (isCreate) {
      saved = await createGoal({
        title,
        description,
        reminder,
        remindAt: reminder ? remindAtIso : null,
      });
    } else {
      const changes = {
        title,
        description,
      };
      if (reminderChanged) {
        changes.reminder = reminder;
        if (reminder) changes.remindAt = remindAtIso;
      }
      saved = await updateGoal(goal.id, changes);
    }

    setBusy(false);
    if (saved) onClose();
  };

  return (
    <Modal
      open
      onClose={onClose}
      title={isCreate ? 'Новая цель' : 'Редактировать цель'}
      subtitle={
        isCreate
          ? 'Опишите желаемый результат и при необходимости добавьте напоминание.'
          : 'Изменения сохранятся сразу после нажатия кнопки.'
      }
      size="lg"
    >
      <form className="form" onSubmit={handleSubmit}>
        <label className="field">
          <span>Название</span>
          <input
            className="input"
            value={title}
            onChange={(event) => setTitle(event.target.value)}
            placeholder="Например, «Выучить 50 английских слов»"
            maxLength={100}
            autoFocus
          />
          <span className="field-hint">{titleLength} / 100 символов</span>
        </label>

        <label className="field">
          <span>Описание</span>
          <textarea
            className="textarea"
            value={description}
            onChange={(event) => setDescription(event.target.value)}
            placeholder="Необязательно: детали, критерий выполнения, заметки…"
            rows={5}
          />
          <span className="field-hint">{descriptionLength} / 2500 символов</span>
        </label>

        <div className="goal-reminder-editor">
          <label className="goal-toggle-row">
            <input
              type="checkbox"
              checked={reminder}
              onChange={handleReminderToggle}
            />
            <span>
              <strong>Напоминание в Telegram</strong>
              <small>
                Отправим сообщение с названием цели в назначенное время.
              </small>
            </span>
          </label>

          {reminder && (
            <div className="form-grid two">
              <label className="field">
                <span>Дата и время напоминания</span>
                <input
                  className="input"
                  type="datetime-local"
                  value={remindAt}
                  onChange={(event) => setRemindAt(event.target.value)}
                />
                <span className="field-hint">
                  {unchangedOverdueReminder && !reminderChanged
                    ? 'Напоминание уже наступило. Чтобы перенести — измените время.'
                    : 'Время указывается в вашем часовом поясе.'}
                </span>
              </label>

              {!telegramChatId && (
                <div className="goal-reminder-warning">
                  <Bell size={16} />
                  <span>
                    Telegram chat ID пока не указан — без него напоминание не
                    отправится. Его можно добавить на странице целей.
                  </span>
                </div>
              )}
            </div>
          )}
        </div>

        <div className="modal-actions">
          <button type="button" className="btn btn-ghost" onClick={onClose}>
            Отмена
          </button>
          <button type="submit" className="btn btn-primary" disabled={!canSubmit}>
            {busy ? 'Сохраняем…' : isCreate ? 'Создать цель' : 'Сохранить изменения'}
          </button>
        </div>
      </form>
    </Modal>
  );
}

function toDateTimeLocal(value) {
  const date = value instanceof Date ? value : new Date(value);
  if (Number.isNaN(date.getTime())) return '';
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60000);
  return local.toISOString().slice(0, 16);
}

function defaultRemindAt() {
  return toDateTimeLocal(new Date(Date.now() + 60 * 60 * 1000));
}
