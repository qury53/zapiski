import { useMemo, useState } from 'react';
import {
  Crown,
  Flame,
  ListChecks,
  Medal,
  Sparkles,
  Target,
  TrendingUp,
  Trophy,
  Users,
} from 'lucide-react';
import Badge from '../components/Badge.jsx';
import EmptyState from '../components/EmptyState.jsx';
import { useApp } from '../context/AppContext.jsx';
import { cn, plural } from '../utils/format.js';

const periods = [
  { id: 'week', label: 'Неделя', key: 'weekPoints' },
  { id: 'month', label: 'Месяц', key: 'monthPoints' },
  { id: 'all', label: 'Всё время', key: 'allPoints' },
];

const placeClass = {
  1: 'place-1',
  2: 'place-2',
  3: 'place-3',
};

export default function LeaderboardPage() {
  const { leaderboard, currentUser, setTab } = useApp();
  const [period, setPeriod] = useState('week');

  const activePeriod = periods.find((item) => item.id === period) ?? periods[0];
  const sorted = useMemo(
    () =>
      [...leaderboard].sort(
        (first, second) => second[activePeriod.key] - first[activePeriod.key],
      ),
    [activePeriod.key, leaderboard],
  );

  const meIndex = sorted.findIndex((user) => user.id === 'me');
  const me = sorted[meIndex];
  const above = meIndex > 0 ? sorted[meIndex - 1] : null;
  const pointsToNext =
    above && me ? above[activePeriod.key] - me[activePeriod.key] + 1 : 0;
  const podium = [
    { user: sorted[1], place: 2 },
    { user: sorted[0], place: 1 },
    { user: sorted[2], place: 3 },
  ].filter((item) => item.user);

  const heading = (
    <div className="page-heading">
      <div>
        <span className="section-label">Сообщество</span>
        <h2>Лучшие ученики</h2>
        <p>
          Очки начисляются за пройденные квизы. Чем выше точность и
          регулярность, тем быстрее растёт рейтинг.
        </p>
      </div>
      <div className="segmented">
        {periods.map((item) => (
          <button
            key={item.id}
            className={cn(period === item.id && 'active')}
            onClick={() => setPeriod(item.id)}
          >
            {item.label}
          </button>
        ))}
      </div>
    </div>
  );

  if (sorted.length === 0) {
    return (
      <div className="stack-lg">
        {heading}
        <div className="card">
          <EmptyState
            icon={Trophy}
            title="Рейтинг пока пуст"
            description="Пройдите первый квиз, чтобы попасть в таблицу лучших учеников."
            action={
              <button
                className="btn btn-primary"
                onClick={() => setTab('quizzes')}
              >
                <ListChecks size={17} />
                Перейти к квизам
              </button>
            }
          />
        </div>
      </div>
    );
  }

  return (
    <div className="stack-lg">
      {heading}

      <div className="leader-summary">
        <div className="leader-summary-card card">
          <span className="leader-summary-icon tone-accent">
            <Trophy size={20} />
          </span>
          <div>
            <span>Ваше место</span>
            <strong>{meIndex >= 0 ? `#${meIndex + 1}` : '—'}</strong>
          </div>
        </div>
        <div className="leader-summary-card card">
          <span className="leader-summary-icon tone-green">
            <Target size={20} />
          </span>
          <div>
            <span>Очки за период</span>
            <strong>
              {me?.[activePeriod.key]?.toLocaleString('ru-RU') ?? '0'}
            </strong>
          </div>
        </div>
        <div className="leader-summary-card card">
          <span className="leader-summary-icon tone-yellow">
            <Flame size={20} />
          </span>
          <div>
            <span>Серия</span>
            <strong>
              {currentUser.streak}{' '}
              {plural(currentUser.streak, ['день', 'дня', 'дней'])}
            </strong>
          </div>
        </div>
        <div className="leader-summary-card card wide">
          <span className="leader-summary-icon tone-purple">
            <TrendingUp size={20} />
          </span>
          <div>
            <span>До следующего места</span>
            <strong>
              {meIndex < 0
                ? 'Пройдите первый квиз'
                : pointsToNext > 0
                  ? `${pointsToNext.toLocaleString('ru-RU')} ${plural(
                      pointsToNext,
                      ['очко', 'очка', 'очков'],
                    )}`
                  : 'Вы на первом месте'}
            </strong>
          </div>
        </div>
      </div>

      <div className="podium">
        {podium.map(({ user, place }) => (
          <article
            className={cn('podium-card card', placeClass[place])}
            key={user.id}
          >
            <span className="podium-place">
              {place === 1 ? <Crown size={18} /> : <Medal size={17} />}
              {place}
            </span>
            <span
              className="avatar podium-avatar"
              style={{ background: user.color }}
            >
              {user.avatar}
            </span>
            <h3>{user.name}</h3>
            <span className="podium-points">
              {user[activePeriod.key].toLocaleString('ru-RU')} очков
            </span>
            <div className="podium-meta">
              <span>
                {user.quizzes}{' '}
                {plural(user.quizzes, ['квиз', 'квиза', 'квизов'])}
              </span>
              <span>{user.accuracy}% точность</span>
            </div>
            {user.id === 'me' && <Badge variant="accent">Это вы</Badge>}
          </article>
        ))}
      </div>

      <section className="leader-table card">
        <div className="leader-row leader-head">
          <span>Место</span>
          <span>Ученик</span>
          <span>Квизы</span>
          <span>Точность</span>
          <span>Серия</span>
          <span>Очки</span>
        </div>

        {sorted.map((user, index) => (
          <div
            className={cn('leader-row', user.id === 'me' && 'me')}
            key={user.id}
          >
            <span className="rank">
              {index < 3 ? (
                <span className={cn('rank-medal', placeClass[index + 1])}>
                  {index + 1}
                </span>
              ) : (
                index + 1
              )}
            </span>
            <div className="leader-user">
              <span
                className="avatar avatar-sm"
                style={{ background: user.color }}
              >
                {user.avatar}
              </span>
              <div>
                <strong>
                  {user.name}
                  {user.id === 'me' && <span className="me-label">вы</span>}
                </strong>
                <span>
                  <Users size={12} />
                  Уровень {Math.max(1, Math.round(user.allPoints / 800))}
                </span>
              </div>
            </div>
            <span className="leader-cell">{user.quizzes}</span>
            <span className="leader-cell">{user.accuracy}%</span>
            <span className="leader-cell streak-cell">
              <Flame size={14} />
              {user.streak}
            </span>
            <strong className="leader-points">
              {user[activePeriod.key].toLocaleString('ru-RU')}
            </strong>
          </div>
        ))}
      </section>

      <div className="leader-note">
        <Sparkles size={16} />
        <span>
          Рейтинг обновляется после каждого пройденного квиза. Очки за период
          сбрасываются в понедельник.
        </span>
      </div>
    </div>
  );
}
