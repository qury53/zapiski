import { useEffect, useState } from 'react';
import { Send } from 'lucide-react';
import Badge from './Badge.jsx';
import { useApp } from '../context/AppContext.jsx';
import { formatDateTime } from '../utils/format.js';

export default function TelegramRemindersCard() {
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
