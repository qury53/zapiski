import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from 'react';
import {
  loginRequest,
  logoutRequest,
  oauthCallbackRequest,
  oauthConnectRequest,
  oauthErrorMessage,
  refreshRequest,
} from '../api/auth.js';
import {
  getProfileRequest,
  updateProfileRequest,
} from '../api/profile.js';
import {
  clearPendingOAuth,
  createPkcePair,
  getOAuthRedirectUri,
  isOAuthCallbackPath,
  readPendingOAuth,
  storePendingOAuth,
} from '../utils/oauth.js';

const AuthContext = createContext(null);
const PROFILE_STORAGE_KEY = 'zapiski-profile';

const initialOAuthCallback = (() => {
  if (typeof window === 'undefined' || !isOAuthCallbackPath()) {
    return null;
  }

  const params = new URLSearchParams(window.location.search);

  return {
    providerError: params.get('error'),
    code: params.get('code') || '',
    state: params.get('state') || '',
    provider: (params.get('provider') || 'google').toLowerCase(),
  };
})();

let oauthCallbackPromise = null;

function cleanOAuthCallbackUrl() {
  try {
    window.history.replaceState({}, '', '/');
  } catch {
    // The callback still completes even if the URL cannot be cleaned up.
  }
}

function runOAuthCallback(params) {
  if (!oauthCallbackPromise) {
    oauthCallbackPromise = (async () => {
      try {
        if (params.providerError) {
          throw new Error(
            params.providerError === 'access_denied'
              ? 'Вход через Google отменён.'
              : 'Не удалось войти через Google. Попробуйте ещё раз.',
          );
        }

        if (!params.code || !params.state) {
          throw new Error('Не удалось завершить вход через Google. Попробуйте ещё раз.');
        }

        const pending = readPendingOAuth();

        if (pending?.state && pending.state !== params.state) {
          throw new Error('Сессия входа устарела. Попробуйте войти через Google ещё раз.');
        }

        if (pending?.provider && pending.provider !== params.provider) {
          throw new Error('Не удалось проверить провайдера входа. Попробуйте ещё раз.');
        }

        const tokens = await oauthCallbackRequest({
          provider: params.provider,
          code: params.code,
          state: params.state,
        });

        if (!tokens?.access_token) {
          throw new Error('Не удалось завершить вход через Google. Попробуйте ещё раз.');
        }

        return tokens;
      } finally {
        clearPendingOAuth();
        cleanOAuthCallbackUrl();
      }
    })();
  }

  return oauthCallbackPromise;
}

