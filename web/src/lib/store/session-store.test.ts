import { afterEach, describe, expect, it, vi } from 'vitest';
import { sessionAPI } from './session-store';

function serverSends(body: unknown) {
  vi.stubGlobal('fetch', vi.fn(async () => new Response(JSON.stringify(body))));
}

describe('sessionAPI.loadSessionMessages', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('gives the messages of the session', async () => {
    serverSends({
      Name: 'demo',
      Messages: [
        { role: 'user', content: 'What is 2 + 2?' },
        { role: 'assistant', content: '4' }
      ]
    });

    await expect(sessionAPI.loadSessionMessages('demo')).resolves.toEqual([
      { role: 'user', content: 'What is 2 + 2?' },
      { role: 'assistant', content: '4' }
    ]);
  });

  it('gives no messages for an empty session', async () => {
    serverSends({ Name: 'demo', Messages: null });

    await expect(sessionAPI.loadSessionMessages('demo')).resolves.toEqual([]);
  });

  it('skips null entries and meta messages', async () => {
    serverSends({
      Name: 'demo',
      Messages: [null, { role: 'meta', content: 'note' }, { role: 'user', content: 'Hi' }]
    });

    await expect(sessionAPI.loadSessionMessages('demo')).resolves.toEqual([
      { role: 'user', content: 'Hi' }
    ]);
  });

  it('gives the text of a message with an attachment', async () => {
    serverSends({
      Name: 'demo',
      Messages: [
        {
          role: 'user',
          content: [
            { type: 'text', text: 'What is in this picture?' },
            { type: 'image_url', image_url: { url: 'https://example.com/cat.png' } }
          ]
        }
      ]
    });

    await expect(sessionAPI.loadSessionMessages('demo')).resolves.toEqual([
      { role: 'user', content: 'What is in this picture?' }
    ]);
  });
});
