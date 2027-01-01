import { ApiError, apiRequest } from './client.js';
import { mapDocument } from './documents.js';

export async function createChat(token, mode = 'full') {
  const data = await apiRequest('/chats', { method: 'POST', token, body: { mode } });
  return mapChat(data);
}

export async function listChats(token) {
  const data = await apiRequest('/chats', { token });
  return (data?.chats || []).map(mapChat);
}

export async function listMessages(token, chatId) {
  const data = await apiRequest(`/chats/${chatId}/messages`, { token });
  return (data?.messages || []).map(mapMessage);
}

export async function listChatDocuments(token, chatId) {
  const data = await apiRequest(`/chats/${chatId}/documents`, { token });
  return (data?.documents || []).map(mapDocument);
}

export async function sendChatMessage(token, chatId, content, model = '', documentIds = []) {
  const body = { content };
  if (model) body.model = model;
  if (documentIds.length > 0) body.document_ids = documentIds;
  return apiRequest(`/chats/${chatId}/messages`, {
    method: 'POST',
    token,
    body,
  });
}

// Отправляет сообщение и читает потоковый SSE-ответ.
// onDelta вызывается для каждой порции текста, результат — финальное событие done.
export async function streamChatMessage(
  token,
  chatId,
  content,
  { onDelta, signal, model = '', documentIds = [] } = {},
) {
  const body = { content };
  if (model) body.model = model;
  if (documentIds.length > 0) body.document_ids = documentIds;

  const response = await fetch(`/api/v1/chats/${chatId}/messages`, {
    method: 'POST',
    credentials: 'include',
    signal,
    headers: {
      'Content-Type': 'application/json',
      Accept: 'text/event-stream',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify(body),
  });

  if (!response.ok) {
    const text = await response.text();
    let payload = null;
    if (text) {
      try {
        payload = JSON.parse(text);
      } catch {
        payload = { message: text };
      }
    }
    throw new ApiError(
      payload?.message || payload?.error || `HTTP ${response.status}`,
      response.status,
      payload,
    );
  }

  if (!response.body) {
    throw new ApiError('Браузер не поддерживает потоковый ответ', response.status, null);
  }

  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffer = '';
  let result = null;

  const handleEvent = (rawEvent) => {
    for (const line of rawEvent.split('\n')) {
      if (!line.startsWith('data:')) continue;
      const data = line.slice(5).trim();
      if (!data) continue;

      let event;
      try {
        event = JSON.parse(data);
      } catch {
        continue;
      }

      if (event.error) {
        throw new ApiError(event.error, response.status, event);
      }
      if (event.done) {
        result = event;
        continue;
      }
      if (event.content) {
        onDelta?.(event.content);
      }
    }
  };

  try {
    while (true) {
      const { value, done } = await reader.read();
      if (done) break;

      buffer += decoder.decode(value, { stream: true }).replace(/\r\n/g, '\n');

      let index;
      while ((index = buffer.indexOf('\n\n')) !== -1) {
        const rawEvent = buffer.slice(0, index);
        buffer = buffer.slice(index + 2);
        handleEvent(rawEvent);
      }
    }

    buffer += decoder.decode().replace(/\r\n/g, '\n');
    if (buffer.trim()) {
      handleEvent(buffer);
    }
  } finally {
    reader.releaseLock?.();
  }

  return result;
}

export async function deleteChat(token, chatId) {
  await apiRequest(`/chats/${chatId}`, { method: 'DELETE', token });
}

export function mapChat(chat) {
  return {
    id: chat.id,
    title: 'Новый чат',
    mode: chat.mode || 'full',
    version: chat.version || 1,
    createdAt: chat.created_at,
    updatedAt: chat.updated_at,
    messages: [],
    documents: [],
  };
}

export function mapMessage(message) {
  return {
    id: message.id,
    chatId: message.chat_id,
    role: message.role,
    content: message.content,
    createdAt: message.created_at,
  };
}
