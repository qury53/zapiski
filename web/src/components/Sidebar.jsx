import {
  BarChart3,
  ChevronRight,
  FileText,
  Flame,
  ListChecks,
  MessageSquare,
  NotebookPen,
  Plus,
  Sparkles,
  Target,
  Trophy,
} from 'lucide-react';
import { useApp } from '../context/AppContext.jsx';
import { useAuth } from '../context/AuthContext.jsx';
import { cn, plural } from '../utils/format.js';

const navItems = [
  { id: 'chat', label: 'Чат', icon: MessageSquare },
  { id: 'goals', label: 'Цели', icon: Target },
  { id: 'notes', label: 'Конспекты', icon: NotebookPen },
  { id: 'documents', label: 'Документы', icon: FileText },
  { id: 'quizzes', label: 'Квизы', icon: ListChecks },
  { id: 'stats', label: 'Статистика', icon: BarChart3 },
  { id: 'leaderboard', label: 'Лидерборд', icon: Trophy },
];

export default function Sidebar() {
  const { tab, setTab, createChat, currentUser, stats, goals } = useApp();
  const { profile } = useAuth();
  const activeGoals = goals.filter((goal) => !goal.completed).length;

  const handleNewChat = () => {
    createChat('full');
    setTab('chat');
  };

  const streakProgress = Math.min((currentUser.streak / 7) * 100, 100);
  const daysToWeek = Math.max(0, 7 - currentUser.streak);
  const displayName = profile?.username || currentUser.fullName;
  const avatar = displayName.slice(0, 1).toUpperCase();

  return (
    <aside className="sidebar">
      <div className="brand">
        <div className="brand-mark">
          <Sparkles size={21} />
        </div>
        <div className="brand-text">
          <span className="brand-name">Записки</span>
          <span className="brand-sub">AI-наставник</span>
        </div>
      </div>

      <button className="new-chat-btn" onClick={handleNewChat}>
        <Plus size={18} />
        <span>Новый чат</span>
      </button>

      <nav className="nav" aria-label="Основная навигация">
        {navItems.map((item) => {
          const Icon = item.icon;
          return (
            <button
              key={item.id}
              className={cn('nav-item', tab === item.id && 'active')}
              onClick={() => setTab(item.id)}
              aria-current={tab === item.id ? 'page' : undefined}
            >
              <Icon size={19} />
              <span>{item.label}</span>
              {item.id === 'goals' && activeGoals > 0 && (
                <span className="nav-count">{activeGoals}</span>
              )}
              {item.id === 'quizzes' && stats.pendingQuizzes > 0 && (
                <span className="nav-count">{stats.pendingQuizzes}</span>
              )}
            </button>
          );
        })}
      </nav>

      <div className="sidebar-card">
        <div className="sidebar-card-top">
          <span className="sidebar-card-icon">
            <Flame size={17} />
          </span>
          <span>Серия занятий</span>
        </div>
        <strong>
          {currentUser.streak}{' '}
          {plural(currentUser.streak, ['день', 'дня', 'дней'])} подряд
        </strong>
        <div className="progress progress-sm">
          <span style={{ width: `${streakProgress}%` }} />
        </div>
        <small>
          {daysToWeek > 0
            ? `До недельной серии — ${daysToWeek} ${plural(daysToWeek, [
                'день',
                'дня',
                'дней',
              ])}`
            : 'Недельная серия собрана'}
        </small>
      </div>

      <button
        className="profile-card"
        onClick={() => setTab('profile')}
        title="Открыть профиль"
      >
        <span
          className="avatar avatar-sm"
          style={{ background: currentUser.color }}
        >
          {avatar}
        </span>
        <span className="profile-meta">
          <strong>{displayName}</strong>
          <small>Уровень {currentUser.level} · {currentUser.allPoints} XP</small>
        </span>
        <ChevronRight size={17} className="profile-chevron" />
      </button>
    </aside>
  );
}
