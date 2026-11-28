export interface DrillHeaders {
  campaign: string;
  recipient: string;
}

const params = new URLSearchParams(location.search);
export const isMock = params.has('mock');

export async function loadOffice(): Promise<void> {
  if (isMock) return;
  await new Promise<void>((resolve, reject) => {
    const s = document.createElement('script');
    s.src = 'https://appsforoffice.microsoft.com/lib/1/hosted/office.js';
    s.onload = () => Office.onReady(() => resolve());
    s.onerror = () => reject(new Error('Office.js failed to load'));
    document.head.append(s);
  });
}

function parseHeaders(raw: string): DrillHeaders {
  const get = (name: string) => new RegExp(`^${name}:\\s*(.+)$`, 'im').exec(raw)?.[1].trim() ?? '';
  return { campaign: get('X-Drill-Campaign'), recipient: get('X-Drill-Recipient') };
}

/** Read the drill headers of the open message (mock mode takes them from the URL). */
export function readDrillHeaders(): Promise<DrillHeaders> {
  if (isMock) return Promise.resolve({ campaign: params.get('campaign') ?? '', recipient: params.get('recipient') ?? '' });
  return new Promise((resolve, reject) => {
    Office.context.mailbox.item?.getAllInternetHeadersAsync((r) =>
      r.status === Office.AsyncResultStatus.Succeeded ? resolve(parseHeaders(r.value)) : reject(r.error)
    );
  });
}
