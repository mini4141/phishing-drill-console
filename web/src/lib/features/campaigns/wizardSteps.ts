export interface Draft {
  name: string;
  templateId: string;
  departments: string[];
  mode: 'now' | 'later';
  scheduledAt: string; // value of <input type="datetime-local">
  lessonId: 'default' | 'quick';
}

export const STEP_KEYS = ['template', 'targets', 'schedule', 'lesson', 'review'] as const;

export const emptyDraft = (): Draft => ({ name: '', templateId: '', departments: [], mode: 'now', scheduledAt: '', lessonId: 'default' });

export type StepError = 'name' | 'template' | 'targets' | 'schedule' | null;

/** Validate one wizard step. Returns the error key (see wizard.error.*) or null. */
export function validateStep(step: number, d: Draft, now: Date = new Date()): StepError {
  switch (step) {
    case 0:
      if (!d.name.trim()) return 'name';
      return d.templateId ? null : 'template';
    case 1:
      return d.departments.length ? null : 'targets';
    case 2: {
      if (d.mode === 'now') return null;
      const t = new Date(d.scheduledAt);
      return Number.isNaN(t.getTime()) || t <= now ? 'schedule' : null;
    }
    default:
      return null;
  }
}

const KEY = 'drill.campaignDraft';

export function loadDraft(): Draft | null {
  try {
    const raw = localStorage.getItem(KEY);
    return raw ? { ...emptyDraft(), ...JSON.parse(raw) } : null;
  } catch {
    return null;
  }
}

export const saveDraft = (d: Draft) => localStorage.setItem(KEY, JSON.stringify(d));
export const clearDraft = () => localStorage.removeItem(KEY);
