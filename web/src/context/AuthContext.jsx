import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from 'react';
import { loginRequest, logoutRequest, refreshRequest } from '../api/auth.js';

const AuthContext = createContext(null);
const PROFILE_STORAGE_KEY = 'zapiski-profile';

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

export function AuthProvider({ children }) {
  const [profile, setProfile] = useState(readStoredProfile);
  const [accessToken, setAccessToken] = useState('');
  const [booting, setBooting] = useState(true);

  useEffect(() => {
    let cancelled = false;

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

    return nextProfile;
  }, []);

  const logout = useCallback(async () => {
    try {
      await logoutRequest();
    } catch {
      // A local logout is still useful if the API is unavailable.
    } finally {
      clearStoredProfile();
      setProfile(null);
      setAccessToken('');
    }
  }, []);

  const value = useMemo(
    () => ({
      profile,
      accessToken,
      booting,
      login,
      logout,
    }),
    [accessToken, booting, login, logout, profile],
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
