import { useState } from 'react';
import {
  AlertCircle,
  ArrowRight,
  BrainCircuit,
  CheckCircle2,
  Eye,
  EyeOff,
  ListChecks,
  Loader2,
  Lock,
  Mail,
  Moon,
  NotebookPen,
  ShieldCheck,
  Sparkles,
  Sun,
  User,
} from 'lucide-react';
import {
  authErrorMessage,
  registerRequest,
  verifyEmailErrorMessage,
  verifyEmailRequest,
} from '../api/auth.js';
import { useAuth } from '../context/AuthContext.jsx';
import { useApp } from '../context/AppContext.jsx';
import { cn } from '../utils/format.js';

const emptyForm = {
  username: '',
  email: '',
  password: '',
  confirm: '',
};

const modeCopy = {
  login: {
    eyebrow: 'С возвращением',
    title: 'Войдите в аккаунт',
    subtitle: 'Продолжите обучение с того места, где остановились.',
  },
  register: {
    eyebrow: 'Новый аккаунт',
    title: 'Создайте профиль',
    subtitle: 'Сохраняйте конспекты, проходите квизы и следите за прогрессом.',
  },
  verify: {
    eyebrow: 'Почти готово',
    title: 'Подтвердите email',
    subtitle: 'Мы отправили код подтверждения на вашу почту.',
  },
};

function validateForm(mode, form) {
  const username = form.username.trim();
  const password = form.password;

  if (username.length < 3 || username.length > 32) {
    return 'Логин должен содержать от 3 до 32 символов.';
  }

  if (password.length < 6 || password.length > 72) {
    return 'Пароль должен содержать от 6 до 72 символов.';
  }

  if (mode === 'register') {
    const email = form.email.trim();

    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
      return 'Введите корректный email.';
    }

    if (password !== form.confirm) {
      return 'Пароли не совпадают.';
    }
  }

  return '';
}

