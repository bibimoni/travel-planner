import { getAccessToken } from './session';
import { API_URL, refreshSession } from './api';

const RETRY_MS = [1_000, 3_000, 10_000, 30_000];

/**
 * Reads a Server-Sent Events stream with `fetch`: EventSource cannot send the
 * Authorization header. Calls `onEvent` for every complete event, reconnects
 * with backoff (Nginx closes idle streams after an hour) and refreshes the
 * token when Gin answers 401. Resolves when `signal` aborts.
 */
export async function streamSse(
  path: string,
  onEvent: (event: { data: string; event: string }) => void,
  signal: AbortSignal
) {
  let attempt = 0;
  while (!signal.aborted) {
    try {
      const response = await fetch(`${API_URL}${path}`, {
        signal,
        credentials: 'include',
        headers: {
          Accept: 'text/event-stream',
          Authorization: `Bearer ${getAccessToken() ?? ''}`,
        },
      });
      if (response.status === 401) {
        await refreshSession();
        continue;
      }
      if (!response.ok || !response.body)
        throw new Error(`SSE ${response.status}`);
      attempt = 0;
      await readEvents(response.body, onEvent);
    } catch {
      if (signal.aborted) return;
    }
    await sleep(RETRY_MS[Math.min(attempt++, RETRY_MS.length - 1)]!, signal);
  }
}

async function readEvents(
  body: ReadableStream<Uint8Array>,
  onEvent: (event: { data: string; event: string }) => void
) {
  const reader = body.getReader();
  const decoder = new TextDecoder();
  let buffer = '';
  for (;;) {
    const { done, value } = await reader.read();
    if (done) return;
    buffer += decoder.decode(value, { stream: true });
    let end: number;
    while ((end = buffer.indexOf('\n\n')) >= 0) {
      const block = buffer.slice(0, end);
      buffer = buffer.slice(end + 2);
      let event = 'message';
      const data: string[] = [];
      // Lines starting with ":" are heartbeats.
      for (const line of block.split('\n')) {
        if (line.startsWith('event:')) event = line.slice(6).trim();
        else if (line.startsWith('data:')) data.push(line.slice(5).trimStart());
      }
      if (data.length) onEvent({ event, data: data.join('\n') });
    }
  }
}

const sleep = (ms: number, signal: AbortSignal) =>
  new Promise<void>(resolve => {
    const timer = setTimeout(resolve, ms);
    signal.addEventListener('abort', () => {
      clearTimeout(timer);
      resolve();
    });
  });
