import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import TemplatePreview from './TemplatePreview.svelte';

describe('TemplatePreview', () => {
  it('renders merged sample data in a fully sandboxed iframe', () => {
    render(TemplatePreview, { subject: 'Hello {{first_name}}', html: '<p>Hi {{first_name}} <script>alert(1)</script></p>' });
    const frame = screen.getByTitle('Live preview') as HTMLIFrameElement;
    expect(frame.getAttribute('sandbox')).toBe('');
    expect(frame.getAttribute('srcdoc')).toContain('Hi Aiko');
    expect(frame.getAttribute('srcdoc')).not.toContain('{{first_name}}');
    expect(screen.getByText('Hello Aiko')).toBeInTheDocument();
  });
});
