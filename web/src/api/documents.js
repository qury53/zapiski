import { apiRequest } from './client.js';

export async function uploadDocument(token, file) {
  const form = new FormData();
  form.append(
    'meta',
    new Blob(
      [JSON.stringify({ filename: file.name, mime_type: file.type || 'application/octet-stream', size_bytes: file.size })],
      { type: 'application/json' },
    ),
  );
  form.append('file', file, file.name);
  const data = await apiRequest('/documents', { method: 'POST', token, body: form });
  return mapDocument(data);
}

export async function getDocument(token, id) {
  const data = await apiRequest(`/documents/${id}`, { token });
  return mapDocument(data);
}

export async function deleteDocument(token, id) {
  await apiRequest(`/documents/${id}`, { method: 'DELETE', token });
}

export function mapDocument(doc) {
  const status = String(doc.status || '').toLowerCase().replace('document_status_', '');
  return {
    id: doc.id,
    filename: doc.filename,
    mimeType: doc.mime_type,
    sizeBytes: doc.size_bytes,
    status: status || 'pending',
    error: doc.error || null,
    createdAt: doc.created_at,
    updatedAt: doc.updated_at,
  };
}
