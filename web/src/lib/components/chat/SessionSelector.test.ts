// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { get } from 'svelte/store';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { clearMessages, currentSession, messageStore, setSession } from '$lib/store/chat-store';
import { sessions } from '$lib/store/session-store';
import SessionSelector from './SessionSelector.svelte';

// Some Node versions have a localStorage global that does not operate without a file.
vi.hoisted(() => {
  vi.stubGlobal('localStorage', { getItem: () => null, setItem() {}, removeItem() {} });
});

// Each history request waits until the test answers it.
let requests: { name: string; answer: (response: Response) => void }[];
let component: ReturnType<typeof mount>;

const history = (text: string) => Response.json({ Messages: [{ role: 'user', content: text }] });
const failure = () => new Response(null, { status: 500 });
const shown = () => get(messageStore).map((message) => message.content);
const dropdown = () => document.querySelector('select')!;
const nameField = () => document.querySelector('input')!;
const alertText = () => document.querySelector('[role="alert"]')?.textContent ?? '';

// A macrotask runs after all the promise callbacks of an answered request.
async function settle() {
  await new Promise((resolve) => setImmediate(resolve));
  flushSync();
}

function pick(name: string) {
  dropdown().value = name;
  dropdown().dispatchEvent(new Event('change', { bubbles: true }));
  flushSync();
}

function typeName(name: string) {
  nameField().value = name;
  nameField().dispatchEvent(new Event('input', { bubbles: true }));
  nameField().dispatchEvent(new Event('blur'));
  flushSync();
}

async function answer(index: number, response: Response) {
  requests[index].answer(response);
  await settle();
}

beforeEach(async () => {
  vi.spyOn(console, 'error').mockImplementation(() => {});
  setSession(null);
  sessions.set([]);
  requests = [];
  vi.stubGlobal('fetch', async (url: string) =>
    url.endsWith('/names') ? Response.json(['A', 'B', 'C']) : history('list')
  );
  component = mount(SessionSelector, { target: document.body });
  flushSync();
  await vi.waitFor(() => expect(dropdown()).not.toBeNull());
  await settle();

  vi.stubGlobal(
    'fetch',
    (url: string) =>
      new Promise<Response>((resolve) => {
        requests.push({ name: url.split('/').pop()!, answer: resolve });
      })
  );
  pick('C');
  await answer(0, history('C history'));
});

afterEach(async () => {
  await unmount(component);
  vi.restoreAllMocks();
});

it('shows the history of the selected session', () => {
  expect(requests.map((request) => request.name)).toEqual(['C']);
  expect(get(currentSession)).toBe('C');
  expect(shown()).toEqual(['C history']);
});

it('hides the previous history while the new history loads', async () => {
  pick('A');
  expect(get(currentSession)).toBe('A');
  expect(shown()).toEqual([]);

  await answer(1, history('A history'));
  expect(shown()).toEqual(['A history']);
});

it.each([
  ['success', () => history('A history')],
  ['failure', failure]
])('ignores a late %s from an earlier selection', async (_, late) => {
  pick('A');
  pick('B');
  await answer(2, history('B history'));
  await answer(1, late());

  expect(get(currentSession)).toBe('B');
  expect(shown()).toEqual(['B history']);
  expect(alertText()).toBe('');
});

it.each([
  ['success', () => history('old A history')],
  ['failure', failure]
])('uses only the last request for A, B, A after an early %s', async (_, early) => {
  pick('A');
  pick('B');
  pick('A');
  await answer(1, early());
  expect(shown()).toEqual([]);
  expect(alertText()).toBe('');

  await answer(3, history('new A history'));
  await answer(2, history('B history'));
  expect(get(currentSession)).toBe('A');
  expect(shown()).toEqual(['new A history']);
});

it.each([
  ['success', () => history('A history')],
  ['failure', failure]
])('ignores a late %s after the user clears the session name', async (_, late) => {
  pick('A');
  typeName('');
  await answer(1, late());

  expect(get(currentSession)).toBeNull();
  expect(shown()).toEqual([]);
  expect(alertText()).toBe('');
});

it('ignores a late history after the user clears the chat', async () => {
  pick('A');
  clearMessages();
  await answer(1, history('A history'));

  expect(shown()).toEqual([]);
});

it('shows a failed load and loads the history on retry', async () => {
  pick('A');
  await answer(1, failure());
  expect(get(currentSession)).toBe('A');
  expect(shown()).toEqual([]);
  expect(alertText()).toContain('A');

  document.querySelector<HTMLButtonElement>('[role="alert"] button')!.click();
  flushSync();
  expect(alertText()).toBe('');
  await answer(2, history('A history'));
  expect(shown()).toEqual(['A history']);
});

it('removes the error when the user selects a different session', async () => {
  pick('A');
  await answer(1, failure());
  pick('B');
  expect(alertText()).toBe('');

  await answer(2, history('B history'));
  expect(shown()).toEqual(['B history']);
});

it('keeps a message that the user sends while the history loads', async () => {
  pick('A');
  messageStore.update((messages) => [...messages, { role: 'user', content: 'new prompt' }]);
  await answer(1, history('A history'));

  expect(shown()).toEqual(['A history', 'new prompt']);
});

it('ignores a late history after the user types a new session name', async () => {
  pick('A');
  typeName('new');
  await answer(1, history('A history'));

  expect(get(currentSession)).toBe('new');
  expect(shown()).toEqual([]);
});

it('loads the history when the user types the name of a saved session', async () => {
  typeName('A');
  expect(shown()).toEqual([]);
  await answer(1, history('A history'));

  expect(get(currentSession)).toBe('A');
  expect(shown()).toEqual(['A history']);
});

it('keeps the load when the name field loses focus without a change', async () => {
  pick('A');
  nameField().dispatchEvent(new Event('blur'));
  await answer(1, history('A history'));

  expect(requests).toHaveLength(2);
  expect(shown()).toEqual(['A history']);
});

it('keeps an unnamed chat when the user gives it a new name', () => {
  typeName('');
  messageStore.set([{ role: 'user', content: 'unnamed chat' }]);
  typeName('new');

  expect(get(currentSession)).toBe('new');
  expect(shown()).toEqual(['unnamed chat']);
});

it('shows the current session again after the user selects the placeholder', () => {
  typeName('new');
  pick('');

  expect(nameField().value).toBe('new');
});
