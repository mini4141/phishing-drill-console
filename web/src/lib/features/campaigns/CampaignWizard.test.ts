import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import CampaignWizard from './CampaignWizard.svelte';

const templates = [
  { id: 't1', name: 'Parcel notice', brand: 'Parcelly', category: 'Delivery', difficulty: 2, language: 'en', subject: 's', body_html: 'b', red_flags: [] }
];
const employees = [
  { id: 'e1', name: 'A B', email: 'a@corp.test', department: 'Finance', manager: '' },
  { id: 'e2', name: 'C D', email: 'c@corp.test', department: 'Finance', manager: '' },
  { id: 'e3', name: 'E F', email: 'e@corp.test', department: 'Sales', manager: '' }
];

describe('CampaignWizard', () => {
  it('blocks step 1 until name and template are set, then shows the target count', async () => {
    localStorage.clear();
    const user = userEvent.setup();
    render(CampaignWizard, { templates, employees, onlaunch: vi.fn() });

    await user.click(screen.getByRole('button', { name: 'Next' }));
    expect(screen.getByText('Enter a campaign name.')).toBeInTheDocument();

    await user.type(screen.getByLabelText('Campaign name'), 'Q1');
    await user.click(screen.getByRole('radio', { name: /Parcel notice/ }));
    await user.click(screen.getByRole('button', { name: 'Next' }));
    await user.click(screen.getByRole('checkbox', { name: /Finance/ }));
    expect(screen.getByTestId('target-count')).toHaveTextContent('2 employees will receive this email');
  });
});
