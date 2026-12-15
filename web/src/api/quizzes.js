import { apiRequest } from './client.js';

const typeMap = {
  'single-choice': 'single_choice',
  'multiple-choice': 'multiple_choice',
  'true-false': 'true_false',
  'short-answer': 'short_answer',
};

export async function generateQuiz(token, payload) {
  const data = await apiRequest('/quizzes/generate', { method: 'POST', token, body: payload });
  return mapQuiz(data);
}

export async function getQuiz(token, id) {
  const data = await apiRequest(`/quizzes/${id}`, { token });
  return mapQuiz(data);
}

export async function startAttempt(token, quizId) {
  const data = await apiRequest(`/quizzes/${quizId}/attempts`, { method: 'POST', token });
  return data.attempt_id;
}

export async function submitAnswer(token, attemptId, payload) {
  await apiRequest(`/attempts/${attemptId}/answers`, { method: 'POST', token, body: payload });
}

export async function submitAttempt(token, attemptId) {
  const data = await apiRequest(`/attempts/${attemptId}/submit`, { method: 'POST', token });
  return { attempt: mapAttempt(data.attempt), questions: (data.questions || []).map(mapGradedQuestion) };
}

export async function listAttempts(token) {
  const data = await apiRequest('/attempts?limit=100', { token });
  return (data?.attempts || []).map(mapAttempt);
}

export function mapQuiz(quiz) {
  const questions = (quiz.questions || []).map((q) => ({
    id: q.question_id,
    position: q.position,
    type: typeMap[q.type] || q.type,
    prompt: q.quest,
    points: q.points || 1,
    options: (q.options || []).map((o) => ({
      id: o.option_id,
      position: o.position,
      text: o.answer,
    })),
  }));

  return {
    id: quiz.id,
    title: quiz.title,
    status: quiz.status || 'ready',
    difficulty: quiz.difficulty === 'unspecified' ? 'medium' : (quiz.difficulty || 'medium'),
    source: quiz.source || 'manual',
    questionCount: quiz.question_count || questions.length,
    version: quiz.version || 1,
    questions,
    bestScore: null,
    attemptsCount: 0,
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString(),
  };
}

export function mapAttempt(attempt) {
  return {
    id: attempt.attempt_id,
    quizId: attempt.quiz_id,
    status: attempt.status || 'submitted',
    startedAt: attempt.started_at,
    finishedAt: attempt.finished_at || attempt.started_at,
    earnedPoints: attempt.earned_points || 0,
    maxPoints: attempt.max_points || 0,
    scorePercent: Math.round(attempt.scored_percent || 0),
  };
}

export function mapGradedQuestion(q) {
  return {
    questionId: q.question_id,
    position: q.position,
    quest: q.quest,
    type: typeMap[q.type] || q.type,
    textAnswer: q.text_answer || '',
    options: (q.options || []).map((o) => ({
      id: o.option_id,
      position: o.position,
      text: o.answer,
      isCorrect: o.is_correct,
      wasSelected: o.was_selected,
    })),
    correct: q.is_correct,
    pointsAwarded: q.points_awarded || 0,
    maxPoints: q.max_points || 0,
  };
}
