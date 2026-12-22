import { isKnownModelId } from '../data/models.js';

const CHAT_MODELS_KEY = 'zapiski-chat-models';

function readJson(key, fallback) {
  try {
    const raw = localStorage.getItem(key);
    return raw ? JSON.parse(raw) : fallback;
  } catch {
    return fallback;
  }
}

function writeJson(key, value) {
  try {
    localStorage.setItem(key, JSON.stringify(value));
  } catch {
    // localStorage may be unavailable; selection still works for this session.
  }
}

export function readChatModels() {
  const raw = readJson(CHAT_MODELS_KEY, {});
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return {};

  const result = {};
  for (const [chatId, model] of Object.entries(raw)) {
    if (isKnownModelId(model)) {
      result[chatId] = model;
    }
  }
  return result;
}

export function saveChatModel(chatId, model) {
  const map = readChatModels();
  if (isKnownModelId(model)) {
    map[chatId] = model;
  } else {
    delete map[chatId];
  }
  writeJson(CHAT_MODELS_KEY, map);
  return map;
}
