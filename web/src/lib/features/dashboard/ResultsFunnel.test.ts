import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import ResultsFunnel from './ResultsFunnel.svelte';

describe('ResultsFunnel', () => {
  it('renders every stage count and a so-what line', () => {
    render(ResultsFunnel, { funnel: { sent: 10, opened: 6, clicked: 3, submitted: 1, reported: 2 } });
    expect(screen.getByTestId('funnel-sent')).toHaveTextContent('10');
    expect(screen.getByTestId('funnel-clicked')).toHaveTextContent('3');
    expect(screen.getByTestId('funnel-reported')).toHaveTextContent('2');
    expect(screen.getByText(/3 of 10 clicked \(30%\) while 2 reported \(20%\)/)).toBeInTheDocument();
  });
});
