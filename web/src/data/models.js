export const MODEL_GROUPS = [
  {
    id: 'claude',
    label: 'Claude',
    models: [
      { id: 'claude-fable-5', label: 'Claude Fable 5' },
      { id: 'claude-fable-5-1', label: 'Claude Fable 5.1' },
      { id: 'claude-fable-5-2', label: 'Claude Fable 5.2' },
      { id: 'claude-haiku-5-5', label: 'Claude Haiku 5.5' },
      { id: 'claude-opus-4-6', label: 'Claude Opus 4.6' },
      { id: 'claude-opus-4-8', label: 'Claude Opus 4.8' },
      { id: 'claude-opus-5', label: 'Claude Opus 5' },
      { id: 'claude-opus-5-5', label: 'Claude Opus 5.5' },
      { id: 'claude-sonnet-4-6', label: 'Claude Sonnet 4.6' },
      { id: 'claude-sonnet-5', label: 'Claude Sonnet 5' },
      { id: 'claude-sonnet-5-5', label: 'Claude Sonnet 5.5' },
    ],
  },
  {
    id: 'gpt',
    label: 'GPT',
    models: [
      { id: 'gpt-6-astra', label: 'GPT-6 Astra' },
      { id: 'gpt-6-luna', label: 'GPT-6 Luna' },
      { id: 'gpt-6-sol', label: 'GPT-6 Sol' },
      { id: 'gpt-6.1-sol', label: 'GPT-6.1 Sol' },
      { id: 'gpt-6.2-astra', label: 'GPT-6.2 Astra' },
      { id: 'gpt-6.3-astra', label: 'GPT-6.3 Astra' },
    ],
  },
  {
    id: 'gemini',
    label: 'Gemini',
    models: [
      { id: 'gemini-3.1-pro', label: 'Gemini 3.1 Pro' },
      { id: 'gemini-3.8-flash', label: 'Gemini 3.8 Flash' },
      { id: 'gemini-4-argon', label: 'Gemini 4 Argon' },
      { id: 'gemini-4-carbon', label: 'Gemini 4 Carbon' },
    ],
  },
  {
    id: 'deepseek',
    label: 'DeepSeek',
    models: [
      { id: 'deepseek-v4-flash', label: 'DeepSeek V4 Flash' },
      { id: 'deepseek-v4-pro', label: 'DeepSeek V4 Pro' },
      { id: 'deepseek-v4.1-flash', label: 'DeepSeek V4.1 Flash' },
    ],
  },
  {
    id: 'kimi',
    label: 'Kimi',
    models: [
      { id: 'kimi-k2.6', label: 'Kimi K2.6' },
      { id: 'kimi-k2.7-code', label: 'Kimi K2.7 Code' },
      { id: 'kimi-k3', label: 'Kimi K3' },
      { id: 'kimi-k3.1-pro', label: 'Kimi K3.1 Pro' },
    ],
  },
];

export const MODEL_IDS = new Set(
  MODEL_GROUPS.flatMap((group) => group.models.map((model) => model.id)),
);

export function isKnownModelId(modelId) {
  return MODEL_IDS.has(modelId);
}