function readStoredProfile() {
  try {
    const raw = localStorage.getItem(PROFILE_STORAGE_KEY);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

function storeProfile(profile) {
  try {
    localStorage.setItem(PROFILE_STORAGE_KEY, JSON.stringify(profile));
  } catch {
    // Profile still works for the current session when storage is unavailable.
  }
}

function clearStoredProfile() {
  try {
    localStorage.removeItem(PROFILE_STORAGE_KEY);
  } catch {
    // Ignore storage errors.
  }
}

function decodeAccessToken(token) {
  try {
    const payload = token.split('.')[1];
    const base64 = payload.replace(/-/g, '+').replace(/_/g, '/');
    const padded = base64.padEnd(
      base64.length + ((4 - (base64.length % 4)) % 4),
      '=',
    );
    return JSON.parse(atob(padded));
  } catch {
    return null;
  }
}

function profileFromLogin({ username, email, userId, accessToken }) {
  const claims = decodeAccessToken(accessToken);

  return {
    userId: userId ?? claims?.user_id ?? null,
    username: username.trim(),
    email: email?.trim() || '',
    status: 'AUTH_STATUS_ACTIVE',
    lastLoginAt: new Date().toISOString(),
  };
}

function profileFromOAuth({ userId, accessToken }) {
  const claims = decodeAccessToken(accessToken);

  return {
    userId: userId ?? claims?.user_id ?? null,
    username: claims?.username?.trim() || 'Пользователь',
    email: claims?.email?.trim() || '',
    status: 'AUTH_STATUS_ACTIVE',
    lastLoginAt: new Date().toISOString(),
  };
}

function mergeProfile(current, remote) {
  const base = current || {};

  return {
    ...base,
    userId: remote?.userId ?? base.userId ?? null,
    username: (remote?.username || base.username || '').trim(),
    email: (remote?.email || base.email || '').trim(),
    status: remote?.status || base.status || 'AUTH_STATUS_ACTIVE',
    createdAt: remote?.createdAt ?? base.createdAt ?? null,
    lastLoginAt: base.lastLoginAt || new Date().toISOString(),
  };
}

export function AuthProvider({ children }) {
  const [profile, setProfile] = useState(readStoredProfile);
  const [accessToken, setAccessToken] = useState('');
  const [booting, setBooting] = useState(true);
  const [oauthError, setOauthError] = useState('');

  useEffect(() => {
    let cancelled = false;

    if (initialOAuthCallback) {
      runOAuthCallback(initialOAuthCallback)
        .then((tokens) => {
          if (cancelled) return;

          const nextProfile = profileFromOAuth({
            userId: tokens.user_id,
            accessToken: tokens.access_token,
          });

          storeProfile(nextProfile);
          setProfile(nextProfile);
          setAccessToken(tokens.access_token);
          setOauthError('');
        })
        .catch((error) => {
          if (cancelled) return;
          setOauthError(oauthErrorMessage(error));
        })
        .finally(() => {
          if (!cancelled) setBooting(false);
        });

      return () => {
        cancelled = true;
      };
    }

    async function restoreSession() {
      const storedProfile = readStoredProfile();

      if (!storedProfile) {
        if (!cancelled) setBooting(false);
        return;
      }

      try {
        const tokens = await refreshRequest();

        if (!tokens?.access_token) {
          throw new Error('refresh did not return an access token');
        }

        if (cancelled) return;

        setAccessToken(tokens.access_token);
        setProfile(storedProfile);
      } catch {
        if (cancelled) return;
        clearStoredProfile();
        setProfile(null);
        setAccessToken('');
      } finally {
        if (!cancelled) setBooting(false);
      }
    }

    restoreSession();

    return () => {
      cancelled = true;
    };
  }, []);

  const login = useCallback(async ({ username, password, email }) => {
    const tokens = await loginRequest({ username, password });
    const nextProfile = profileFromLogin({
      username,
      email,
      userId: tokens.user_id,
      accessToken: tokens.access_token,
    });

    storeProfile(nextProfile);
    setProfile(nextProfile);
    setAccessToken(tokens.access_token);
    setOauthError('');

    return nextProfile;
  }, []);

  const startOAuth = useCallback(async (provider = 'google') => {
    setOauthError('');

    const normalizedProvider = provider.toLowerCase();
    const { verifier, challenge } = await createPkcePair();
    const response = await oauthConnectRequest({
      provider: normalizedProvider,
      redirect_uri: getOAuthRedirectUri(),
      code_challenge: challenge,
      code_challenge_method: 'S256',
      code_verifier: verifier,
    });

    if (!response?.authorization_url || !response?.oauth_state) {
      throw new Error('Не удалось получить ссылку для входа через Google.');
    }

    storePendingOAuth({
      provider: normalizedProvider,
      state: response.oauth_state,
    });
    window.location.assign(response.authorization_url);
  }, []);

  const clearOAuthError = useCallback(() => {
    setOauthError('');
  }, []);

  const refreshProfile = useCallback(async () => {
    if (!accessToken) return null;

    const remote = await getProfileRequest(accessToken);
    if (!remote) return null;

    setProfile((current) => {
      const nextProfile = mergeProfile(current, remote);
      storeProfile(nextProfile);
      return nextProfile;
    });

    return remote;
  }, [accessToken]);

  const updateProfile = useCallback(
    async (username) => {
      if (!accessToken) {
        throw new Error('Сессия истекла. Войдите снова.');
      }

      const remote = await updateProfileRequest(accessToken, { username });

      setProfile((current) => {
        const nextProfile = mergeProfile(current, remote);
        storeProfile(nextProfile);
        return nextProfile;
      });

      return remote;
    },
    [accessToken],
  );

  const logout = useCallback(async () => {
    try {
      await logoutRequest();
    } catch {
      // A local logout is still useful if the API is unavailable.
    } finally {
      clearStoredProfile();
      setProfile(null);
      setAccessToken('');
      setOauthError('');
    }
  }, []);

  const value = useMemo(
    () => ({
      profile,
      accessToken,
      booting,
      oauthError,
      clearOAuthError,
      login,
      logout,
      refreshProfile,
      startOAuth,
      updateProfile,
    }),
    [
      accessToken,
      booting,
      clearOAuthError,
      login,
      logout,
      oauthError,
      profile,
      refreshProfile,
      startOAuth,
      updateProfile,
    ],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);

  if (!context) {
    throw new Error('useAuth must be used within AuthProvider');
  }

  return context;
}
