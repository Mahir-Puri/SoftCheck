import { checkEligibility } from './api';
import { buildRequest, emptyDraft } from './formLogic';

const realFetch = global.fetch;

afterEach(() => {
  global.fetch = realFetch;
});

/**
 * Replaces fetch with one that answers every request with the given status
 * and text.
 */
function fakeReply(status: number, text: string) {
  global.fetch = async () => new Response(text, { status });
}

/**
 * Submits an empty form. The fake fetch decides the outcome, so the answers
 * themselves do not matter.
 */
function submit() {
  return checkEligibility(buildRequest(emptyDraft()));
}

describe('checkEligibility', () => {
  it('returns the groups from a good reply', async () => {
    fakeReply(200, '{"likely":[],"check":[],"notEligible":[]}');
    await expect(submit()).resolves.toEqual({ likely: [], check: [], notEligible: [] });
  });

  it.each([
    [400, '{"error":"year is required"}', 'year is required'],
    [500, '<html>crash</html>', 'status 500'],
    [200, '<html>not the API</html>', 'could not read'],
    [200, '{"likely":[]}', 'could not read'],
  ])('explains a %i reply of %s', async (status, text, message) => {
    fakeReply(status, text);
    await expect(submit()).rejects.toThrow(message);
  });

  it('explains a network failure', async () => {
    global.fetch = async () => {
      throw new TypeError('offline');
    };
    await expect(submit()).rejects.toThrow('Could not reach the server');
  });
});
