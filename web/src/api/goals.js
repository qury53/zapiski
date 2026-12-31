import { apiRequest } from './client.js';

export async function listGoals(token) {
  const data = await apiRequest('/goals', { token });
  return (data?.goals || []).map(mapGoal);
}

export async function createGoal(token, payload) {
  const data = await apiRequest('/goals', {
    method: 'POST',
    token,
    body: payload,
  });
  return mapGoal(data);
}

export async function getGoal(token, id) {
  const data = await apiRequest(`/goals/${id}`, { token });
  return mapGoal(data);
}

export async function updateGoal(token, id, payload) {
  const data = await apiRequest(`/goals/${id}`, {
    method: 'PATCH',
    token,
    body: payload,
  });
  return mapGoal(data);
}

export async function deleteGoal(token, id) {
  await apiRequest(`/goals/${id}`, { method: 'DELETE', token });
}

export async function getTelegramChatId(token) {
  const data = await apiRequest('/goals/telegram', { token });
  return data?.telegram_chat_id ?? null;
}

export async function setTelegramChatId(token, chatId) {
  const data = await apiRequest('/goals/telegram', {
    method: 'PUT',
    token,
    body: { telegram_chat_id: chatId },
  });
  return data?.telegram_chat_id ?? null;
}

export async function requestTelegramVerification(token, telegramId) {
  const data = await apiRequest('/goals/telegram/verification', {
    method: 'POST',
    token,
    body: { telegram_id: telegramId },
  });
  return {
    code: data?.code || '',
    expiresAt: data?.expires_at ?? null,
  };
}

export function mapGoal(goal) {
  return {
    id: goal.id,
    version: goal.version || 1,
    parentId: goal.parent_id ?? null,
    title: goal.title || '',
    description: goal.description ?? '',
    completed: Boolean(goal.completed),
    reminder: Boolean(goal.reminder),
    remindAt: goal.remind_at ?? null,
    createdAt: goal.created_at,
    updatedAt: goal.updated_at,
  };
}
