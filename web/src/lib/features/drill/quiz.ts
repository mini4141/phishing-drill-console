/** Three-question micro-lesson quiz. Correct answers are b, b, c (see drill.q*a/b/c in i18n). */
export const QUESTIONS = [
  { id: 'q1', options: ['a', 'b', 'c'], correct: 'b' },
  { id: 'q2', options: ['a', 'b', 'c'], correct: 'b' },
  { id: 'q3', options: ['a', 'b', 'c'], correct: 'c' }
] as const;

export function score(answers: Record<string, string>): number {
  return QUESTIONS.filter((q) => answers[q.id] === q.correct).length;
}
