import { apiRequest } from './client.js';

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

export async function sendChatMessage(token, chatId, content) {
  return apiRequest(`/chats/${chatId}/messages`, {
    method: 'POST',
    token,
    body: { content },
  });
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
