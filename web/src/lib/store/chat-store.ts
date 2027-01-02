import { derived, get, writable } from "svelte/store";
import { browser } from "$app/env";
import type {
	ChatState,
	Message,
	StreamResponse,
} from "$lib/interfaces/chat-interface";
import { ChatError, ChatService } from "$lib/services/ChatService";
import { languageStore } from "$lib/store/language-store";
import { selectedPatternName } from "$lib/store/pattern-store";
import { sessionAPI, sessions, sessionsStatus } from "$lib/store/session-store";

const chatService = new ChatService();

const MESSAGES_STORAGE_KEY = "chat_messages";

const initialMessages = browser
	? JSON.parse(localStorage.getItem(MESSAGES_STORAGE_KEY) || "[]")
	: [];

export const messageStore = writable<Message[]>(initialMessages);
export const streamingStore = writable<boolean>(false);
export const errorStore = writable<string | null>(null);
export const currentSession = writable<string | null>(null);
export const historyLoading = writable<boolean>(false);
// The session whose history did not load.
export const failedSession = writable<string | null>(null);
// A typed name that waits for the session list.
export const pendingName = writable<string | null>(null);

if (browser) {
	messageStore.subscribe(($messages) => {
		localStorage.setItem(MESSAGES_STORAGE_KEY, JSON.stringify($messages));
	});
}

export const chatState = derived(
	[messageStore, streamingStore],
	([$messages, $streaming]) => ({
		messages: $messages,
		isStreaming: $streaming,
	}),
);

function handleError(error: Error | string) {
	const errorMessage =
		error instanceof ChatError
			? `${error.code}: ${error.message}`
			: error instanceof Error
				? error.message
				: error;

	errorStore.set(errorMessage);
	streamingStore.set(false);
	return errorMessage;
}

// Each change that makes a history load or a file import obsolete increases this number.
let generation = 0;

// New work in the chat makes a history load, a failed load and a file import obsolete.
function cancelPending() {
	generation++;
	historyLoading.set(false);
	failedSession.set(null);
}

// A reply changes the messages until it is complete. During that time, the
// functions below do not change the session or the messages. A name that waits
// for the session list also blocks the reply, because it may name another session.
export function startReply(): boolean {
	if (get(streamingStore) || get(historyLoading) || get(pendingName)) return false;
	cancelPending();
	streamingStore.set(true);
	return true;
}

export const setSession = (sessionName: string | null) => {
	if (get(streamingStore)) return;
	const previous = get(currentSession);
	currentSession.set(sessionName);
	// A chat without a name keeps its messages when the user gives it a name.
	if (!sessionName || (previous && previous !== sessionName)) {
		clearMessages();
	} else if (previous !== sessionName) {
		// An import still open would replace the chat, so it is cancelled.
		cancelPending();
	}
};

export async function loadSession(sessionName: string) {
	if (get(streamingStore)) return;
	currentSession.set(sessionName);
	clearMessages();
	const load = generation;
	historyLoading.set(true);
	try {
		const history = await sessionAPI.loadSessionMessages(sessionName);
		if (load === generation) messageStore.set(history);
	} catch {
		if (load === generation) failedSession.set(sessionName);
	} finally {
		if (load === generation) historyLoading.set(false);
	}
}

// A name typed before the session list arrives waits for it.
export function chooseSession(input: string) {
	const name = input.trim() || null;
	if (name && get(sessionsStatus) !== "ready") {
		pendingName.set(name);
		return;
	}
	commitSession(name);
}

// A saved name loads its history. Any other name keeps the chat.
function commitSession(name: string | null) {
	pendingName.set(null);
	const saved = get(sessions).some((session) => session.Name === name);
	if (name && saved && name !== get(currentSession)) {
		loadSession(name);
	} else {
		setSession(name);
	}
}

sessionsStatus.subscribe((status) => {
	const name = get(pendingName);
	if (status === "ready" && name) commitSession(name);
});

// Each import request increases this number. Only the last request can apply.
let importCount = 0;

// Returns false if newer work or a newer import made this import obsolete.
// Opening the file dialog does not change the generation, so a cancelled dialog
// does not stop a history load.
export async function importMessages(): Promise<boolean> {
	if (get(streamingStore)) return false;
	const request = ++importCount;
	const load = generation;
	const messages = await sessionAPI.importFromFile();
	if (request !== importCount || load !== generation) return false;
	clearMessages();
	messageStore.set(messages);
	return true;
}

export const clearMessages = () => {
	if (get(streamingStore)) return;
	cancelPending();
	messageStore.set([]);
	errorStore.set(null);
	if (typeof localStorage !== "undefined") {
		localStorage.removeItem(MESSAGES_STORAGE_KEY);
	}
};

export const revertLastMessage = () => {
	if (get(streamingStore)) return;
	messageStore.update((messages) => messages.slice(0, -1));
};

export async function sendMessage(
	content: string,
	systemPromptText?: string,
	isSystem: boolean = false,
) {
	try {
		console.log("\n=== Message Processing Start ===");
		console.log("1. Initial state:", {
			isSystem,
			hasSystemPrompt: !!systemPromptText,
			currentLanguage: get(languageStore),
			pattern: get(selectedPatternName),
		});

		const $streaming = get(streamingStore);
		if ($streaming) {
			throw new ChatError(
				"Message submission blocked - already streaming",
				"STREAMING_BLOCKED",
			);
		}

		streamingStore.set(true);
		errorStore.set(null);

		messageStore.update((messages) => [
			...messages,
			{
				role: isSystem ? "system" : "user",
				content,
			},
		]);

		console.log("2. Message added:", {
			role: isSystem ? "system" : "user",
			language: get(languageStore),
		});

		if (!isSystem) {
			console.log("3. Preparing chat stream:", {
				language: get(languageStore),
				pattern: get(selectedPatternName),
				hasSystemPrompt: !!systemPromptText,
			});

			const stream = await chatService.streamChat(content, systemPromptText);
			console.log("4. Stream created");

			await chatService.processStream(
				stream,
				(content: string, response?: StreamResponse) => {
					messageStore.update((messages) => {
						const newMessages = [...messages];
						const lastMessage = newMessages[newMessages.length - 1];

						if (lastMessage?.role === "assistant") {
							lastMessage.content += content;
							lastMessage.format = response?.format;
							console.log("Message updated:", {
								role: "assistant",
								format: lastMessage.format,
							});
						} else {
							newMessages.push({
								role: "assistant",
								content,
								format: response?.format,
							});
						}

						return newMessages;
					});
				},
				(error) => {
					handleError(error);
				},
			);
		}

		streamingStore.set(false);
	} catch (error) {
		if (error instanceof Error) {
			handleError(error);
		} else {
			handleError(String(error));
		}
		throw error;
	}
}

export type { ChatState, Message };
