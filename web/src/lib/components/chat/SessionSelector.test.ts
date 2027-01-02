// @vitest-environment jsdom
import { flushSync, mount, unmount } from 'svelte';
import { get } from 'svelte/store';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { currentSession, messageStore, pendingName, setSession } from '$lib/store/chat-store';
import { sessions, sessionsStatus } from '$lib/store/session-store';
import ChatInput from './ChatInput.svelte';
import ChatMessages from './ChatMessages.svelte';
import SessionManager from './SessionManager.svelte';
import SessionSelector from './SessionSelector.svelte';

// Some Node versions have a localStorage global that does not operate without a file.
vi.hoisted(() => {
  vi.stubGlobal('localStorage', { getItem: () => null, setItem() {}, removeItem() {} });
});

// Each history request waits until the test answers it.
let requests: { name: string; answer: (response: Response) => void }[];
let components: ReturnType<typeof mount>[];
// The file input of each open import dialog.
let fileDialogs: HTMLInputElement[];
// Each read of an import file waits until the test starts it.
let fileReads: (() => Promise<void>)[];
const readAsText = FileReader.prototype.readAsText;

const history = (text: string) => Response.json({ Messages: [{ role: 'user', content: text }] });
const failure = () => new Response(null, { status: 500 });
const shown = () => get(messageStore).map((message) => message.content);
const dropdown = () => document.querySelector('select')!;
const nameField = () => document.querySelector('input')!;
const prompt = () => document.querySelector('textarea')!;
const button = (label: string) =>
  document.querySelector<HTMLButtonElement>(`button[aria-label="${label}"]`)!;
const sendButton = () => document.querySelector<HTMLButtonElement>('button[name="send"]')!;
const retryButton = () => document.querySelector<HTMLButtonElement>('[role="alert"] button');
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

function typePrompt(text: string) {
  prompt().value = text;
  prompt().dispatchEvent(new Event('input', { bubbles: true }));
  flushSync();
}

function pressEnter() {
  prompt().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
  flushSync();
}

function send(text: string) {
  typePrompt(text);
  pressEnter();
}

// A reply that stays open until the test closes it.
function reply() {
  let controller: ReadableStreamDefaultController<Uint8Array>;
  const body = new ReadableStream<Uint8Array>({ start: (c) => void (controller = c) });
  return {
    response: new Response(body),
    async write(content: string) {
      const line = `data: ${JSON.stringify({ type: 'content', format: 'plain', content })}\n\n`;
      controller.enqueue(new TextEncoder().encode(line));
      await settle();
    },
    async close() {
      controller.close();
      await settle();
    }
  };
}

// Chooses a file in an import dialog.
function chooseFile(dialog: number, content: string) {
  const messages = [{ role: 'user', content }];
  const file = new File([JSON.stringify(messages)], 'session.json');
  Object.defineProperty(fileDialogs[dialog], 'files', { value: [file] });
  fileDialogs[dialog].dispatchEvent(new Event('change'));
}

async function readFile(index = 0) {
  await settle();
  await fileReads[index]();
  await settle();
}

// Starts a visit with an unnamed chat and a session list that has not arrived.
// Returns the index of the names request, which the test answers.
async function remountChat() {
  for (const component of components) await unmount(component);
  setSession(null);
  sessions.set([]);
  sessionsStatus.set('idle');
  const names = requests.length;
  components = [SessionSelector, SessionManager, ChatInput].map((component) =>
    mount(component, { target: document.body })
  );
  flushSync();
  return names;
}

// Answers the names request, then the request for each session in it.
async function answerNames(index: number, names: string[]) {
  await answer(index, Response.json(names));
  for (let i = 0; i < names.length; i++) {
    await answer(index + 1 + i, Response.json({ Messages: [] }));
  }
}

async function answer(index: number, response: Response) {
  requests[index].answer(response);
  await settle();
}

