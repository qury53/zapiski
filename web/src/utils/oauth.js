export const OAUTH_CALLBACK_PATH = '/auth/oauth/callback';
const PENDING_OAUTH_KEY = 'zapiski-oauth-pending';

function base64Url(bytes) {
  let binary = '';
  bytes.forEach((byte) => {
    binary += String.fromCharCode(byte);
  });
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/g, '');
}

export async function createPkcePair() {
  if (!globalThis.crypto?.getRandomValues || !globalThis.crypto?.subtle) {
    throw new Error('Браузер не поддерживает безопасный вход через OAuth.');
  }

  const verifier = base64Url(globalThis.crypto.getRandomValues(new Uint8Array(64)));
  const digest = await globalThis.crypto.subtle.digest(
    'SHA-256',
    new TextEncoder().encode(verifier),
  );

  return {
    verifier,
    challenge: base64Url(new Uint8Array(digest)),
  };
}

export function getOAuthRedirectUri() {
  return `${window.location.origin}${OAUTH_CALLBACK_PATH}`;
}

export function isOAuthCallbackPath(pathname = window.location.pathname) {
  return pathname.replace(/\/+$/, '') === OAUTH_CALLBACK_PATH;
}

export function storePendingOAuth(pending) {
  try {
    sessionStorage.setItem(PENDING_OAUTH_KEY, JSON.stringify(pending));
  } catch {
    // The backend still validates state; the local check is only a UX guard.
  }
}

export function readPendingOAuth() {
  try {
    const raw = sessionStorage.getItem(PENDING_OAUTH_KEY);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

export function clearPendingOAuth() {
  try {
    sessionStorage.removeItem(PENDING_OAUTH_KEY);
  } catch {
    // Ignore storage errors.
  }
}
