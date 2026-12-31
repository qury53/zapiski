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
import * as notesApi from '../api/notes.js';
import * as documentsApi from '../api/documents.js';
import * as quizzesApi from '../api/quizzes.js';
import * as chatsApi from '../api/chats.js';
import * as goalsApi from '../api/goals.js';
import { apiErrorMessage } from '../api/client.js';
import { useAuth } from './AuthContext.jsx';
import { makeTitle, uid } from '../utils/format.js';

const AppContext = createContext(null);
const QUIZ_IDS_KEY = 'zapiski-quiz-ids';
const DOC_IDS_KEY = 'zapiski-doc-ids';
const QUIZ_META_KEY = 'zapiski-quiz-meta';
const NOTE_SUBJECTS_KEY = 'zapiski-note-subjects';

function readJson(key, fallback) {
  try {
    const raw = localStorage.getItem(key);
    return raw ? JSON.parse(raw) : fallback;
  } catch {
    return fallback;
  }
}

function writeJson(key, value) {
  try {
    localStorage.setItem(key, JSON.stringify(value));
  } catch {
    // localStorage may be unavailable; state still works for this session.
  }
}

function readNoteSubjects() {
  return readJson(NOTE_SUBJECTS_KEY, {});
}

function noteFromApi(note, subjects = readNoteSubjects()) {
  return {
    ...note,
    subject: subjects[String(note.id)] || (note.source === 'message' ? 'Из чата' : 'Без темы'),
  };
}

function titleFromMessages(messages) {
  const firstUser = messages.find((message) => message.role === 'user');
  return firstUser ? makeTitle(firstUser.content, 32) : 'Новый чат';
}