beforeEach(async () => {
  vi.spyOn(console, 'error').mockImplementation(() => {});
  vi.spyOn(console, 'log').mockImplementation(() => {});
  fileDialogs = [];
  vi.spyOn(HTMLInputElement.prototype, 'click').mockImplementation(function (this: HTMLInputElement) {
    fileDialogs.push(this);
  });
  fileReads = [];
  vi.spyOn(FileReader.prototype, 'readAsText').mockImplementation(function (this: FileReader, file) {
    fileReads.push(
      () =>
        new Promise((resolve) => {
          this.addEventListener('loadend', () => resolve());
          readAsText.call(this, file);
        })
    );
  });
  setSession(null);
  sessions.set([]);
  pendingName.set(null);
  sessionsStatus.set('idle');
  requests = [];
  vi.stubGlobal('fetch', async (url: string) =>
    url.endsWith('/names') ? Response.json(['A', 'B', 'C']) : history('list')
  );
  components = [SessionSelector, SessionManager, ChatInput].map((component) =>
    mount(component, { target: document.body })
  );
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
  for (const component of components) await unmount(component);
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
  button('Clear Chat').click();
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

it.each([
  ['Enter', pressEnter],
  ['the send button', () => sendButton().click()]
])('does not send with %s until the history loads, and keeps the draft', async (_, submit) => {
  pick('A');
  typePrompt('new prompt');
  expect(sendButton().disabled).toBe(true);
  submit();
  await settle();
  expect(requests).toHaveLength(2);
  expect(shown()).toEqual([]);
  expect(prompt().value).toBe('new prompt');

  // The history can contain the same text. The two messages are different turns.
  await answer(1, history('new prompt'));
  expect(shown()).toEqual(['new prompt']);
  expect(sendButton().disabled).toBe(false);
  submit();
  await settle();
  expect(requests[2].name).toBe('chat');
  expect(shown().slice(0, 2)).toEqual(['new prompt', 'new prompt']);

  const stream = reply();
  await answer(2, stream.response);
  await stream.close();
});

it('stays blocked until the last of two overlapping loads completes', async () => {
  pick('A');
  pick('B');
  await answer(1, history('A history'));
  send('draft');
  expect(requests).toHaveLength(3);

  await answer(2, history('B history'));
  expect(sendButton().disabled).toBe(false);
});

it('lets the user send after Clear Chat cancels a load', async () => {
  pick('A');
  button('Clear Chat').click();
  send('new prompt');
  await settle();
  await answer(1, history('A history'));
  const stream = reply();
  await answer(2, stream.response);
  await stream.write('reply');
  await stream.close();

  expect(shown()).toEqual(['new prompt', 'reply']);
});

it('removes Retry when the user sends a prompt after a failed load', async () => {
  pick('A');
  await answer(1, failure());
  typePrompt('new prompt');
  const retry = retryButton()!;
  pressEnter();
  expect(retryButton()).toBeNull();

  retry.click();
  await settle();
  expect(requests.map((request) => request.name)).toEqual(['C', 'A', 'chat']);
  const stream = reply();
  await answer(2, stream.response);
  await stream.write('reply');
  await stream.close();
  expect(shown()).toEqual(['new prompt', 'reply']);
  expect(retryButton()).toBeNull();
});

it('removes the error and Retry when the user clears the chat', async () => {
  pick('A');
  await answer(1, failure());
  button('Clear Chat').click();
  flushSync();

  expect(retryButton()).toBeNull();
});

it('removes the error and Retry when the user imports a file', async () => {
  pick('A');
  await answer(1, failure());
  button('Load Session').click();
  // The dialog does not change the chat, because the user can cancel it.
  expect(retryButton()).not.toBeNull();
  chooseFile(0, 'imported');
  await readFile();

  expect(shown()).toEqual(['imported']);
  expect(retryButton()).toBeNull();
});

it('keeps the imported messages when an earlier history arrives late', async () => {
  pick('A');
  button('Load Session').click();
  chooseFile(0, 'imported');
  await readFile();
  await answer(1, history('A history'));

  expect(shown()).toEqual(['imported']);
  expect(sendButton().disabled).toBe(true);
  typePrompt('next');
  expect(sendButton().disabled).toBe(false);
});

it.each([
  ['selects a session', async () => {
    pick('A');
    await answer(1, history('A history'));
  }, ['A history']],
  ['clears the chat', () => button('Clear Chat').click(), []],
  ['sends a prompt', async () => {
    send('new prompt');
    await settle();
    const stream = reply();
    await answer(1, stream.response);
    await stream.write('reply');
    await stream.close();
  }, ['C history', 'new prompt', 'reply']]
])('ignores an import when the user %s before the file is read', async (_, act, expected) => {
  button('Load Session').click();
  chooseFile(0, 'imported');
  await act();
  await readFile();

  expect(shown()).toEqual(expected);
});

it.each([
  ['first', [0, 1]],
  ['last', [1, 0]]
])('uses only the last of two imports when the earlier file is read %s', async (_, order) => {
  button('Load Session').click();
  button('Load Session').click();
  chooseFile(0, 'earlier');
  chooseFile(1, 'later');
  for (const index of order) await readFile(index);

  expect(shown()).toEqual(['later']);
});

// Events on disabled controls make sure that the handlers also refuse the change.
function tryToChangeTheChat() {
  flushSync();
  expect(nameField().disabled).toBe(true);
  expect(dropdown().disabled).toBe(true);
  for (const label of ['Clear Chat', 'Load Session', 'Revert Last Message']) {
    expect(button(label).disabled).toBe(true);
    button(label).disabled = false;
    button(label).click();
    button(label).disabled = true;
  }
  pick('A');
  expect(dropdown().value).toBe('C');
  typeName('B');
  typeName('other');
  typeName('');
  expect(nameField().value).toBe('C');
  send('second prompt');
  expect(get(currentSession)).toBe('C');
  expect(fileDialogs).toHaveLength(0);
}

it('keeps the chat and the session until the reply is complete', async () => {
  send('question');
  await settle();
  tryToChangeTheChat();
  const stream = reply();
  await answer(1, stream.response);
  await stream.write('part 1');
  tryToChangeTheChat();
  await stream.write(', part 2');
  expect(shown()).toEqual(['C history', 'question', 'part 1, part 2']);
  await stream.close();

  expect(requests).toHaveLength(2);
  expect(prompt().value).toBe('second prompt');
  expect(dropdown().disabled).toBe(false);
  pick('A');
  await answer(2, history('A history'));
  expect(shown()).toEqual(['A history']);
});

it('keeps the chat and the session while a YouTube transcript loads', async () => {
  send('https://youtu.be/abc');
  await settle();
  tryToChangeTheChat();
  expect(requests).toHaveLength(2);

  await answer(1, Response.json({ transcript: 'words' }));
  expect(requests[2].name).toBe('chat');
  const stream = reply();
  await answer(2, stream.response);
  await stream.write('summary');
  await stream.close();
  expect(shown()).toEqual(['C history', 'https://youtu.be/abc', 'summary']);
});

it('lets the user change the session after a request fails', async () => {
  send('question');
  await settle();
  tryToChangeTheChat();
  await answer(1, failure());
  expect(shown()).toHaveLength(3);

  pick('A');
  await answer(2, history('A history'));
  expect(shown()).toEqual(['A history']);
});

it('keeps the lock when the chat page closes and opens again during a reply', async () => {
  send('question');
  await settle();
  await unmount(components.pop()!);
  components.push(mount(ChatInput, { target: document.body }));
  tryToChangeTheChat();
  const stream = reply();
  await answer(1, stream.response);
  await stream.write('reply');
  await stream.close();

  expect(requests).toHaveLength(2);
  expect(shown()).toEqual(['C history', 'question', 'reply']);
});

it('does not send with Enter until the attached file is read', async () => {
  let finishRead!: (text: string) => void;
  const file = new File([], 'notes.txt');
  file.text = () => new Promise((resolve) => (finishRead = resolve));
  const input = document.querySelector<HTMLInputElement>('input[name="file-upload"]')!;
  Object.defineProperty(input, 'files', { value: [file], writable: true });
  input.dispatchEvent(new Event('change', { bubbles: true }));
  send('question');
  await settle();
  expect(requests).toHaveLength(1);
  expect(prompt().value).toBe('question');

  finishRead('file text');
  await settle();
  expect(sendButton().disabled).toBe(false);
  expect(document.body.textContent).toContain('1 file attached');
});

it('shows the progress dots only on the reply that streams', async () => {
  messageStore.set([{ role: 'assistant', content: 'old reply', format: 'plain' }]);
  send('question');
  await settle();
  const stream = reply();
  await answer(1, stream.response);
  await stream.write('new reply');
  components.push(mount(ChatMessages, { target: document.body }));
  flushSync();

  const items = [...document.querySelectorAll('.message-item')];
  expect(items.map((item) => !!item.querySelector('.loading-indicator'))).toEqual([false, false, true]);
  await unmount(components.pop()!);
  await stream.close();
});

it('waits for the session list before it decides whether a typed name is saved', async () => {
  const names = await remountChat();
  messageStore.set([{ role: 'user', content: 'unrelated chat' }]);
  typePrompt('question');
  typeName('A');

  expect(requests).toHaveLength(names + 1);
  expect(sendButton().disabled).toBe(true);
  pressEnter();
  await settle();
  expect(requests).toHaveLength(names + 1);
  expect(prompt().value).toBe('question');
  expect(shown()).toEqual(['unrelated chat']);

  await answerNames(names, ['A', 'B']);
  const loadA = requests.length - 1;
  expect(requests[loadA].name).toBe('A');
  await answer(loadA, history('A history'));
  expect(get(currentSession)).toBe('A');
  expect(shown()).toEqual(['A history']);
  expect(sendButton().disabled).toBe(false);
});

it('keeps a typed new name as a new name when the list arrives', async () => {
  const names = await remountChat();
  messageStore.set([{ role: 'user', content: 'unnamed chat' }]);
  typeName('new');
  await answerNames(names, ['A']);

  expect(get(currentSession)).toBe('new');
  expect(shown()).toEqual(['unnamed chat']);
  expect(requests).toHaveLength(names + 2);
});

it('does not replace the text the user types while the list loads', async () => {
  const names = await remountChat();
  nameField().value = 'A-in-progress';
  nameField().dispatchEvent(new Event('input', { bubbles: true }));
  await answerNames(names, ['A']);

  expect(nameField().value).toBe('A-in-progress');
});

it('keeps a typed name pending when the list fails, and Retry applies it', async () => {
  const names = await remountChat();
  typePrompt('question');
  typeName('A');
  await answer(names, failure());

  expect(alertText()).toContain('session list');
  expect(sendButton().disabled).toBe(true);
  expect(get(currentSession)).toBeNull();
  expect(nameField().value).toBe('A');

  document.querySelector<HTMLButtonElement>('[role="alert"] button')!.click();
  flushSync();
  await answerNames(names + 1, ['A']);
  await answer(requests.length - 1, history('A history'));
  expect(get(currentSession)).toBe('A');
  expect(shown()).toEqual(['A history']);
});

it('drops a typed name when the user clears the field before the list arrives', async () => {
  const names = await remountChat();
  typeName('A');
  typeName('');
  await answerNames(names, ['A']);

  expect(get(currentSession)).toBeNull();
  expect(requests).toHaveLength(names + 2);
});

it('naming an unnamed chat cancels a pending import and keeps the chat', async () => {
  setSession(null);
  messageStore.set([{ role: 'user', content: 'unnamed chat' }]);
  button('Load Session').click();
  chooseFile(0, 'old file');
  typeName('New name');
  await readFile();

  expect(get(currentSession)).toBe('New name');
  expect(shown()).toEqual(['unnamed chat']);
});

it('a file picker that is cancelled does not stop a history load', async () => {
  pick('A');
  button('Load Session').click();
  await answer(1, history('A history'));

  expect(shown()).toEqual(['A history']);
});
