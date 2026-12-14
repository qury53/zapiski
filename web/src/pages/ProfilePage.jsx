import { useState } from 'react';
import {
  BadgeCheck,
  CalendarClock,
  KeyRound,
  Loader2,
  Lock,
  LogOut,
  Mail,
  Save,
  ShieldCheck,
  UserRound,
} from 'lucide-react';
import Badge from '../components/Badge.jsx';
import { useAuth } from '../context/AuthContext.jsx';
import { useApp } from '../context/AppContext.jsx';
import { formatDateTime, plural } from '../utils/format.js';

const statusMeta = {
  AUTH_STATUS_ACTIVE: { label: 'Аккаунт активен', variant: 'green' },
  AUTH_STATUS_PENDING_VERIFICATION: {
    label: 'Требуется подтверждение email',
    variant: 'yellow',
  },
  AUTH_STATUS_BLOCKED: { label: 'Аккаунт заблокирован', variant: 'red' },
};

export default function ProfilePage() {
  const { profile, logout } = useAuth();
  const { currentUser } = useApp();
  const [displayName, setDisplayName] = useState(profile?.username ?? '');
  const [email, setEmail] = useState(profile?.email ?? '');
  const [passwords, setPasswords] = useState({
    current: '',
    next: '',
    confirm: '',
  });
  const [loggingOut, setLoggingOut] = useState(false);

  const initials = (profile?.username || 'П').slice(0, 1).toUpperCase();
  const status = statusMeta[profile?.status] ?? statusMeta.AUTH_STATUS_ACTIVE;

  const updatePassword = (field) => (event) => {
    setPasswords((current) => ({ ...current, [field]: event.target.value }));
  };

  const handleLogout = async () => {
    setLoggingOut(true);

    try {
      await logout();
    } finally {
      setLoggingOut(false);
    }
  };

  return (
    <div className="stack-lg profile-page">
      <div className="page-heading">
        <div>
          <span className="section-label">Аккаунт</span>
          <h2>Профиль</h2>
          <p>
            Управляйте данными аккаунта и сессией. Редактирование имени и пароля
            появится сразу после добавления соответствующих методов в API.
          </p>
        </div>
        <div className="heading-chip">
          <ShieldCheck size={16} />
          Сессия защищена
        </div>
      </div>

      <section className="card profile-hero">
        <span
          className="avatar profile-avatar"
          style={{ background: currentUser.color }}
        >
          {initials}
        </span>

        <div className="profile-identity">
          <span className="section-label">Ваш профиль</span>
          <h3>{profile?.username || 'Пользователь'}</h3>
          <p>{profile?.email || 'Email не указан'}</p>
          <div className="profile-badges">
            <Badge variant={status.variant} dot>
              {status.label}
            </Badge>
            <Badge variant="neutral">ID {profile?.userId ?? '—'}</Badge>
          </div>
        </div>

        <div className="profile-hero-stats">
          <div>
            <span>Уровень</span>
            <strong>{currentUser.level}</strong>
          </div>
          <div>
            <span>Серия</span>
            <strong>
              {currentUser.streak}{' '}
              {plural(currentUser.streak, ['день', 'дня', 'дней'])}
            </strong>
          </div>
          <div>
            <span>Опыт</span>
            <strong>{currentUser.allPoints} XP</strong>
          </div>
        </div>

        <button
          type="button"
          className="btn btn-secondary profile-logout"
          onClick={handleLogout}
          disabled={loggingOut}
        >
          {loggingOut ? (
            <Loader2 size={17} className="spin" />
          ) : (
            <LogOut size={17} />
          )}
          Выйти
        </button>
      </section>

      <div className="profile-grid">
        <section className="card profile-section">
          <div className="panel-head">
            <div>
              <span className="section-label">Личные данные</span>
              <h3>Имя и email</h3>
            </div>
            <Badge variant="yellow">Скоро</Badge>
          </div>

          <div className="form">
            <label className="field">
              <span>Отображаемое имя</span>
              <span className="profile-input-wrap">
                <UserRound size={17} className="profile-input-icon" />
                <input
                  className="input"
                  type="text"
                  value={displayName}
                  onChange={(event) => setDisplayName(event.target.value)}
                  placeholder="Как к вам обращаться"
                />
              </span>
            </label>

            <label className="field">
              <span>Email</span>
              <span className="profile-input-wrap">
                <Mail size={17} className="profile-input-icon" />
                <input
                  className="input"
                  type="email"
                  value={email}
                  onChange={(event) => setEmail(event.target.value)}
                  placeholder="you@example.com"
                />
              </span>
            </label>

            <p className="profile-note">
              Изменение имени и email станет доступно после появления
              соответствующего метода в user/sso API.
            </p>

            <div className="profile-actions">
              <button
                type="button"
                className="btn btn-primary"
                disabled
                title="API пока не поддерживает изменение профиля"
              >
                <Save size={17} />
                Сохранить
              </button>
            </div>
          </div>
        </section>

        <section className="card profile-section">
          <div className="panel-head">
            <div>
              <span className="section-label">Безопасность</span>
              <h3>Смена пароля</h3>
            </div>
            <Badge variant="yellow">Скоро</Badge>
          </div>

          <div className="form">
            <label className="field">
              <span>Текущий пароль</span>
              <span className="profile-input-wrap">
                <Lock size={17} className="profile-input-icon" />
                <input
                  className="input"
                  type="password"
                  value={passwords.current}
                  onChange={updatePassword('current')}
                  placeholder="••••••••"
                  autoComplete="current-password"
                />
              </span>
            </label>

            <div className="form-grid two">
              <label className="field">
                <span>Новый пароль</span>
                <span className="profile-input-wrap">
                  <KeyRound size={17} className="profile-input-icon" />
                  <input
                    className="input"
                    type="password"
                    value={passwords.next}
                    onChange={updatePassword('next')}
                    placeholder="Минимум 6 символов"
                    autoComplete="new-password"
                  />
                </span>
              </label>

              <label className="field">
                <span>Повторите пароль</span>
                <span className="profile-input-wrap">
                  <KeyRound size={17} className="profile-input-icon" />
                  <input
                    className="input"
                    type="password"
                    value={passwords.confirm}
                    onChange={updatePassword('confirm')}
                    placeholder="Ещё раз"
                    autoComplete="new-password"
                  />
                </span>
              </label>
            </div>

            <p className="profile-note">
              Смена пароля станет доступна после добавления метода обновления
              учётных данных.
            </p>

            <div className="profile-actions">
              <button
                type="button"
                className="btn btn-primary"
                disabled
                title="API пока не поддерживает смену пароля"
              >
                <Save size={17} />
                Изменить пароль
              </button>
            </div>
          </div>
        </section>
      </div>

      <section className="card profile-section">
        <div className="panel-head">
          <div>
            <span className="section-label">Сессия</span>
            <h3>Данные входа</h3>
          </div>
          <BadgeCheck size={20} className="panel-icon" />
        </div>

        <div className="profile-session-grid">
          <div className="profile-session-item">
            <span>User ID</span>
            <strong>{profile?.userId ?? '—'}</strong>
          </div>
          <div className="profile-session-item">
            <span>Статус</span>
            <strong>{status.label}</strong>
          </div>
          <div className="profile-session-item">
            <span>Последний вход</span>
            <strong>
              {profile?.lastLoginAt
                ? formatDateTime(profile.lastLoginAt)
                : 'только что'}
            </strong>
          </div>
          <div className="profile-session-item">
            <span>Сессия</span>
            <strong className="profile-session-ok">
              <CalendarClock size={14} />
              восстанавливается при перезагрузке
            </strong>
          </div>
        </div>
      </section>
    </div>
  );
}
