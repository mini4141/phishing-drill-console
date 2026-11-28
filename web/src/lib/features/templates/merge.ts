/** Sample data used by the editor preview. Mirrors the server-side merge (HTML-escaped values, unknown tags blank). */
export const SAMPLE = {
  first_name: 'Aiko',
  last_name: 'Tanaka',
  department: 'Finance',
  tracking_link: '#preview',
  submit_link: '#preview'
} as const;

export const MERGE_TAGS = ['{{first_name}}', '{{last_name}}', '{{department}}', '{{tracking_link}}', '{{submit_link}}'];

const esc = (s: string) => s.replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]!);

export function mergeTags(body: string, vars: Record<string, string> = SAMPLE): string {
  return body.replace(/\{\{\s*([a-z_]+)\s*\}\}/g, (_m, name: string) => esc(vars[name] ?? ''));
}
