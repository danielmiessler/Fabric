import { createStorageAPI } from '$lib/api/base';
import type { Session } from '$lib/interfaces/session-interface';
import type { Message } from '$lib/interfaces/chat-interface';
import { get, writable } from 'svelte/store';
import { openFileDialog, readFileAsJson, saveToFile } from '../utils/file-utils';
import { toastService } from '../services/toast-service';

export const sessions = writable<Session[]>([]);
// The state of the last request for the session names. A name can be applied only when it is ready.
export const sessionsStatus = writable<'idle' | 'loading' | 'ready' | 'failed'>('idle');

interface StoredMessage {
  role: string;
  content?: string | { type?: string; text?: string }[];
}

// The server sends the session as { Name, Messages }. Messages is null for an
// empty session, and one entry can also be null. A meta message is not part of
// the conversation, and the server does not send it to the model. The content
// is a list of parts when the message has an attachment.
function chatMessages(data: { Messages?: (StoredMessage | null)[] | null }): Message[] {
  return (data.Messages ?? []).flatMap((message) => {
    if (!message || message.role === 'meta') return [];
    const content = Array.isArray(message.content)
      ? message.content.flatMap((part) => part.text ?? []).join('\n')
      : message.content ?? '';
    return [{ role: message.role as Message['role'], content }];
  });
}

export const sessionAPI = {
  ...createStorageAPI<Session>('sessions'),

  async loadSessions() {
    sessionsStatus.set('loading');
    try {
      const response = await fetch(`/api/sessions/names`);
      const sessionNames: string[] = await response.json();

      if (!sessionNames) {
        sessions.set([]);
        sessionsStatus.set('ready');
        return [];
      }

      const sessionPromises = sessionNames.map(async (name: string) => {
        try {
          const response = await fetch(`/api/sessions/${name}`);
          const data = await response.json();
          return {
            Name: name,
            Message: chatMessages(data),
            Session: data.Session
          };
        } catch (error) {
          console.error(`Error loading session ${name}:`, error);
          return {
            Name: name,
            Message: [],
            Session: ""
          };
        }
      });

      const sessionsData = await Promise.all(sessionPromises);
      sessions.set(sessionsData);
      sessionsStatus.set('ready');
      return sessionsData;
    } catch (error) {
      console.error('Error loading sessions:', error);
      sessions.set([]);
      sessionsStatus.set('failed');
      return [];
    }
  },


  selectSession(sessionName: string) {
    const allSessions = get(sessions);
    const selectedSession = allSessions.find(session => session.Name === sessionName);
    if (selectedSession) {
      sessions.set([selectedSession]);
    } else {
      sessions.set([]);
    }
  },

  async exportToFile(messages: Message[]) {
    try {
      await saveToFile(messages, 'session-history.json');
      toastService.success('Session exported successfully');
    } catch (error) {
      toastService.error('Failed to export session');
      throw error;
    }
  },

  async importFromFile(): Promise<Message[]> {
    try {
      const file = await openFileDialog('.json');
      if (!file) {
        throw new Error('No file selected');
      }

      const content = await readFileAsJson<Message[]>(file);
      if (!Array.isArray(content)) {
        throw new Error('Invalid session file format');
      }

      return content;
    } catch (error) {
      toastService.error(error instanceof Error ? error.message : 'Failed to import session');
      throw error;
    }
  },

  async loadSessionMessages(sessionName: string): Promise<Message[]> {
    try {
      const response = await fetch(`/api/sessions/${sessionName}`);
      if (!response.ok) {
        throw new Error(`Failed to load session: ${response.statusText}`);
      }
      return chatMessages(await response.json());
    } catch (error) {
      console.error(`Error loading session messages for ${sessionName}:`, error);
      throw error;
    }
  }
};