export default function AuthPage() {
  const { login } = useAuth();
  const { theme, toggleTheme } = useApp();
  const [mode, setMode] = useState('login');
  const [form, setForm] = useState(emptyForm);
  const [code, setCode] = useState('');
  const [pendingEmail, setPendingEmail] = useState('');
  const [pendingUsername, setPendingUsername] = useState('');
  const [pendingPassword, setPendingPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');

  const copy = modeCopy[mode];

  const updateField = (field) => (event) => {
    setForm((current) => ({ ...current, [field]: event.target.value }));
  };

  const switchMode = (nextMode) => {
    setMode(nextMode);
    setError('');
    setNotice('');
    setCode('');
    setForm((current) => ({
      ...current,
      password: '',
      confirm: '',
    }));
  };

  const handleLogin = async () => {
    const validationError = validateForm('login', form);

    if (validationError) {
      setError(validationError);
      return;
    }

    setBusy(true);
    setError('');

    try {
      await login({
        username: form.username.trim(),
        password: form.password,
      });
    } catch (requestError) {
      setError(authErrorMessage(requestError));
    } finally {
      setBusy(false);
    }
  };

  const handleRegister = async () => {
    const validationError = validateForm('register', form);

    if (validationError) {
      setError(validationError);
      return;
    }

    const username = form.username.trim();
    const email = form.email.trim();

    setBusy(true);
    setError('');
    setNotice('');

    try {
      const result = await registerRequest({
        username,
        email,
        password: form.password,
      });

      if (result?.status === 'AUTH_STATUS_ACTIVE') {
        await login({ username, email, password: form.password });
        return;
      }

      setPendingEmail(email);
      setPendingUsername(username);
      setPendingPassword(form.password);
      setCode('');
      setMode('verify');
      setForm((current) => ({
        ...current,
        password: '',
        confirm: '',
      }));
      setNotice(`Код отправлен на ${email}`);
    } catch (requestError) {
      setError(authErrorMessage(requestError));
    } finally {
      setBusy(false);
    }
  };

  const handleVerify = async (event) => {
    event.preventDefault();

    if (busy) return;

    if (!/^\d{6}$/.test(code.trim())) {
      setError('Введите шестизначный код из письма.');
      return;
    }

    setBusy(true);
    setError('');

    try {
      const result = await verifyEmailRequest({
        email: pendingEmail,
        code: code.trim(),
      });

      if (result?.status !== 'AUTH_STATUS_ACTIVE') {
        setError('Email пока не подтверждён. Проверьте код и попробуйте снова.');
        return;
      }

      try {
        await login({
          username: pendingUsername,
          password: pendingPassword,
          email: pendingEmail,
        });
      } catch {
        setMode('login');
        setForm((current) => ({
          ...current,
          username: pendingUsername,
          password: '',
          confirm: '',
        }));
        setNotice('Email подтверждён. Теперь войдите в аккаунт.');
      }
    } catch (requestError) {
      setError(verifyEmailErrorMessage(requestError));
    } finally {
      setBusy(false);
    }
  };

  const handleSubmit = (event) => {
    event.preventDefault();

    if (busy) return;

    if (mode === 'verify') {
      handleVerify(event);
      return;
    }

    if (mode === 'login') {
      handleLogin();
      return;
    }

    handleRegister();
  };

  return (
    <main className="auth-shell">
      <section className="auth-brand-panel">
        <div className="auth-brand-head">
          <div className="brand-mark">
            <Sparkles size={21} />
          </div>
          <div className="auth-brand-name">
            <strong>Записки</strong>
            <span>AI-наставник</span>
          </div>
        </div>

        <div className="auth-brand-copy">
          <span className="auth-kicker">Личное учебное пространство</span>
          <h1>Конспекты, квизы и AI-помощник в одном месте</h1>
          <p>
            Задавайте вопросы, сохраняйте лучшее в конспекты и проверяйте знания
            с помощью квизов, которые собираются из ваших материалов.
          </p>
        </div>

        <div className="auth-feature-list">
          <div className="auth-feature">
            <span className="auth-feature-icon">
              <BrainCircuit size={18} />
            </span>
            <div>
              <strong>AI-наставник</strong>
              <span>Объясняет сложное простыми словами</span>
            </div>
          </div>
          <div className="auth-feature">
            <span className="auth-feature-icon">
              <NotebookPen size={18} />
            </span>
            <div>
              <strong>База знаний</strong>
              <span>Конспекты всегда под рукой</span>
            </div>
          </div>
          <div className="auth-feature">
            <span className="auth-feature-icon">
              <ListChecks size={18} />
            </span>
            <div>
              <strong>Практика</strong>
              <span>Квизы по конспектам и документам</span>
            </div>
          </div>
        </div>

        <div className="auth-brand-footer">
          <ShieldCheck size={16} />
          <span>Данные аккаунта защищены</span>
        </div>
      </section>

      <section className="auth-panel">
        <div className="auth-panel-top">
          <span className="auth-panel-badge">
            <ShieldCheck size={15} />
            Безопасный вход
          </span>
          <button
            type="button"
            className="icon-btn icon-btn-sm"
            onClick={toggleTheme}
            aria-label={
              theme === 'dark' ? 'Включить светлую тему' : 'Включить тёмную тему'
            }
            title={theme === 'dark' ? 'Светлая тема' : 'Тёмная тема'}
          >
            {theme === 'dark' ? <Sun size={17} /> : <Moon size={17} />}
          </button>
        </div>

        <div className="auth-panel-inner">
          {mode !== 'verify' && (
            <div className="auth-tabs" role="tablist" aria-label="Авторизация">
              <button
                type="button"
                role="tab"
                aria-selected={mode === 'login'}
                className={cn(mode === 'login' && 'active')}
                onClick={() => switchMode('login')}
              >
                Вход
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={mode === 'register'}
                className={cn(mode === 'register' && 'active')}
                onClick={() => switchMode('register')}
              >
                Регистрация
              </button>
            </div>
          )}

          <div className="auth-heading">
            <span>{copy.eyebrow}</span>
            <h2>{copy.title}</h2>
            <p>{copy.subtitle}</p>
          </div>

          {error && (
            <div className="auth-alert auth-alert-error" role="alert">
              <AlertCircle size={18} />
              <span>{error}</span>
            </div>
          )}

          {notice && (
            <div className="auth-alert auth-alert-success" role="status">
              <CheckCircle2 size={18} />
              <span>{notice}</span>
            </div>
          )}

          <form className="auth-form" onSubmit={handleSubmit} noValidate>
            {mode !== 'verify' ? (
              <>
                <label className="field">
                  <span>Логин</span>
                  <span className="auth-input-wrap">
                    <User size={17} className="auth-input-icon" />
                    <input
                      className="input"
                      type="text"
                      value={form.username}
                      onChange={updateField('username')}
                      placeholder="your_login"
                      autoComplete="username"
                      autoFocus
                      required
                    />
                  </span>
                </label>

                {mode === 'register' && (
                  <label className="field">
                    <span>Email</span>
                    <span className="auth-input-wrap">
                      <Mail size={17} className="auth-input-icon" />
                      <input
                        className="input"
                        type="email"
                        value={form.email}
                        onChange={updateField('email')}
                        placeholder="you@example.com"
                        autoComplete="email"
                        required
                      />
                    </span>
                  </label>
                )}

                <label className="field">
                  <span>Пароль</span>
                  <span className="auth-input-wrap">
                    <Lock size={17} className="auth-input-icon" />
                    <input
                      className="input"
                      type={showPassword ? 'text' : 'password'}
                      value={form.password}
                      onChange={updateField('password')}
                      placeholder="Минимум 6 символов"
                      autoComplete={
                        mode === 'register' ? 'new-password' : 'current-password'
                      }
                      required
                    />
                    <button
                      type="button"
                      className="auth-input-action"
                      onClick={() => setShowPassword((current) => !current)}
                      aria-label={showPassword ? 'Скрыть пароль' : 'Показать пароль'}
                      title={showPassword ? 'Скрыть пароль' : 'Показать пароль'}
                    >
                      {showPassword ? <EyeOff size={17} /> : <Eye size={17} />}
                    </button>
                  </span>
                </label>

                {mode === 'register' && (
                  <label className="field">
                    <span>Повторите пароль</span>
                    <span className="auth-input-wrap">
                      <Lock size={17} className="auth-input-icon" />
                      <input
                        className="input"
                        type={showPassword ? 'text' : 'password'}
                        value={form.confirm}
                        onChange={updateField('confirm')}
                        placeholder="Ещё раз"
                        autoComplete="new-password"
                        required
                      />
                    </span>
                  </label>
                )}
              </>
            ) : (
              <>
                <label className="field">
                  <span>Email</span>
                  <span className="auth-input-wrap">
                    <Mail size={17} className="auth-input-icon" />
                    <input
                      className="input"
                      type="email"
                      value={pendingEmail}
                      readOnly
                    />
                  </span>
                </label>

                <label className="field">
                  <span>Код из письма</span>
                  <span className="auth-input-wrap">
                    <ShieldCheck size={17} className="auth-input-icon" />
                    <input
                      className="input auth-code-input"
                      type="text"
                      inputMode="numeric"
                      value={code}
                      onChange={(event) =>
                        setCode(event.target.value.replace(/\D/g, '').slice(0, 6))
                      }
                      placeholder="000000"
                      autoComplete="one-time-code"
                      autoFocus
                      required
                    />
                  </span>
                </label>

                {import.meta.env.DEV && (
                  <p className="auth-hint">
                    В dev-окружении письмо можно посмотреть в{' '}
                    <a
                      href="http://localhost:8025"
                      target="_blank"
                      rel="noreferrer"
                    >
                      MailHog
                    </a>
                    .
                  </p>
                )}
              </>
            )}

            <button
              type="submit"
              className="btn btn-primary btn-lg auth-submit"
              disabled={busy}
            >
              {busy ? (
                <>
                  <Loader2 size={18} className="spin" />
                  Подождите…
                </>
              ) : (
                <>
                  {mode === 'login' && 'Войти'}
                  {mode === 'register' && 'Создать аккаунт'}
                  {mode === 'verify' && 'Подтвердить email'}
                  <ArrowRight size={18} />
                </>
              )}
            </button>
          </form>

          <div className="auth-switch">
            {mode === 'login' && (
              <p>
                Нет аккаунта?{' '}
                <button type="button" onClick={() => switchMode('register')}>
                  Зарегистрироваться
                </button>
              </p>
            )}
            {mode === 'register' && (
              <p>
                Уже есть аккаунт?{' '}
                <button type="button" onClick={() => switchMode('login')}>
                  Войти
                </button>
              </p>
            )}
            {mode === 'verify' && (
              <button
                type="button"
                className="btn btn-ghost btn-sm"
                onClick={() => switchMode('login')}
              >
                Войти в другой аккаунт
              </button>
            )}
          </div>
        </div>
      </section>
    </main>
  );
}
