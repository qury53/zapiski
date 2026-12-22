import { apiRequest } from './client.js';

function mapProfile(profile) {
  if (!profile) return null;

  return {
    userId: profile.user_id ?? null,
    username: profile.username ?? '',
    email: profile.email ?? '',
    status: profile.status || 'AUTH_STATUS_ACTIVE',
    createdAt: profile.created_at ?? null,
  };
}

export async function getProfileRequest(token) {
  const data = await apiRequest('/profile', { token });
  return mapProfile(data);
}

export async function updateProfileRequest(token, { username }) {
  const data = await apiRequest('/profile', {
    method: 'PATCH',
    token,
    body: { username },
  });
  return mapProfile(data);
}
