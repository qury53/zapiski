import {
  ArrowUpRight,
  Award,
  CalendarDays,
  CheckCircle2,
  Clock,
  Flame,
  ListChecks,
  NotebookPen,
  Sparkles,
  Target,
  TrendingUp,
} from 'lucide-react';
import Badge from '../components/Badge.jsx';
import ProgressRing from '../components/ProgressRing.jsx';
import { useApp } from '../context/AppContext.jsx';
import { cn, formatRelative, plural } from '../utils/format.js';

export default function StatsPage() {
  const { stats, activity, attempts, currentUser } = useApp();
  const maxActivity = Math.max(...activity.map((item) => item.value), 1);
  const goalPercent = Math.round(
    (stats.weeklyGoal.done / stats.weeklyGoal.target) * 100,
  );
  const hasAttempts = stats.totalAttempts > 0;
  const hasActivity = activity.some((item) => item.value > 0);
  const hasNotes = stats.notesCount > 0;

  const cards = [
    {
      label: 'Средний балл',
      value: `${stats.averageScore}%`,
      hint: hasAttempts ? `лучший — ${stats.bestScore}%` : 'пока нет попыток',
      icon: Target,
      tone: 'accent',
      trend: hasAttempts
        ? `${stats.totalAttempts} ${plural(stats.totalAttempts, [
            'попытка',
            'попытки',
            'попыток',
          ])}`
        : 'Пройдите первый квиз',
    },
    {
      label: 'Попыток пройдено',
      value: stats.totalAttempts,
      hint: stats.readyQuizzes
        ? `Готовых квизов: ${stats.readyQuizzes}`
        : 'Готовых квизов пока нет',
      icon: ListChecks,
      tone: 'green',
      trend:
        stats.weekAttempts > 0
          ? `+${stats.weekAttempts} за неделю`
          : 'Нет попыток за неделю',
    },
    {
      label: 'Конспектов',
      value: stats.notesCount,
      hint: stats.notesFromChat
        ? `${stats.notesFromChat} сохранено из чата`
        : 'Пока не сохранено из чата',
      icon: NotebookPen,
      tone: 'purple',
      trend: hasNotes ? 'База знаний растёт' : 'Создайте первый конспект',
    },
    {
      label: 'Серия занятий',
      value: `${currentUser.streak} ${plural(currentUser.streak, [
        'день',
        'дня',
        'дней',
      ])}`,
      hint: 'текущая серия',
      icon: Flame,
      tone: 'yellow',
      trend:
        currentUser.streak > 0
          ? 'Продолжайте в том же духе'
          : 'Пройдите квиз, чтобы начать',
    },
  ];

  return (
    <div className="stack-lg">
      <div className="page-heading">
        <div>
          <span className="section-label">Прогресс</span>
          <h2>Как вы учитесь</h2>
          <p>
            Средний балл, активность и точность по сложности — всё в одном
            месте.
          </p>
        </div>
        <div className="heading-chip">
          <TrendingUp size={16} />
          <span>
            {hasAttempts
              ? `Попыток за неделю: ${stats.weekAttempts}`
              : 'Данных пока нет'}
          </span>
        </div>
      </div>

      <div className="stat-grid">
        {cards.map((card) => {
          const Icon = card.icon;
          return (
            <article className="stat-card card" key={card.label}>
              <div className="stat-card-top">
                <span className={cn('stat-icon', `tone-${card.tone}`)}>
                  <Icon size={20} />
                </span>
                <ArrowUpRight size={17} className="stat-arrow" />
              </div>
              <strong className="stat-value">{card.value}</strong>
              <span className="stat-label">{card.label}</span>
              <span className="stat-hint">{card.hint}</span>
              <span className={cn('stat-trend', `tone-${card.tone}`)}>
                {card.trend}
              </span>
            </article>
          );
        })}
      </div>

      <div className="stats-layout wide-left">
        <section className="card chart-card">
          <div className="panel-head">
            <div>
              <span className="section-label">Активность</span>
              <h3>Квизы за последние 7 дней</h3>
            </div>
            <Badge variant="accent" dot>
              {stats.weekAttempts} попыток
            </Badge>
          </div>

          {hasActivity ? (
            <div className="bar-chart" role="img" aria-label="Активность по дням">
              {activity.map((item) => (
                <div className="bar-col" key={item.label}>
                  <div className="bar-track">
                    <span className="bar-value">{item.value}</span>
                    <span
                      className={cn(
                        'bar',
                        item.value === maxActivity && 'bar-max',
                      )}
                      style={{
                        height: `${Math.max((item.value / maxActivity) * 100, 7)}%`,
                      }}
                    />
                  </div>
                  <span className="bar-label">{item.label}</span>
                </div>
              ))}
            </div>
          ) : (
            <div className="chart-empty">
              <CalendarDays size={22} />
              <span>Активность появится после первого квиза</span>
            </div>
          )}

          <div className="chart-legend">
            <span>
              <CalendarDays size={14} />
              На этой неделе
            </span>
            <span>
              <CheckCircle2 size={14} />
              Цель: {stats.weeklyGoal.target} квизов
            </span>
          </div>
        </section>

        <section className="card goal-card">
          <div className="panel-head">
            <div>
              <span className="section-label">Цель недели</span>
              <h3>Держим темп</h3>
            </div>
            <span className="goal-icon">
              <Sparkles size={18} />
            </span>
          </div>

          <div className="goal-ring-wrap">
            <ProgressRing value={goalPercent} size={160} stroke={12} tone="green">
              <strong>
                {stats.weeklyGoal.done}/{stats.weeklyGoal.target}
              </strong>
              <span>квизов</span>
            </ProgressRing>
          </div>

          <p className="goal-text">
            {stats.weeklyGoal.done >= stats.weeklyGoal.target
              ? 'Цель выполнена. Отличная регулярность!'
              : `Осталось ${stats.weeklyGoal.target - stats.weeklyGoal.done} ${plural(
                  stats.weeklyGoal.target - stats.weeklyGoal.done,
                  ['квиз', 'квиза', 'квизов'],
                )} до цели недели.`}
          </p>

          <div className="goal-meta">
            <div>
              <span>Лучший результат</span>
              <strong>{stats.bestScore}%</strong>
            </div>
            <div>
              <span>Всего попыток</span>
              <strong>{stats.totalAttempts}</strong>
            </div>
          </div>
        </section>
      </div>

      <div className="stats-layout">
        <section className="card difficulty-card">
          <div className="panel-head">
            <div>
              <span className="section-label">Точность</span>
              <h3>По сложности</h3>
            </div>
            <Award size={19} className="panel-icon" />
          </div>

          <div className="difficulty-list">
            {stats.difficultyStats.map((item) => (
              <div className="difficulty-row" key={item.key}>
                <div className="difficulty-head">
                  <span>{item.label}</span>
                  <strong>{item.average}%</strong>
                </div>
                <div className="progress">
                  <span
                    className={cn('progress-bar', `tone-${item.color}`)}
                    style={{ width: `${item.average}%` }}
                  />
                </div>
                <span className="difficulty-note">
                  {item.total} {plural(item.total, ['попытка', 'попытки', 'попыток'])}
                </span>
              </div>
            ))}
          </div>
        </section>

        <section className="card recent-card">
          <div className="panel-head">
            <div>
              <span className="section-label">История</span>
              <h3>Последние результаты</h3>
            </div>
            <Clock size={19} className="panel-icon" />
          </div>

          <div className="recent-list">
            {attempts.slice(0, 6).map((attempt) => (
              <div className="recent-item" key={attempt.id}>
                <span
                  className={cn(
                    'recent-score',
                    attempt.scorePercent >= 80
                      ? 'good'
                      : attempt.scorePercent >= 60
                        ? 'medium'
                        : 'low',
                  )}
                >
                  {attempt.scorePercent}%
                </span>
                <div className="recent-main">
                  <strong>{attempt.quizTitle}</strong>
                  <span>
                    {formatRelative(attempt.finishedAt)} · {attempt.earnedPoints}{' '}
                    из {attempt.maxPoints} баллов
                  </span>
                </div>
                <Badge
                  variant={
                    attempt.difficulty === 'easy'
                      ? 'green'
                      : attempt.difficulty === 'hard'
                        ? 'red'
                        : 'yellow'
                  }
                >
                  {attempt.difficulty === 'easy'
                    ? 'Лёгкий'
                    : attempt.difficulty === 'hard'
                      ? 'Сложный'
                      : 'Средний'}
                </Badge>
              </div>
            ))}
            {attempts.length === 0 && (
              <div className="recent-empty">Пока нет пройденных квизов</div>
            )}
          </div>
        </section>
      </div>
    </div>
  );
}
