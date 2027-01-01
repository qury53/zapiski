import { useEffect, useMemo, useRef, useState } from 'react';
import {
  ArrowLeft,
  BookmarkPlus,
  Check,
  FileText,
  MessageSquare,
  Paperclip,
  Plus,
  Search,
  Send,
  Sparkles,
  Trash2,
  UploadCloud,
  User,
  X,
} from 'lucide-react';
import Badge from '../components/Badge.jsx';
import EmptyState from '../components/EmptyState.jsx';
import Markdown from '../components/Markdown.jsx';
import ModelPicker from '../components/ModelPicker.jsx';
import { useApp } from '../context/AppContext.jsx';
import { cn, formatBytes, formatRelative, formatTime, plural } from '../utils/format.js';
import { readChatModels, saveChatModel } from '../utils/models.js';

const MAX_CHAT_DOCUMENTS = 5;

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
    deleteChat,
    typingChatId,
    sendMessage,
    saveMessageAsNote,
    chatFocusId,
    clearChatFocus,
    notes,
    uploadDocument,
    notify,
  } = useApp();

  const [selectedId, setSelectedId] = useState(chats[0]?.id ?? null);
  const [query, setQuery] = useState('');
  const [draft, setDraft] = useState('');
  const [pendingDocuments, setPendingDocuments] = useState([]);
  const [uploadingDocument, setUploadingDocument] = useState(false);
  const [dragActive, setDragActive] = useState(false);
  const [mobileThreadOpen, setMobileThreadOpen] = useState(false);
  const [chatModels, setChatModels] = useState(readChatModels);
  const messagesEndRef = useRef(null);
  const fileInputRef = useRef(null);
  const dragDepthRef = useRef(0);

  const selectedChat = useMemo(
    () => chats.find((chat) => chat.id === selectedId) ?? chats[0] ?? null,
    [chats, selectedId],
  );

  const chatModel = selectedChat ? chatModels[selectedChat.id] || '' : '';
  const attachedDocuments = selectedChat?.documents || [];
  const attachmentCount = attachedDocuments.length + pendingDocuments.length;

  useEffect(() => {
    setPendingDocuments([]);
    dragDepthRef.current = 0;
    setDragActive(false);
  }, [selectedId]);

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
  const canAcceptDrop = Boolean(selectedChat) && !isTyping && !uploadingDocument;

  const handleSend = (value = draft) => {
    if (!selectedChat || isTyping || uploadingDocument) return;
    const text = value.trim();
    if (!text && pendingDocuments.length === 0) return;
    const documentIds = pendingDocuments.map((document) => document.id);
    sendMessage(
      selectedChat.id,
      text || 'Проанализируй прикреплённый документ.',
      chatModel,
      documentIds,
    );
    setDraft('');
    setPendingDocuments([]);
  };

  const handleKeyDown = (event) => {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      handleSend();
    }
  };

  const attachDocument = async (file) => {
    if (!file || uploadingDocument) return;

    const isPdf =
      file.type === 'application/pdf' || /\.pdf$/i.test(file.name);
    if (!isPdf) {
      notify('Можно прикреплять только PDF-файлы', 'error');
      return;
    }

    if (attachmentCount >= MAX_CHAT_DOCUMENTS) {
      notify(
        `К чату можно прикрепить не больше ${MAX_CHAT_DOCUMENTS} документов`,
        'error',
      );
      return;
    }

    setUploadingDocument(true);
    try {
      const document = await uploadDocument(file);
      if (document) {
        setPendingDocuments((current) =>
          current.some((item) => item.id === document.id)
            ? current
            : [...current, document],
        );
      }
    } finally {
      setUploadingDocument(false);
    }
  };

  const handleFileChange = async (event) => {
    const file = event.target.files?.[0];
    event.target.value = '';
    if (!file || uploadingDocument || isTyping) return;
    await attachDocument(file);
  };

  const hasDraggedFiles = (event) =>
    Array.from(event.dataTransfer?.types || []).includes('Files');

  const handleDragEnter = (event) => {
    if (!hasDraggedFiles(event)) return;
    event.preventDefault();
    if (!selectedChat) return;
    dragDepthRef.current += 1;
    setDragActive(true);
  };

  const handleDragOver = (event) => {
    if (!hasDraggedFiles(event)) return;
    event.preventDefault();
    if (!selectedChat) return;
    event.dataTransfer.dropEffect = canAcceptDrop ? 'copy' : 'none';
  };

  const handleDragLeave = () => {
    if (dragDepthRef.current === 0) return;
    dragDepthRef.current -= 1;
    if (dragDepthRef.current === 0) setDragActive(false);
  };

  const handleDrop = async (event) => {
    if (!hasDraggedFiles(event)) return;
    event.preventDefault();
    dragDepthRef.current = 0;
    setDragActive(false);

    const files = Array.from(event.dataTransfer?.files || []);
    const file = files[0];
    if (!file || !selectedChat) return;

    if (isTyping || uploadingDocument) {
      notify('Дождитесь завершения текущего действия', 'info');
      return;
    }
    if (files.length > 1) {
      notify('Можно прикрепить один документ за раз', 'info');
    }
    await attachDocument(file);
  };

  const removePendingDocument = (id) => {
    setPendingDocuments((current) =>
      current.filter((document) => document.id !== id),
    );
  };

  const handleNewChat = async () => {
    const id = await createChat('full');
    if (id) {
      setSelectedId(id);
      setMobileThreadOpen(true);
    }
  };

  const handleDeleteChat = async (chat) => {
    if (typingChatId === chat.id) return;
    if (!window.confirm(`Удалить чат «${chat.title}»?`)) return;
    await deleteChat(chat.id);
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
              <div className="chat-item-wrap" key={chat.id}>
                <button
                  type="button"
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
                <button
                  type="button"
                  className="icon-btn icon-btn-sm icon-btn-danger chat-delete"
                  onClick={() => handleDeleteChat(chat)}
                  disabled={typingChatId === chat.id}
                  title={
                    typingChatId === chat.id
                      ? 'Нельзя удалить чат, пока ассистент отвечает'
                      : 'Удалить чат'
                  }
                  aria-label={`Удалить чат «${chat.title}»`}
                >
                  <Trash2 size={15} />
                </button>
              </div>
            );
          })}

          {filteredChats.length === 0 && (
            <div className="chat-list-empty">Ничего не найдено</div>
          )}
        </div>
      </aside>

      <section
        className={cn('chat-thread card', dragActive && 'drag-over')}
        onDragEnter={handleDragEnter}
        onDragOver={handleDragOver}
        onDragLeave={handleDragLeave}
        onDrop={handleDrop}
      >
        {dragActive && (
          <div className="chat-drop-overlay" aria-hidden="true">
            <span className="chat-drop-icon">
              <UploadCloud size={26} />
            </span>
            <strong>
              {canAcceptDrop
                ? 'Отпустите PDF, чтобы прикрепить'
                : 'Дождитесь завершения текущего действия'}
            </strong>
            <span>
              {canAcceptDrop
                ? 'Документ появится в поле ввода'
                : 'Загрузка станет доступна чуть позже'}
            </span>
          </div>
        )}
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
              {(pendingDocuments.length > 0 || uploadingDocument) && (
                <div className="composer-attachments">
                  {pendingDocuments.map((document) => (
                    <span
                      className="attachment-chip pending"
                      key={`pending-${document.id}`}
                      title={`${document.filename} · ${formatBytes(document.sizeBytes)}`}
                    >
                      <FileText size={14} />
                      <span>{document.filename}</span>
                      <button
                        type="button"
                        onClick={() => removePendingDocument(document.id)}
                        aria-label={`Убрать ${document.filename}`}
                        title="Убрать из вложения"
                      >
                        <X size={12} />
                      </button>
                    </span>
                  ))}
                  {uploadingDocument && (
                    <span className="attachment-chip uploading">
                      <FileText size={14} />
                      <span>Обрабатываем PDF…</span>
                    </span>
                  )}
                </div>
              )}
              <div className="composer">
                <input
                  ref={fileInputRef}
                  type="file"
                  accept="application/pdf,.pdf"
                  hidden
                  onChange={handleFileChange}
                />
                <button
                  type="button"
                  className="icon-btn composer-attach-btn"
                  onClick={() => fileInputRef.current?.click()}
                  disabled={
                    uploadingDocument ||
                    isTyping ||
                    attachmentCount >= MAX_CHAT_DOCUMENTS
                  }
                  aria-label="Прикрепить PDF"
                  title={
                    attachmentCount >= MAX_CHAT_DOCUMENTS
                      ? `Можно прикрепить не больше ${MAX_CHAT_DOCUMENTS} PDF`
                      : 'Прикрепить PDF'
                  }
                >
                  <Paperclip size={18} />
                </button>
                <textarea
                  value={draft}
                  onChange={(event) => setDraft(event.target.value)}
                  onKeyDown={handleKeyDown}
                  placeholder={
                    pendingDocuments.length > 0
                      ? 'Добавьте вопрос к документу…'
                      : 'Спросите что-нибудь о теме…'
                  }
                  rows={1}
                />
                <button
                  className="send-btn"
                  onClick={() => handleSend()}
                  disabled={
                    (!draft.trim() && pendingDocuments.length === 0) ||
                    isTyping ||
                    uploadingDocument
                  }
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
