export class ApiError extends Error {
  constructor(message, status, payload) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.payload = payload;
  }
}

export async function apiRequest(path, { method = 'GET', body, token, headers, ...options } = {}) {
  const isFormData = typeof FormData !== 'undefined' && body instanceof FormData;
  const response = await fetch(`/api/v1${path}`, {
    credentials: 'include',
    ...options,
    method,
    headers: {
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(body && !isFormData ? { 'Content-Type': 'application/json' } : {}),
      ...(headers || {}),
    },
    body: body ? (isFormData ? body : JSON.stringify(body)) : undefined,
  });

  const text = await response.text();
  let payload = null;
  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = { message: text };
    }
  }

  if (!response.ok) {
    throw new ApiError(
      payload?.message || payload?.error || `HTTP ${response.status}`,
      response.status,
      payload,
    );
  }

  return payload;
}

export function apiErrorMessage(error) {
  if (!error) return 'Не удалось выполнить запрос.';
  if (!error.status) return 'Нет связи с сервером. Попробуйте ещё раз.';
  if (error.status === 401) return 'Сессия истекла. Войдите снова.';
  if (error.status === 404) return 'Ресурс не найден.';
  if (error.status === 409) return 'Данные уже изменились. Обновите страницу.';
  if (error.status === 429) return 'Слишком много запросов. Подождите немного.';
  return error.message || 'Не удалось выполнить запрос.';
}
