import { uid } from './format.js';

const DEFAULT_TYPES = [
  'single_choice',
  'multiple_choice',
  'true_false',
  'short_answer',
];

const FALLBACK_SENTENCES = [
  'Ключевая идея темы раскрывается через основные определения и примеры.',
  'Чтобы разобраться в материале, важно связать теорию с практикой.',
  'Главные понятия темы образуют систему, а не набор отдельных фактов.',
  'Проверка понимания помогает заметить пробелы и закрепить материал.',
];

function splitSentences(text = '') {
  return text
    .replace(/\s+/g, ' ')
    .split(/(?<=[.!?])\s+/)
    .map((sentence) => sentence.trim())
    .filter((sentence) => sentence.length > 24);
}

function extractKeywords(sentences, title) {
  const stopWords = new Set([
    'который',
    'которая',
    'которые',
    'чтобы',
    'также',
    'может',
    'между',
    'после',
    'перед',
    'через',
    'более',
    'менее',
    'очень',
    'этого',
    'этому',
    'этой',
    'этот',
    'только',
    'всегда',
    'нужно',
    'можно',
    'будет',
    'если',
    'когда',
    'потому',
    'поэтому',
    'является',
    'называется',
    'например',
    'таким',
    'образом',
  ]);

  const words = sentences
    .join(' ')
    .toLowerCase()
    .replace(/[^a-zа-яё0-9\s-]/gi, ' ')
    .split(/\s+/)
    .map((word) => word.trim())
    .filter((word) => word.length >= 6 && !stopWords.has(word));

  const unique = [...new Set(words)];
  const titleWords = title
    .toLowerCase()
    .split(/\s+/)
    .filter((word) => word.length >= 4);

  return [...new Set([...titleWords, ...unique])].slice(0, 12);
}

function rotate(items, offset) {
  if (items.length === 0) return items;
  const index = offset % items.length;
  return [...items.slice(index), ...items.slice(0, index)];
}

function cloze(sentence, keyword) {
  const escaped = keyword.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  return sentence.replace(new RegExp(escaped, 'i'), '____');
}

function option(id, text) {
  return { id, text };
}

function makeSingle(questionId, context, index) {
  const { sentences, keywords, title } = context;
  const sentence = sentences[index % sentences.length];
  const keyword = keywords[index % keywords.length] || title;
  const correct = option(`${questionId}-o1`, keyword);
  const distractorPool = [
    ...keywords.filter((word) => word !== keyword),
    'определение',
    'пример',
    'следствие',
    'проверка',
  ].filter(
    (word, position, list) =>
      word !== keyword && list.indexOf(word) === position,
  );
  const distractors = rotate(distractorPool, index + 1)
    .slice(0, 3)
    .map((word, optionIndex) => option(`${questionId}-o${optionIndex + 2}`, word));

  const options = rotate([correct, ...distractors], index % 4);

  return {
    id: questionId,
    type: 'single_choice',
    prompt: `Какое слово пропущено: «${cloze(sentence, keyword)}»?`,
    points: 1,
    options,
    correctOptionIds: [correct.id],
    explanation: `Правильный ответ — «${keyword}». Это ключевое понятие темы «${title}».`,
  };
}

function makeMultiple(questionId, context, index) {
  const { sentences, keywords, title } = context;
  const correctStatements = [
    sentences[index % sentences.length],
    sentences[(index + 1) % sentences.length],
  ];
  const wrongStatements = [
    `Тема «${title}» не требует понимания определений и примеров.`,
    'Все утверждения по теме верны без исключений и проверки.',
  ];

  const options = rotate(
    [
      option(`${questionId}-o1`, correctStatements[0]),
      option(`${questionId}-o2`, correctStatements[1]),
      option(`${questionId}-o3`, wrongStatements[0]),
      option(`${questionId}-o4`, wrongStatements[1]),
    ],
    index % 4,
  );

  return {
    id: questionId,
    type: 'multiple_choice',
    prompt: `Какие утверждения верны для темы «${title}»?`,
    points: 2,
    options,
    correctOptionIds: [`${questionId}-o1`, `${questionId}-o2`],
    explanation: `Верные утверждения взяты из материала по теме «${title}». Остальные формулировки искажают суть.`,
  };
}

function makeTrueFalse(questionId, context, index) {
  const { sentences, title } = context;
  const isTrue = index % 2 === 0;
  const statement = isTrue
    ? sentences[index % sentences.length]
    : `Для темы «${title}» достаточно запомнить одно определение, не разбираясь в связях и примерах.`;
  const options = [
    option(`${questionId}-o1`, 'Верно'),
    option(`${questionId}-o2`, 'Неверно'),
  ];

  return {
    id: questionId,
    type: 'true_false',
    prompt: `Верно ли утверждение: «${statement}»?`,
    points: 1,
    options,
    correctOptionIds: [isTrue ? `${questionId}-o1` : `${questionId}-o2`],
    explanation: isTrue
      ? `Утверждение соответствует материалу по теме «${title}».`
      : `Утверждение неверно: понимание темы требует не только определения, но и связей с примерами.`,
  };
}

function makeShort(questionId, context, index) {
  const { sentences, keywords, title } = context;
  const sentence = sentences[index % sentences.length];
  const keyword = keywords[(index + 1) % keywords.length] || title;

  return {
    id: questionId,
    type: 'short_answer',
    prompt: `Заполните пропуск: «${cloze(sentence, keyword)}».`,
    points: 2,
    options: [],
    correctText: keyword,
    acceptedAnswers: [keyword, keyword.toLowerCase()],
    explanation: `Правильный ответ — «${keyword}». Обратите внимание на контекст темы «${title}».`,
  };
}

export function generateQuestions({
  title = 'Новый квиз',
  content = '',
  count = 5,
  types = [],
  difficulty = 'medium',
}) {
  const sourceSentences = splitSentences(content);
  const sentences = sourceSentences.length >= 2 ? sourceSentences : FALLBACK_SENTENCES;
  const keywords = extractKeywords(sentences, title);
  const selectedTypes = types.length > 0 ? types : DEFAULT_TYPES;
  const total = Math.max(1, Math.min(Number(count) || 5, 20));
  const context = { sentences, keywords, title, difficulty };

  return Array.from({ length: total }, (_, index) => {
    const type = selectedTypes[index % selectedTypes.length];
    const questionId = uid('question');

    if (type === 'multiple_choice') return makeMultiple(questionId, context, index);
    if (type === 'true_false') return makeTrueFalse(questionId, context, index);
    if (type === 'short_answer') return makeShort(questionId, context, index);
    return makeSingle(questionId, context, index);
  });
}
