import { createStorageAPI } from '$lib/api/base';
import type { Session } from '$lib/interfaces/session-interface';
import type { Message } from '$lib/interfaces/chat-interface';
import { openFileDialog, readFileAsJson, saveToFile } from '../utils/file-utils';
import { toastService } from '../services/toast-service';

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

  // Fetches the names only. The history of a session loads when the user selects it.
  async listSessionNames(): Promise<string[]> {
    const response = await fetch('/api/sessions/names');
    if (!response.ok) {
      throw new Error(`Failed to load session names: ${response.statusText}`);
    }
    const names: string[] | null = await response.json();
    if (names !== null && !Array.isArray(names)) {
      throw new Error('Invalid session names');
    }
    return names ?? [];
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
