import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import {
  initialActivity,
  initialAttempts,
  initialChats,
  initialCurrentUser,
  initialDocuments,
  initialLeaderboard,
  initialNotes,
  initialQuizzes,
} from '../data/initialState.js';
import { buildAssistantReply } from '../utils/assistant.js';
import { makeTitle, uid } from '../utils/format.js';
import { generateQuestions } from '../utils/quizGenerator.js';

const AppContext = createContext(null);

export function AppProvider({ children }) {
  const [theme, setTheme] = useState(() => {
    try {
      return localStorage.getItem('zapiski-theme') || 'dark';
    } catch {
      return 'dark';
    }
  });
  const [tab, setTab] = useState('chat');
  const [chats, setChats] = useState(initialChats);
  const [notes, setNotes] = useState(initialNotes);
  const [quizzes, setQuizzes] = useState(initialQuizzes);
  const [documents, setDocuments] = useState(initialDocuments);
  const [attempts, setAttempts] = useState(initialAttempts);
  const [activity, setActivity] = useState(initialActivity);
  const [leaderboard, setLeaderboard] = useState(initialLeaderboard);
  const [typingChatId, setTypingChatId] = useState(null);
  const [chatFocusId, setChatFocusId] = useState(null);
  const [quizPreset, setQuizPreset] = useState(null);
  const [toast, setToast] = useState(null);

  const toastTimer = useRef(null);
  const timers = useRef(new Set());

  useEffect(() => {
    document.documentElement.dataset.theme = theme;
    try {
      localStorage.setItem('zapiski-theme', theme);
    } catch {
      // localStorage may be unavailable in private mode — theme still works.
    }
    document
      .querySelector('meta[name="theme-color"]')
      ?.setAttribute('content', theme === 'dark' ? '#070b14' : '#f2f6fd');
  }, [theme]);

  useEffect(
    () => () => {
      clearTimeout(toastTimer.current);
      timers.current.forEach((timer) => clearTimeout(timer));
    },
    [],
  );

  const schedule = useCallback((callback, delay) => {
    const timer = setTimeout(() => {
      timers.current.delete(timer);
      callback();
    }, delay);
    timers.current.add(timer);
    return timer;
  }, []);

  const notify = useCallback((message, variant = 'success') => {
    clearTimeout(toastTimer.current);
    setToast({ id: Date.now(), message, variant });
    toastTimer.current = setTimeout(() => setToast(null), 3400);
  }, []);

  const dismissToast = useCallback(() => {
    clearTimeout(toastTimer.current);
    setToast(null);
  }, []);

  const toggleTheme = useCallback(() => {
    setTheme((current) => (current === 'dark' ? 'light' : 'dark'));
  }, []);

  const createChat = useCallback((mode = 'full') => {
    const id = uid('chat');
    const now = new Date().toISOString();
    setChats((current) => [
      {
        id,
        title: 'Новый чат',
        mode,
        createdAt: now,
        updatedAt: now,
        messages: [],
      },
      ...current,
    ]);
    setChatFocusId(id);
    setTab('chat');
    return id;
  }, []);

  const clearChatFocus = useCallback(() => setChatFocusId(null), []);

  const sendMessage = useCallback(
    (chatId, text) => {
      const content = text.trim();
      if (!content) return;

      const now = new Date().toISOString();
      const chat = chats.find((item) => item.id === chatId);
      const mode = chat?.mode ?? 'full';

      setChats((current) =>
        current.map((item) =>
          item.id === chatId
            ? {
                ...item,
                title:
                  item.title === 'Новый чат' ? makeTitle(content, 32) : item.title,
                updatedAt: now,
                messages: [
                  ...item.messages,
                  {
                    id: uid('msg'),
                    role: 'user',
                    content,
                    createdAt: now,
                  },
                ],
              }
            : item,
        ),
      );

      setTypingChatId(chatId);
      schedule(() => {
        const reply = buildAssistantReply(content, mode);
        const repliedAt = new Date().toISOString();
        setChats((current) =>
          current.map((item) =>
            item.id === chatId
              ? {
                  ...item,
                  updatedAt: repliedAt,
                  messages: [
                    ...item.messages,
                    {
                      id: uid('msg'),
                      role: 'assistant',
                      content: reply,
                      createdAt: repliedAt,
                    },
                  ],
                }
              : item,
          ),
        );
        setTypingChatId((current) => (current === chatId ? null : current));
      }, 1200);
    },
    [chats, schedule],
  );

  const saveMessageAsNote = useCallback(
    (chatId, messageId) => {
      const chat = chats.find((item) => item.id === chatId);
      const message = chat?.messages.find((item) => item.id === messageId);
      if (!chat || !message) return;

      if (notes.some((note) => note.sourceMessageId === messageId)) {
        notify('Это сообщение уже сохранено в конспектах', 'info');
        return;
      }

      const now = new Date().toISOString();
      const note = {
        id: uid('note'),
        title: makeTitle(message.content, 48),
        content: message.content,
        source: 'message',
        chatId,
        sourceMessageId: messageId,
        subject: chat.title === 'Новый чат' ? 'Из чата' : chat.title,
        version: 1,
        createdAt: now,
        updatedAt: now,
      };

      setNotes((current) => [note, ...current]);
      setChats((current) =>
        current.map((item) =>
          item.id === chatId
            ? {
                ...item,
                messages: item.messages.map((entry) =>
                  entry.id === messageId ? { ...entry, noteSaved: true } : entry,
                ),
              }
            : item,
        ),
      );
      notify('Сообщение сохранено в конспекты');
    },
    [chats, notes, notify],
  );

  const createNote = useCallback(
    ({ title, content, subject }) => {
      const now = new Date().toISOString();
      const note = {
        id: uid('note'),
        title: title.trim(),
        content: content.trim(),
        source: 'manual',
        chatId: null,
        sourceMessageId: null,
        subject: subject?.trim() || 'Без темы',
        version: 1,
        createdAt: now,
        updatedAt: now,
      };
      setNotes((current) => [note, ...current]);
      notify('Конспект создан');
      return note;
    },
    [notify],
  );

  const updateNote = useCallback(
    (id, { title, content, subject }) => {
      const now = new Date().toISOString();
      setNotes((current) =>
        current.map((note) =>
          note.id === id
            ? {
                ...note,
                title: title.trim(),
                content: content.trim(),
                subject: subject?.trim() || note.subject,
                version: note.version + 1,
                updatedAt: now,
              }
            : note,
        ),
      );
      notify('Конспект обновлён');
    },
    [notify],
  );

  const deleteNote = useCallback(
    (id) => {
      setNotes((current) => current.filter((note) => note.id !== id));
      notify('Конспект удалён', 'info');
    },
    [notify],
  );

  const startQuizFromNote = useCallback((note) => {
    setQuizPreset({
      sourceType: 'note',
      sourceId: note.id,
      title: note.title,
    });
    setTab('quizzes');
  }, []);

  const startQuizFromDocument = useCallback((document) => {
    setQuizPreset({
      sourceType: 'document',
      sourceId: document.id,
      title: document.filename,
    });
    setTab('quizzes');
  }, []);

  const clearQuizPreset = useCallback(() => setQuizPreset(null), []);

  const createQuiz = useCallback(
    ({ sourceType, sourceId, difficulty, questionCount, types, additions, title }) => {
      const source =
        sourceType === 'note'
          ? notes.find((note) => note.id === sourceId)
          : documents.find((document) => document.id === sourceId);

      const sourceTitle =
        title?.trim() ||
        source?.title ||
        source?.filename ||
        'Новый квиз';
      const count = Number(questionCount) || 5;
      const quizId = uid('quiz');
      const now = new Date().toISOString();

      const quiz = {
        id: quizId,
        title: sourceTitle,
        status: 'pending',
        difficulty,
        source: sourceType,
        sourceId,
        sourceTitle: source?.title || source?.filename || sourceTitle,
        questionCount: count,
        bestScore: null,
        attemptsCount: 0,
        createdAt: now,
        updatedAt: now,
        questions: [],
      };

      setQuizzes((current) => [quiz, ...current]);
      notify('Генерируем квиз — это займёт пару секунд', 'info');

      schedule(() => {
        const questions = generateQuestions({
          title: sourceTitle,
          content: source?.content || '',
          count,
          types,
          difficulty,
        });
        const readyAt = new Date().toISOString();
        setQuizzes((current) =>
          current.map((item) =>
            item.id === quizId
              ? {
                  ...item,
                  status: 'ready',
                  questionCount: questions.length,
                  questions,
                  updatedAt: readyAt,
                }
              : item,
          ),
        );
        notify(`Квиз «${sourceTitle}» готов`);
      }, 2400);

      return quizId;
    },
    [documents, notes, notify, schedule],
  );

  const deleteQuiz = useCallback(
    (id) => {
      setQuizzes((current) => current.filter((quiz) => quiz.id !== id));
      notify('Квиз удалён', 'info');
    },
    [notify],
  );

  const uploadDocument = useCallback(
    (file) => {
      if (!file) return;
      const documentId = uid('doc');
      const now = new Date().toISOString();
      const document = {
        id: documentId,
        filename: file.name,
        mimeType: file.type || 'application/octet-stream',
        sizeBytes: file.size,
        status: 'pending',
        createdAt: now,
        updatedAt: now,
      };

      setDocuments((current) => [document, ...current]);
      notify('Загружаем документ…', 'info');

      schedule(() => {
        setDocuments((current) =>
          current.map((item) =>
            item.id === documentId
              ? {
                  ...item,
                  status: 'ready',
                  updatedAt: new Date().toISOString(),
                }
              : item,
          ),
        );
        notify('Документ обработан — можно создавать квиз');
      }, 1900);
    },
    [notify, schedule],
  );

  const deleteDocument = useCallback(
    (id) => {
      setDocuments((current) => current.filter((document) => document.id !== id));
      notify('Документ удалён', 'info');
    },
    [notify],
  );

  const submitQuizAttempt = useCallback(
    (quizId, { results, earnedPoints, maxPoints, scorePercent }) => {
      const quiz = quizzes.find((item) => item.id === quizId);
      const now = new Date().toISOString();
      const attempt = {
        id: uid('attempt'),
        quizId,
        quizTitle: quiz?.title || 'Квиз',
        difficulty: quiz?.difficulty || 'medium',
        scorePercent,
        earnedPoints,
        maxPoints,
        finishedAt: now,
      };

      setQuizzes((current) =>
        current.map((item) =>
          item.id === quizId
            ? {
                ...item,
                attemptsCount: (item.attemptsCount || 0) + 1,
                bestScore: Math.max(item.bestScore || 0, scorePercent),
                updatedAt: now,
              }
            : item,
        ),
      );
      setAttempts((current) => [attempt, ...current]);
      setActivity((current) =>
        current.map((item, index) =>
          index === current.length - 1
            ? { ...item, value: item.value + 1 }
            : item,
        ),
      );
      setLeaderboard((current) => {
        const existing = current.find((user) => user.id === 'me');

        if (!existing) {
          return [
            ...current,
            {
              ...initialCurrentUser,
              weekPoints: earnedPoints,
              monthPoints: earnedPoints,
              allPoints: earnedPoints,
              quizzes: 1,
              accuracy: scorePercent,
              streak: 1,
              level: Math.max(1, Math.round(earnedPoints / 800)),
            },
          ];
        }

        return current.map((user) => {
          if (user.id !== 'me') return user;
          const allPoints = user.allPoints + earnedPoints;
          return {
            ...user,
            weekPoints: user.weekPoints + earnedPoints,
            monthPoints: user.monthPoints + earnedPoints,
            allPoints,
            quizzes: user.quizzes + 1,
            accuracy: Math.round(
              (user.accuracy * user.quizzes + scorePercent) /
                (user.quizzes + 1),
            ),
            level: Math.max(1, Math.round(allPoints / 800)),
          };
        });
      });

      notify(`Квиз завершён: ${scorePercent}%`);
      return { ...attempt, results };
    },
    [notify, quizzes],
  );

  const currentUser = useMemo(() => {
    const me = leaderboard.find((user) => user.id === 'me');
    return { ...initialCurrentUser, ...me };
  }, [leaderboard]);

  const stats = useMemo(() => {
    const totalAttempts = attempts.length;
    const averageScore = totalAttempts
      ? Math.round(
          attempts.reduce((sum, attempt) => sum + attempt.scorePercent, 0) /
            totalAttempts,
        )
      : 0;
    const bestScore = totalAttempts
      ? Math.max(...attempts.map((attempt) => attempt.scorePercent))
      : 0;
    const notesFromChat = notes.filter((note) => note.source === 'message').length;
    const readyQuizzes = quizzes.filter((quiz) => quiz.status === 'ready').length;
    const pendingQuizzes = quizzes.filter(
      (quiz) => quiz.status === 'pending',
    ).length;

    const difficultyStats = [
      { key: 'easy', label: 'Лёгкие', color: 'green' },
      { key: 'medium', label: 'Средние', color: 'yellow' },
      { key: 'hard', label: 'Сложные', color: 'red' },
    ].map((item) => {
      const list = attempts.filter(
        (attempt) => attempt.difficulty === item.key,
      );
      const average = list.length
        ? Math.round(
            list.reduce((sum, attempt) => sum + attempt.scorePercent, 0) /
              list.length,
          )
        : 0;
      return { ...item, total: list.length, average };
    });

    const weekAgo = new Date();
    weekAgo.setDate(weekAgo.getDate() - 7);
    const weekAttempts = attempts.filter(
      (attempt) => new Date(attempt.finishedAt) >= weekAgo,
    ).length;

    return {
      totalAttempts,
      averageScore,
      bestScore,
      notesCount: notes.length,
      notesFromChat,
      readyQuizzes,
      pendingQuizzes,
      documentsCount: documents.length,
      difficultyStats,
      weekAttempts,
      weeklyGoal: {
        done: Math.min(weekAttempts, 5),
        target: 5,
      },
    };
  }, [attempts, documents.length, notes, quizzes]);

  const value = useMemo(
    () => ({
      theme,
      tab,
      chats,
      notes,
      quizzes,
      documents,
      attempts,
      activity,
      leaderboard,
      currentUser,
      stats,
      typingChatId,
      chatFocusId,
      quizPreset,
      toast,
      setTab,
      toggleTheme,
      dismissToast,
      notify,
      createChat,
      clearChatFocus,
      sendMessage,
      saveMessageAsNote,
      createNote,
      updateNote,
      deleteNote,
      startQuizFromNote,
      startQuizFromDocument,
      clearQuizPreset,
      createQuiz,
      deleteQuiz,
      uploadDocument,
      deleteDocument,
      submitQuizAttempt,
    }),
    [
      activity,
      attempts,
      chatFocusId,
      chats,
      clearChatFocus,
      clearQuizPreset,
      createChat,
      createNote,
      createQuiz,
      currentUser,
      deleteDocument,
      deleteNote,
      deleteQuiz,
      dismissToast,
      documents,
      leaderboard,
      notes,
      notify,
      quizPreset,
      quizzes,
      saveMessageAsNote,
      sendMessage,
      startQuizFromDocument,
      startQuizFromNote,
      stats,
      submitQuizAttempt,
      tab,
      theme,
      toast,
      toggleTheme,
      typingChatId,
      updateNote,
      uploadDocument,
    ],
  );

  return <AppContext.Provider value={value}>{children}</AppContext.Provider>;
}

export function useApp() {
  const context = useContext(AppContext);
  if (!context) {
    throw new Error('useApp must be used within AppProvider');
  }
  return context;
}
