import { describe, expect, it } from 'vitest';
import { emptyDraft, validateStep } from './wizardSteps';

describe('CampaignWizard step validation', () => {
  it('walks through each step with the right error until valid', () => {
    const d = emptyDraft();
    expect(validateStep(0, d)).toBe('name');
    d.name = 'Q1 parcel';
    expect(validateStep(0, d)).toBe('template');
    d.templateId = 't-1';
    expect(validateStep(0, d)).toBeNull();

    expect(validateStep(1, d)).toBe('targets');
    d.departments = ['Finance'];
    expect(validateStep(1, d)).toBeNull();

    d.mode = 'later';
    d.scheduledAt = '2020-01-01T10:00';
    expect(validateStep(2, d, new Date('2026-01-01'))).toBe('schedule');
    d.scheduledAt = '2030-01-01T10:00';
    expect(validateStep(2, d, new Date('2026-01-01'))).toBeNull();
  });
});
