const AUTH_BASE = '/api/v1/auth';

async function request(path, { method = 'GET', body, ...options } = {}) {
  const response = await fetch(`${AUTH_BASE}${path}`, {
    credentials: 'include',
    ...options,
    method,
    headers: {
      ...(body ? { 'Content-Type': 'application/json' } : {}),
      ...(options.headers || {}),
    },
    body: body ? JSON.stringify(body) : undefined,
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
    const error = new Error(
      payload?.message || payload?.error || `HTTP ${response.status}`,
    );
    error.status = response.status;
    error.payload = payload;
    throw error;
  }

  return payload;
}

export function loginRequest({ username, password }) {
  return request('/login', {
    method: 'POST',
    body: { username, password },
  });
}

export function registerRequest({ username, email, password }) {
  return request('/register', {
    method: 'POST',
    body: { username, email, password },
  });
}

export function verifyEmailRequest({ email, code }) {
  return request('/verify-email', {
    method: 'POST',
    body: { email, code },
  });
}

let refreshPromise = null;

export function refreshRequest() {
  if (!refreshPromise) {
    refreshPromise = request('/refresh', { method: 'POST' }).finally(() => {
      refreshPromise = null;
    });
  }

  return refreshPromise;
}

export function logoutRequest() {
  return request('/logout', { method: 'POST' });
}

export function oauthConnectRequest(payload) {
  return request('/oauth/connect', {
    method: 'POST',
    body: payload,
  });
}

export function oauthCallbackRequest({ provider, code, state }) {
  const query = new URLSearchParams({ provider, code, state });
  return request(`/oauth/callback?${query.toString()}`, { method: 'GET' });
}

export function authErrorMessage(error) {
  if (!error) return 'Не удалось выполнить запрос. Попробуйте ещё раз.';

  if (!error.status) {
    return 'Не удалось связаться с сервером. Проверьте подключение и попробуйте снова.';
  }
  if (error.status === 400) {
    return 'Проверьте введённые данные и попробуйте снова.';
  }
  if (error.status === 401) {
    return 'Неверный логин или пароль, либо email ещё не подтверждён.';
  }
  if (error.status === 409) {
    return 'Пользователь с такими данными уже существует.';
  }
  if (error.status === 429) {
    return 'Слишком много попыток. Подождите немного и попробуйте снова.';
  }
  if (error.status >= 500) {
    return 'Сервис авторизации временно недоступен. Попробуйте позже.';
  }

  return error.message || 'Не удалось выполнить запрос. Попробуйте ещё раз.';
}

export function verifyEmailErrorMessage(error) {
  if (error?.status === 400 || error?.status === 401) {
    return 'Неверный или устаревший код подтверждения.';
  }
  return authErrorMessage(error);
}

export function oauthErrorMessage(error) {
  if (!error?.status) {
    if (error?.name === 'TypeError') {
      return 'Не удалось связаться с сервером. Проверьте подключение и попробуйте снова.';
    }
    return error?.message || 'Не удалось войти через Google. Попробуйте ещё раз.';
  }
  if (error.status === 400 || error.status === 401 || error.status === 403) {
    return 'Не удалось войти через Google. Попробуйте ещё раз.';
  }
  if (error.status === 429) {
    return 'Слишком много попыток входа. Подождите немного и попробуйте снова.';
  }
  if (error.status >= 500) {
    return 'Сервис авторизации временно недоступен. Попробуйте позже.';
  }
  return error.message || 'Не удалось войти через Google. Попробуйте ещё раз.';
}
