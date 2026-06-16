import type { CheckRequest } from './formLogic';
import type { Results } from './types';

const timeoutMilliseconds = 10_000;

/**
 * Sends the answers to the API and returns the grouped results. It throws an
 * Error with a message that can be shown to the student when anything fails.
 */
export async function checkEligibility(request: CheckRequest): Promise<Results> {
  let response: Response;
  try {
    response = await fetch('/api/check', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(request),
      signal: AbortSignal.timeout(timeoutMilliseconds),
    });
  } catch {
    throw new Error('Could not reach the server. Check your connection and try again.');
  }

  // A crashed or missing function can answer with a page that is not JSON.
  const body: unknown = await response.json().catch(() => null);
  if (!response.ok) {
    const message = (body as { error?: string } | null)?.error;
    throw new Error(message ?? `The check failed (status ${response.status}).`);
  }
  if (!isResults(body)) {
    throw new Error('The server sent a reply this page could not read.');
  }
  return body;
}

/**
 * Checks that a reply has the three result groups before the page tries to
 * draw them.
 */
function isResults(body: unknown): body is Results {
  const results = body as Partial<Results> | null;
  return (
    Array.isArray(results?.likely) &&
    Array.isArray(results?.check) &&
    Array.isArray(results?.notEligible)
  );
}