export function AppProvider({ children }) {
  const { accessToken } = useAuth();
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
  const [goals, setGoals] = useState([]);
  const [telegramChatId, setTelegramChatId] = useState(null);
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
    },
    [],
  );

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

  const fail = useCallback(
    (error, fallback) => {
      notify(apiErrorMessage(error) || fallback, 'error');
    },
    [notify],
  );

  useEffect(() => {
    if (!accessToken) {
      setChats(initialChats);
      setNotes(initialNotes);
      setGoals([]);
      setTelegramChatId(null);
      setQuizzes(initialQuizzes);
      setDocuments(initialDocuments);
      setAttempts(initialAttempts);
      setLeaderboard(initialLeaderboard);
      setActivity(initialActivity);
      return undefined;
    }

    let cancelled = false;

    async function load() {
      const subjects = readNoteSubjects();
      const [
        notesResult,
        attemptsResult,
        chatsResult,
        docsResult,
        quizzesResult,
        goalsResult,
        telegramResult,
      ] = await Promise.allSettled([
        notesApi.listNotes(accessToken),
        quizzesApi.listAttempts(accessToken),
        loadChats(accessToken),
        loadDocuments(accessToken),
        loadQuizzes(accessToken),
        goalsApi.listGoals(accessToken),
        goalsApi.getTelegramChatId(accessToken),
      ]);

      if (cancelled) return;

      if (notesResult.status === 'fulfilled') {
        setNotes(notesResult.value.map((note) => noteFromApi(note, subjects)));
      }
      if (chatsResult.status === 'fulfilled') {
        setChats(chatsResult.value);
      }
      if (docsResult.status === 'fulfilled') {
        setDocuments(docsResult.value);
      }
      if (goalsResult.status === 'fulfilled') {
        setGoals(goalsResult.value);
      }
      if (telegramResult.status === 'fulfilled') {
        setTelegramChatId(telegramResult.value);
      }

      const loadedQuizzes = quizzesResult.status === 'fulfilled' ? quizzesResult.value : [];
      const loadedAttempts = attemptsResult.status === 'fulfilled' ? attemptsResult.value : [];
      const submitted = loadedAttempts.filter((attempt) => attempt.status === 'submitted');
      const quizMap = new Map(loadedQuizzes.map((quiz) => [quiz.id, quiz]));
      const attemptsWithQuiz = submitted.map((attempt) => {
        const quiz = quizMap.get(attempt.quizId);
        return {
          ...attempt,
          quizTitle: quiz?.title || `Квиз #${attempt.quizId}`,
          difficulty: quiz?.difficulty || 'medium',
        };
      });

      if (quizzesResult.status === 'fulfilled') {
        setQuizzes(applyAttemptStats(loadedQuizzes, attemptsWithQuiz));
      }
      if (attemptsResult.status === 'fulfilled') {
        setAttempts(attemptsWithQuiz);
      }
    }

    load();
    return () => {
      cancelled = true;
    };
  }, [accessToken]);

  async function loadChats(token) {
    const list = await chatsApi.listChats(token);
    const withMessages = await Promise.all(
      list.map(async (chat) => {
        const [messagesResult, documentsResult] = await Promise.allSettled([
          chatsApi.listMessages(token, chat.id),
          chatsApi.listChatDocuments(token, chat.id),
        ]);
        const messages =
          messagesResult.status === 'fulfilled' ? messagesResult.value : chat.messages || [];
        const chatDocuments =
          documentsResult.status === 'fulfilled' ? documentsResult.value : chat.documents || [];
        return {
          ...chat,
          messages,
          documents: chatDocuments,
          title: messages.length ? titleFromMessages(messages) : chat.title,
        };
      }),
    );
    return withMessages;
  }

  async function loadDocuments(token) {
    const ids = readJson(DOC_IDS_KEY, []);
    const docs = await Promise.all(
      ids.map(async (id) => {
        try {
          return await documentsApi.getDocument(token, id);
        } catch {
          return null;
        }
      }),
    );
    const valid = docs.filter(Boolean);
    writeJson(DOC_IDS_KEY, valid.map((doc) => doc.id));
    return valid;
  }

  async function loadQuizzes(token) {
    const ids = readJson(QUIZ_IDS_KEY, []);
    const meta = readJson(QUIZ_META_KEY, {});
    const loaded = await Promise.all(
      ids.map(async (id) => {
        try {
          return await quizzesApi.getQuiz(token, id);
        } catch {
          return null;
        }
      }),
    );
    const valid = loaded.filter(Boolean).map((quiz) => {
      const info = meta[String(quiz.id)] || {};
      return {
        ...quiz,
        title: info.titleOverride || quiz.title,
        sourceId: info.sourceId ?? null,
        sourceTitle: info.sourceTitle || quiz.title,
        createdAt: info.createdAt || quiz.createdAt,
        updatedAt: info.updatedAt || quiz.updatedAt,
      };
    });
    writeJson(QUIZ_IDS_KEY, valid.map((quiz) => quiz.id));
    return valid;
  }

  const createChat = useCallback(
    async (mode = 'full') => {
      if (!accessToken) return null;
      try {
        const chat = await chatsApi.createChat(accessToken, mode);
        setChats((current) => [chat, ...current]);
        setChatFocusId(chat.id);
        setTab('chat');
        return chat.id;
      } catch (error) {
        fail(error, 'Не удалось создать чат');
        return null;
      }
    },
    [accessToken, fail],
  );

  const deleteChat = useCallback(
    async (chatId) => {
      if (!accessToken) return false;
      try {
        await chatsApi.deleteChat(accessToken, chatId);
        setChats((current) => current.filter((chat) => chat.id !== chatId));
        setTypingChatId((current) => (current === chatId ? null : current));
        notify('Чат удалён', 'info');
        return true;
      } catch (error) {
        fail(error, 'Не удалось удалить чат');
        return false;
      }
    },
    [accessToken, fail, notify],
  );

  const clearChatFocus = useCallback(() => setChatFocusId(null), []);

  const sendMessage = useCallback(
    async (chatId, text, model = '', documentIds = []) => {
      const trimmed = text.trim();
      if ((!trimmed && documentIds.length === 0) || !accessToken) return;
      const content = trimmed || 'Проанализируй прикреплённый документ.';

      const tempUserId = uid('msg');
      const tempAssistantId = uid('msg');
      const now = new Date().toISOString();
      setChats((current) =>
        current.map((item) => {
          if (item.id !== chatId) return item;
          const attachedIds = new Set((item.documents || []).map((doc) => doc.id));
          const optimisticDocs = documentIds
            .filter((id) => !attachedIds.has(id))
            .map((id) => documents.find((doc) => doc.id === id))
            .filter(Boolean);
          return {
            ...item,
            title:
              item.title === 'Новый чат' ? makeTitle(content, 32) : item.title,
            updatedAt: now,
            documents: [...(item.documents || []), ...optimisticDocs],
            messages: [
              ...item.messages,
              { id: tempUserId, role: 'user', content, createdAt: now },
              {
                id: tempAssistantId,
                role: 'assistant',
                content: '',
                createdAt: now,
                streaming: true,
              },
            ],
          };
        }),
      );

      setTypingChatId(chatId);
      let streamed = '';
      try {
        await chatsApi.streamChatMessage(accessToken, chatId, content, {
          model,
          documentIds,
          onDelta: (delta) => {
            streamed += delta;
            setChats((current) =>
              current.map((item) =>
                item.id === chatId
                  ? {
                      ...item,
                      messages: item.messages.map((message) =>
                        message.id === tempAssistantId
                          ? { ...message, content: streamed }
                          : message,
                      ),
                    }
                  : item,
              ),
            );
          },
        });
        const [messages, chatDocuments] = await Promise.all([
          chatsApi.listMessages(accessToken, chatId),
          chatsApi.listChatDocuments(accessToken, chatId).catch(
            () => documents.filter((doc) => documentIds.includes(doc.id)),
          ),
        ]);
        setChats((current) =>
          current.map((item) =>
            item.id === chatId
              ? {
                  ...item,
                  title: titleFromMessages(messages),
                  updatedAt: messages.at(-1)?.createdAt || new Date().toISOString(),
                  messages,
                  documents: chatDocuments,
                }
              : item,
          ),
        );
      } catch (error) {
        setChats((current) =>
          current.map((item) =>
            item.id === chatId
              ? {
                  ...item,
                  messages: item.messages.filter(
                    (m) => m.id !== tempUserId && m.id !== tempAssistantId,
                  ),
                }
              : item,
          ),
        );
        fail(error, 'Не удалось получить ответ ассистента');
      } finally {
        setTypingChatId((current) => (current === chatId ? null : current));
      }
    },
    [accessToken, documents, fail],
  );

  const saveMessageAsNote = useCallback(
    async (chatId, messageId) => {
      if (!accessToken) return;
      const chat = chats.find((item) => item.id === chatId);
      const message = chat?.messages.find((item) => item.id === messageId);
      if (!chat || !message) return;
      if (notes.some((note) => Number(note.sourceMessageId) === Number(messageId))) {
        notify('Это сообщение уже сохранено в конспектах', 'info');
        return;
      }
      try {
        const saved = await notesApi.saveNoteFromMessage(
          accessToken,
          messageId,
          makeTitle(message.content, 48),
        );
        const subject = chat.title === 'Новый чат' ? 'Из чата' : chat.title;
        const subjects = { ...readNoteSubjects(), [String(saved.id)]: subject };
        writeJson(NOTE_SUBJECTS_KEY, subjects);
        setNotes((current) => [noteFromApi(saved, subjects), ...current]);
        notify('Сообщение сохранено в конспекты');
      } catch (error) {
        fail(error, 'Не удалось сохранить конспект');
      }
    },
    [accessToken, chats, fail, notes, notify],
  );

  const createNote = useCallback(
    async ({ title, content, subject }) => {
      if (!accessToken) return null;
      try {
        const saved = await notesApi.createNote(accessToken, {
          title: title.trim(),
          content: content.trim(),
        });
        const subjects = { ...readNoteSubjects(), [String(saved.id)]: subject?.trim() || 'Без темы' };
        writeJson(NOTE_SUBJECTS_KEY, subjects);
        const note = noteFromApi(saved, subjects);
        setNotes((current) => [note, ...current]);
        notify('Конспект создан');
        return note;
      } catch (error) {
        fail(error, 'Не удалось создать конспект');
        return null;
      }
    },
    [accessToken, fail, notify],
  );

  const updateNote = useCallback(
    async (id, { title, content, subject, version }) => {
      if (!accessToken) return null;
      const currentNote = notes.find((note) => note.id === id);
      try {
        const saved = await notesApi.updateNote(accessToken, id, {
          version: version ?? currentNote?.version ?? 1,
          title: title.trim(),
          content: content.trim(),
        });
        const subjects = { ...readNoteSubjects(), [String(saved.id)]: subject?.trim() || 'Без темы' };
        writeJson(NOTE_SUBJECTS_KEY, subjects);
        const note = noteFromApi(saved, subjects);
        setNotes((current) => current.map((item) => (item.id === id ? note : item)));
        notify('Конспект обновлён');
        return note;
      } catch (error) {
        fail(error, 'Не удалось обновить конспект');
        return null;
      }
    },
    [accessToken, fail, notes, notify],
  );

  const deleteNote = useCallback(
    async (id) => {
      if (!accessToken) return;
      const currentNote = notes.find((note) => note.id === id);
      try {
        await notesApi.deleteNote(accessToken, id, currentNote?.version);
        const subjects = readNoteSubjects();
        delete subjects[String(id)];
        writeJson(NOTE_SUBJECTS_KEY, subjects);
        setNotes((current) => current.filter((note) => note.id !== id));
        notify('Конспект удалён', 'info');
      } catch (error) {
        fail(error, 'Не удалось удалить конспект');
      }
    },
    [accessToken, fail, notes, notify],
  );

  const createGoal = useCallback(
    async ({ title, description, reminder, remindAt }) => {
      if (!accessToken) return null;
      const payload = {
        title: title.trim(),
        reminder: Boolean(reminder),
      };
      const cleanDescription = description?.trim();
      if (cleanDescription) payload.description = cleanDescription;
      if (reminder && remindAt) payload.remind_at = remindAt;

      try {
        const saved = await goalsApi.createGoal(accessToken, payload);
        setGoals((current) => [...current, saved]);
        notify('Цель создана');
        return saved;
      } catch (error) {
        fail(error, 'Не удалось создать цель');
        return null;
      }
    },
    [accessToken, fail, notify],
  );

  const updateGoal = useCallback(
    async (id, changes, successMessage = 'Цель обновлена') => {
      if (!accessToken) return null;

      const payload = {};
      if ('title' in changes) payload.title = changes.title.trim();
      if ('description' in changes) {
        payload.description = (changes.description || '').trim();
      }
      if ('completed' in changes) payload.completed = Boolean(changes.completed);
      if ('reminder' in changes) payload.reminder = Boolean(changes.reminder);
      if ('remindAt' in changes && changes.remindAt) {
        payload.remind_at = changes.remindAt;
      }

      try {
        const saved = await goalsApi.updateGoal(accessToken, id, payload);
        setGoals((current) => current.map((goal) => (goal.id === id ? saved : goal)));
        notify(successMessage);
        return saved;
      } catch (error) {
        fail(error, 'Не удалось обновить цель');
        return null;
      }
    },
    [accessToken, fail, notify],
  );

  const deleteGoal = useCallback(
    async (id) => {
      if (!accessToken) return;
      try {
        await goalsApi.deleteGoal(accessToken, id);
        setGoals((current) => current.filter((goal) => goal.id !== id));
        notify('Цель удалена', 'info');
      } catch (error) {
        fail(error, 'Не удалось удалить цель');
      }
    },
    [accessToken, fail, notify],
  );

  const saveTelegramChatId = useCallback(
    async (chatId) => {
      if (!accessToken) return null;
      try {
        const saved = await goalsApi.setTelegramChatId(accessToken, chatId);
        setTelegramChatId(saved);
        notify(
          saved ? 'Telegram для напоминаний подключён' : 'Telegram для напоминаний отключён',
          saved ? 'success' : 'info',
        );
        return saved;
      } catch (error) {
        fail(error, 'Не удалось сохранить Telegram chat ID');
        return null;
      }
    },
    [accessToken, fail, notify],
  );

  const requestTelegramVerification = useCallback(
    async (telegramId) => {
      if (!accessToken) return null;
      try {
        const verification = await goalsApi.requestTelegramVerification(
          accessToken,
          telegramId,
        );
        return verification;
      } catch (error) {
        fail(error, 'Не удалось получить код подтверждения Telegram');
        return null;
      }
    },
    [accessToken, fail],
  );

  const refreshTelegramChatId = useCallback(async () => {
    if (!accessToken) return null;
    try {
      const saved = await goalsApi.getTelegramChatId(accessToken);
      setTelegramChatId(saved);
      return saved;
    } catch {
      return null;
    }
  }, [accessToken]);

  const startQuizFromNote = useCallback((note) => {
    setQuizPreset({ sourceType: 'note', sourceId: note.id, title: note.title });
    setTab('quizzes');
  }, []);

  const startQuizFromDocument = useCallback((document) => {
    setQuizPreset({ sourceType: 'document', sourceId: document.id, title: document.filename });
    setTab('quizzes');
  }, []);

  const clearQuizPreset = useCallback(() => setQuizPreset(null), []);

  const createQuiz = useCallback(
    async ({ sourceType, sourceId, questionCount, title, model }) => {
      if (!accessToken) return null;
      const source =
        sourceType === 'note'
          ? notes.find((note) => note.id === sourceId)
          : documents.find((document) => document.id === sourceId);
      const sourceTitle = title?.trim() || source?.title || source?.filename || 'Новый квиз';
      const payload = {
        question_count: Number(questionCount) || 5,
        ...(model?.trim() ? { model: model.trim() } : {}),
        ...(sourceType === 'note'
          ? { note_id: Number(sourceId) }
          : { document_id: Number(sourceId) }),
      };

      try {
        notify('Генерируем квиз — это займёт пару секунд', 'info');
        const generated = await quizzesApi.generateQuiz(accessToken, payload);
        const now = new Date().toISOString();
        const quiz = {
          ...generated,
          title: title?.trim() || generated.title,
          sourceId: Number(sourceId),
          sourceTitle: source?.title || source?.filename || sourceTitle,
          createdAt: now,
          updatedAt: now,
        };
        const meta = readJson(QUIZ_META_KEY, {});
        meta[String(quiz.id)] = {
          titleOverride: title?.trim() || '',
          sourceId: quiz.sourceId,
          sourceTitle: quiz.sourceTitle,
          createdAt: now,
          updatedAt: now,
        };
        writeJson(QUIZ_META_KEY, meta);
        const ids = readJson(QUIZ_IDS_KEY, []);
        if (!ids.includes(quiz.id)) writeJson(QUIZ_IDS_KEY, [quiz.id, ...ids]);
        setQuizzes((current) => [quiz, ...current.filter((item) => item.id !== quiz.id)]);
        notify(`Квиз «${quiz.title}» готов`);
        return quiz;
      } catch (error) {
        fail(error, 'Не удалось сгенерировать квиз');
        throw error;
      }
    },
    [accessToken, documents, fail, notes, notify],
  );

  const deleteQuiz = useCallback(
    (id) => {
      setQuizzes((current) => current.filter((quiz) => quiz.id !== id));
      const ids = readJson(QUIZ_IDS_KEY, []).filter((item) => item !== id);
      writeJson(QUIZ_IDS_KEY, ids);
      const meta = readJson(QUIZ_META_KEY, {});
      delete meta[String(id)];
      writeJson(QUIZ_META_KEY, meta);
      notify('Квиз скрыт из списка', 'info');
    },
    [notify],
  );

  const uploadDocument = useCallback(
    async (file) => {
      if (!file || !accessToken) return null;
      try {
        notify('Загружаем документ…', 'info');
        const document = await documentsApi.uploadDocument(accessToken, file);
        const ids = readJson(DOC_IDS_KEY, []);
        if (!ids.includes(document.id)) writeJson(DOC_IDS_KEY, [document.id, ...ids]);
        setDocuments((current) => [document, ...current.filter((item) => item.id !== document.id)]);
        notify('Документ обработан');
        return document;
      } catch (error) {
        fail(error, 'Не удалось загрузить документ');
        return null;
      }
    },
    [accessToken, fail, notify],
  );

  const deleteDocument = useCallback(
    async (id) => {
      if (!accessToken) return;
      try {
        await documentsApi.deleteDocument(accessToken, id);
        writeJson(DOC_IDS_KEY, readJson(DOC_IDS_KEY, []).filter((item) => item !== id));
        setDocuments((current) => current.filter((document) => document.id !== id));
        notify('Документ удалён', 'info');
      } catch (error) {
        fail(error, 'Не удалось удалить документ');
      }
    },
    [accessToken, fail, notify],
  );

  const startQuizAttempt = useCallback(
    async (quizId) => {
      if (!accessToken) return null;
      try {
        return await quizzesApi.startAttempt(accessToken, quizId);
      } catch (error) {
        fail(error, 'Не удалось начать попытку');
        return null;
      }
    },
    [accessToken, fail],
  );

  const submitQuizAttempt = useCallback(
    async (attemptId, quiz, answers) => {
      if (!accessToken) throw new Error('unauthorized');

      for (const question of quiz.questions) {
        const answer = answers[question.id];
        const isShort = question.type === 'short_answer';
        const selected = Array.isArray(answer) ? answer : [];
        if (isShort && !(typeof answer === 'string' && answer.trim())) continue;
        if (!isShort && selected.length === 0) continue;
        await quizzesApi.submitAnswer(accessToken, attemptId, {
          question_id: question.id,
          selected_option_ids: isShort ? [] : selected,
          text_answer: isShort ? answer.trim() : '',
        });
      }

      const submitted = await quizzesApi.submitAttempt(accessToken, attemptId);
      const now = new Date().toISOString();
      const attempt = {
        ...submitted.attempt,
        quizTitle: quiz.title,
        difficulty: quiz.difficulty,
        finishedAt: submitted.attempt.finishedAt || now,
      };
      const results = submitted.questions.map((graded) => {
        const answer = answers[graded.questionId];
        const selected = Array.isArray(answer) ? [...answer].sort() : [];
        const correctOptions = graded.options.filter((option) => option.isCorrect);
        return {
          questionId: graded.questionId,
          correct: graded.correct,
          pointsAwarded: graded.pointsAwarded,
          selectedOptionIds: selected,
          textAnswer: typeof answer === 'string' ? answer : null,
          correctOptionIds: correctOptions.map((option) => option.id),
          correctText: correctOptions[0]?.text || '',
          explanation: null,
        };
      });

      setQuizzes((current) =>
        current.map((item) =>
          item.id === quiz.id
            ? {
                ...item,
                attemptsCount: (item.attemptsCount || 0) + 1,
                bestScore: Math.max(item.bestScore || 0, attempt.scorePercent),
                updatedAt: now,
              }
            : item,
        ),
      );
      setAttempts((current) => [attempt, ...current.filter((item) => item.id !== attempt.id)]);
      setActivity((current) =>
        current.map((item, index) =>
          index === current.length - 1 ? { ...item, value: item.value + 1 } : item,
        ),
      );
      setLeaderboard((current) => {
        const existing = current.find((user) => user.id === 'me');
        if (!existing) {
          return [
            ...current,
            {
              ...initialCurrentUser,
              weekPoints: attempt.earnedPoints,
              monthPoints: attempt.earnedPoints,
              allPoints: attempt.earnedPoints,
              quizzes: 1,
              accuracy: attempt.scorePercent,
              streak: 1,
              level: Math.max(1, Math.round(attempt.earnedPoints / 800)),
            },
          ];
        }
        return current.map((user) => {
          if (user.id !== 'me') return user;
          const allPoints = user.allPoints + attempt.earnedPoints;
          return {
            ...user,
            weekPoints: user.weekPoints + attempt.earnedPoints,
            monthPoints: user.monthPoints + attempt.earnedPoints,
            allPoints,
            quizzes: user.quizzes + 1,
            accuracy: Math.round(
              (user.accuracy * user.quizzes + attempt.scorePercent) / (user.quizzes + 1),
            ),
            level: Math.max(1, Math.round(allPoints / 800)),
          };
        });
      });

      notify(`Квиз завершён: ${attempt.scorePercent}%`);
      return { ...attempt, results };
    },
    [accessToken, notify],
  );

  const currentUser = useMemo(() => {
    const me = leaderboard.find((user) => user.id === 'me');
    return { ...initialCurrentUser, ...me };
  }, [leaderboard]);

  const stats = useMemo(() => {
    const totalAttempts = attempts.length;
    const averageScore = totalAttempts
      ? Math.round(attempts.reduce((sum, attempt) => sum + attempt.scorePercent, 0) / totalAttempts)
      : 0;
    const bestScore = totalAttempts
      ? Math.max(...attempts.map((attempt) => attempt.scorePercent))
      : 0;
    const notesFromChat = notes.filter((note) => note.source === 'message').length;
    const readyQuizzes = quizzes.filter((quiz) => quiz.status === 'ready').length;
    const pendingQuizzes = quizzes.filter((quiz) => quiz.status === 'pending').length;

    const difficultyStats = [
      { key: 'easy', label: 'Лёгкие', color: 'green' },
      { key: 'medium', label: 'Средние', color: 'yellow' },
      { key: 'hard', label: 'Сложные', color: 'red' },
    ].map((item) => {
      const list = attempts.filter((attempt) => attempt.difficulty === item.key);
      const average = list.length
        ? Math.round(list.reduce((sum, attempt) => sum + attempt.scorePercent, 0) / list.length)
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
      weeklyGoal: { done: Math.min(weekAttempts, 5), target: 5 },
    };
  }, [attempts, documents.length, notes, quizzes]);

  const value = useMemo(
    () => ({
      theme,
      tab,
      chats,
      notes,
      goals,
      telegramChatId,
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
      deleteChat,
      clearChatFocus,
      sendMessage,
      saveMessageAsNote,
      createNote,
      updateNote,
      deleteNote,
      createGoal,
      updateGoal,
      deleteGoal,
      saveTelegramChatId,
      requestTelegramVerification,
      refreshTelegramChatId,
      startQuizFromNote,
      startQuizFromDocument,
      clearQuizPreset,
      createQuiz,
      deleteQuiz,
      uploadDocument,
      deleteDocument,
      startQuizAttempt,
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
      deleteChat,
      deleteDocument,
      deleteNote,
      deleteQuiz,
      dismissToast,
      documents,
      leaderboard,
      notes,
      goals,
      telegramChatId,
      notify,
      quizPreset,
      quizzes,
      refreshTelegramChatId,
      requestTelegramVerification,
      saveMessageAsNote,
      saveTelegramChatId,
      sendMessage,
      startQuizAttempt,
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
      updateGoal,
      deleteGoal,
      createGoal,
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

function applyAttemptStats(quizzes, attempts) {
  return quizzes.map((quiz) => {
    const related = attempts.filter((attempt) => attempt.quizId === quiz.id);
    return {
      ...quiz,
      attemptsCount: related.length,
      bestScore: related.length
        ? Math.max(...related.map((attempt) => attempt.scorePercent))
        : null,
    };
  });
}
