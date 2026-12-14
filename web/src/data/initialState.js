export const initialCurrentUser = {
  id: 'me',
  name: 'Вы',
  fullName: 'Пользователь',
  avatar: 'П',
  color: '#4f8cff',
  level: 1,
  streak: 0,
  weekPoints: 0,
  monthPoints: 0,
  allPoints: 0,
  quizzes: 0,
  accuracy: 0,
};

export const initialChats = [];
export const initialNotes = [];
export const initialQuizzes = [];
export const initialDocuments = [];
export const initialAttempts = [];
export const initialLeaderboard = [];

const weekdayFormatter = new Intl.DateTimeFormat('ru-RU', {
  weekday: 'short',
});

export const initialActivity = Array.from({ length: 7 }, (_, index) => {
  const date = new Date();
  date.setDate(date.getDate() - (6 - index));
  return {
    label: weekdayFormatter.format(date).replace('.', ''),
    value: 0,
  };
});
