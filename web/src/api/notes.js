import { apiRequest } from './client.js';

export async function listNotes(token) {
  const data = await apiRequest('/notes', { token });
  return (data?.notes || []).map(mapNote);
}

export async function createNote(token, payload) {
  const data = await apiRequest('/notes', { method: 'POST', token, body: payload });
  return mapNote(data);
}

export async function updateNote(token, id, payload) {
  const data = await apiRequest(`/notes/${id}`, { method: 'PUT', token, body: payload });
  return mapNote(data);
}

export async function deleteNote(token, id, version) {
  const query = version ? `?version=${version}` : '';
  await apiRequest(`/notes/${id}${query}`, { method: 'DELETE', token });
}

export async function saveNoteFromMessage(token, messageId, title) {
  const data = await apiRequest('/notes/from-message', {
    method: 'POST',
    token,
    body: { message_id: messageId, ...(title ? { title } : {}) },
  });
  return mapNote(data);
}

export function mapNote(note) {
  return {
    id: note.id,
    title: note.title,
    content: note.content,
    source: note.source || 'manual',
    chatId: note.chat_id ?? null,
    sourceMessageId: note.source_message_id ?? null,
    subject: 'Без темы',
    version: note.version || 1,
    createdAt: note.created_at,
    updatedAt: note.updated_at,
  };
}
