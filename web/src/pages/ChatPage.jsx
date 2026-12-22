import { useEffect, useMemo, useRef, useState } from 'react';
import {
  ArrowLeft,
  BookmarkPlus,
  Check,
  MessageSquare,
  Plus,
  Search,
  Send,
  Sparkles,
  User,
} from 'lucide-react';
import Badge from '../components/Badge.jsx';
import EmptyState from '../components/EmptyState.jsx';
import Markdown from '../components/Markdown.jsx';
import ModelPicker from '../components/ModelPicker.jsx';
import { useApp } from '../context/AppContext.jsx';
import { cn, formatRelative, formatTime, plural } from '../utils/format.js';
import { readChatModels, saveChatModel } from '../utils/models.js';

const quickPrompts = [
  'Объясни тему простыми словами',
  'Составь конспект по теме',
  'Сделай план подготовки',
  'Проверь моё понимание',
];

export default function ChatPage() {
  const {
    chats,
    createChat,
    typingChatId,
    sendMessage,
    saveMessageAsNote,
    chatFocusId,
    clearChatFocus,
    notes,
  } = useApp();

  const [selectedId, setSelectedId] = useState(chats[0]?.id ?? null);
  const [query, setQuery] = useState('');
  const [draft, setDraft] = useState('');
  const [mobileThreadOpen, setMobileThreadOpen] = useState(false);
  const [chatModels, setChatModels] = useState(readChatModels);
  const messagesEndRef = useRef(null);

  const selectedChat = useMemo(
    () => chats.find((chat) => chat.id === selectedId) ?? chats[0] ?? null,
    [chats, selectedId],
  );

  const chatModel = selectedChat ? chatModels[selectedChat.id] || '' : '';

  const handleModelChange = (model) => {
    if (!selectedChat) return;
    setChatModels(saveChatModel(selectedChat.id, model));
  };

  useEffect(() => {
    if (chats.length === 0) {
      setSelectedId(null);
      return;
    }
    if (!chats.some((chat) => chat.id === selectedId)) {
      setSelectedId(chats[0].id);
    }
  }, [chats, selectedId]);

  useEffect(() => {
    if (!chatFocusId) return;
    setSelectedId(chatFocusId);
    setMobileThreadOpen(true);
    clearChatFocus();
  }, [chatFocusId, clearChatFocus]);

  const lastMessageLength = selectedChat?.messages.at(-1)?.content.length ?? 0;

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth', block: 'end' });
  }, [selectedChat?.id, selectedChat?.messages.length, typingChatId, lastMessageLength]);

  const filteredChats = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    if (!normalized) return chats;
    return chats.filter((chat) => {
      const lastMessage = chat.messages.at(-1)?.content ?? '';
      return `${chat.title} ${lastMessage}`.toLowerCase().includes(normalized);
    });
  }, [chats, query]);

  const isTyping = typingChatId === selectedChat?.id;

  const handleSend = (value = draft) => {
    if (!selectedChat || !value.trim() || isTyping) return;
    sendMessage(selectedChat.id, value, chatModel);
    setDraft('');
  };

  const handleKeyDown = (event) => {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      handleSend();
    }
  };

  const handleNewChat = async () => {
    const id = await createChat('full');
    if (id) {
      setSelectedId(id);
      setMobileThreadOpen(true);
    }
  };

  return (
    <div className={cn('chat-layout', mobileThreadOpen && 'thread-open')}>
      <aside className="chat-list-panel card">
        <div className="chat-list-head">
          <div className="chat-list-title">
            <div>
              <span className="section-label">Диалоги</span>
              <h2>
                {chats.length} {plural(chats.length, ['чат', 'чата', 'чатов'])}
              </h2>
            </div>
            <button
              className="icon-btn icon-btn-accent"
              onClick={handleNewChat}
              aria-label="Создать чат"
              title="Создать чат"
            >
              <Plus size={18} />
            </button>
          </div>
          <label className="search-field search-field-sm">
            <Search size={16} />
            <input
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Поиск по чатам"
            />
          </label>
        </div>

        <div className="chat-list">
          {filteredChats.map((chat) => {
            const lastMessage = chat.messages.at(-1);
            return (
              <button
                key={chat.id}
                className={cn('chat-item', chat.id === selectedChat?.id && 'active')}
                onClick={() => {
                  setSelectedId(chat.id);
                  setMobileThreadOpen(true);
                }}
              >
                <span className="chat-avatar">
                  <MessageSquare size={17} />
                </span>
                <span className="chat-item-main">
                  <span className="chat-item-top">
                    <span>{chat.title}</span>
                    <time>{formatRelative(chat.updatedAt)}</time>
                  </span>
                  <span className="chat-item-preview">
                    {lastMessage?.content || 'Начните новый диалог'}
                  </span>
                </span>
              </button>
            );
          })}

          {filteredChats.length === 0 && (
            <div className="chat-list-empty">Ничего не найдено</div>
          )}
        </div>
      </aside>

      <section className="chat-thread card">
        {selectedChat ? (
          <>
            <header className="thread-head">
              <button
                className="icon-btn back-btn"
                onClick={() => setMobileThreadOpen(false)}
                aria-label="К списку чатов"
              >
                <ArrowLeft size={18} />
              </button>
              <span className="thread-avatar">
                <Sparkles size={19} />
              </span>
              <div className="thread-heading">
                <h2>{selectedChat.title}</h2>
                <div className="thread-meta">
                  <Badge
                    variant={selectedChat.mode === 'full' ? 'accent' : 'neutral'}
                    dot
                  >
                    {selectedChat.mode === 'full' ? 'Полный режим' : 'Поддержка'}
                  </Badge>
                  <span>
                    {selectedChat.messages.length}{' '}
                    {plural(selectedChat.messages.length, [
                      'сообщение',
                      'сообщения',
                      'сообщений',
                    ])}
                  </span>
                </div>
              </div>
              <button className="btn btn-secondary btn-sm" onClick={handleNewChat}>
                <Plus size={16} />
                <span>Новый</span>
              </button>
            </header>

            <div className="messages">
              {selectedChat.messages.length === 0 && (
                <div className="chat-welcome">
                  <div className="chat-welcome-icon">
                    <Sparkles size={28} />
                  </div>
                  <h2>С чего начнём?</h2>
                  <p>
                    Задайте вопрос, попросите объяснить тему или сразу собрать
                    конспект. Ответы можно сохранять в базу знаний.
                  </p>
                  <div className="quick-prompts">
                    {quickPrompts.map((prompt) => (
                      <button
                        key={prompt}
                        className="prompt-chip"
                        onClick={() => handleSend(prompt)}
                      >
                        {prompt}
                      </button>
                    ))}
                  </div>
                </div>
              )}

              {selectedChat.messages.map((message) => {
                const isAssistant = message.role === 'assistant';
                const isWaiting = isAssistant && message.streaming && !message.content;
                const noteSaved =
                  isAssistant &&
                  !message.streaming &&
                  notes.some(
                    (note) => Number(note.sourceMessageId) === Number(message.id),
                  );
                return (
                <article
                  key={message.id}
                  className={cn('message', message.role === 'user' && 'user')}
                >
                  <span className="message-avatar">
                    {isAssistant ? (
                      <Sparkles size={16} />
                    ) : (
                      <User size={16} />
                    )}
                  </span>
                  <div className="message-body">
                    <div className="message-meta">
                      <strong>{isAssistant ? 'Записки AI' : 'Вы'}</strong>
                      {isWaiting ? (
                        <span>печатает…</span>
                      ) : (
                        <time>{formatTime(message.createdAt)}</time>
                      )}
                    </div>
                    {isWaiting ? (
                      <div className="typing" aria-label="Ассистент печатает">
                        <span />
                        <span />
                        <span />
                      </div>
                    ) : (
                      <div
                        className={cn(
                          'message-bubble',
                          isAssistant && 'markdown-bubble',
                        )}
                      >
                        {isAssistant ? (
                          <Markdown>{message.content}</Markdown>
                        ) : (
                          message.content
                        )}
                      </div>
                    )}
                    {isAssistant && !message.streaming && (
                      <button
                        className={cn(
                          'message-action',
                          noteSaved && 'saved',
                        )}
                        onClick={() =>
                          saveMessageAsNote(selectedChat.id, message.id)
                        }
                        disabled={noteSaved}
                      >
                        {noteSaved ? (
                          <Check size={14} />
                        ) : (
                          <BookmarkPlus size={14} />
                        )}
                        {noteSaved
                          ? 'Сохранено в конспектах'
                          : 'Сохранить в конспект'}
                      </button>
                    )}
                  </div>
                </article>
                );
              })}

              <div ref={messagesEndRef} />
            </div>

            <div className="composer-wrap">
              <div className="composer">
                <textarea
                  value={draft}
                  onChange={(event) => setDraft(event.target.value)}
                  onKeyDown={handleKeyDown}
                  placeholder="Спросите что-нибудь о теме…"
                  rows={1}
                />
                <button
                  className="send-btn"
                  onClick={() => handleSend()}
                  disabled={!draft.trim() || isTyping}
                  aria-label="Отправить сообщение"
                >
                  <Send size={18} />
                </button>
              </div>
              <div className="composer-hint">
                <span>Enter — отправить, Shift + Enter — новая строка</span>
                <ModelPicker
                  compact
                  value={chatModel}
                  onChange={handleModelChange}
                />
              </div>
            </div>
          </>
        ) : (
          <EmptyState
            icon={MessageSquare}
            title="Начните первый диалог"
            description="Создайте чат, чтобы задать вопрос AI-наставнику."
            action={
              <button className="btn btn-primary" onClick={handleNewChat}>
                <Plus size={17} />
                Новый чат
              </button>
            }
          />
        )}
      </section>
    </div>
  );
}
