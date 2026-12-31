import { Bell, Flame, Moon, Sun } from 'lucide-react';
import { useApp } from '../context/AppContext.jsx';

const pageMeta = {
  chat: {
    eyebrow: 'AI-наставник',
    title: 'Чат',
    subtitle: 'Задавайте вопросы и сохраняйте лучшее в конспекты',
  },
  goals: {
    eyebrow: 'Планирование',
    title: 'Цели',
    subtitle: 'Ставьте цели, отслеживайте прогресс и получайте напоминания',
  },
  notes: {
    eyebrow: 'База знаний',
    title: 'Конспекты',
    subtitle: 'Структурируйте материал и превращайте его в квизы',
  },
  documents: {
    eyebrow: 'Материалы',
    title: 'Документы',
    subtitle: 'Загружайте PDF и текстовые файлы для чата и квизов',
  },
  quizzes: {
    eyebrow: 'Практика',
    title: 'Квизы',
    subtitle: 'Генерируйте проверочные вопросы из конспектов и документов',
  },
  stats: {
    eyebrow: 'Прогресс',
    title: 'Статистика',
    subtitle: 'Следите за точностью и регулярностью занятий',
  },
  leaderboard: {
    eyebrow: 'Сообщество',
    title: 'Лидерборд',
    subtitle: 'Сравнивайте результат с другими учениками',
  },
  profile: {
    eyebrow: 'Аккаунт',
    title: 'Профиль',
    subtitle: 'Личные данные, безопасность и состояние сессии',
  },
};

export default function Topbar() {
  const { tab, theme, toggleTheme, currentUser } = useApp();
  const meta = pageMeta[tab] ?? pageMeta.chat;

  return (
    <header className="topbar">
      <div className="topbar-title">
        <span className="eyebrow">{meta.eyebrow}</span>
        <h1>{meta.title}</h1>
        <p>{meta.subtitle}</p>
      </div>

      <div className="topbar-actions">
        <div className="streak-pill" title="Текущая серия занятий">
          <Flame size={16} />
          <span>{currentUser.streak} дней</span>
        </div>
        <button
          className="icon-btn"
          onClick={toggleTheme}
          aria-label={theme === 'dark' ? 'Включить светлую тему' : 'Включить тёмную тему'}
          title={theme === 'dark' ? 'Светлая тема' : 'Тёмная тема'}
        >
          {theme === 'dark' ? <Sun size={18} /> : <Moon size={18} />}
        </button>
        <button className="icon-btn notification-btn" aria-label="Уведомления">
          <Bell size={18} />
        </button>
      </div>
    </header>
  );
}
