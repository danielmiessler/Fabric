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
import { sessionAPI } from "$lib/store/session-store";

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

// Each increase cancels the history load in progress.
let loadCount = 0;
// The most recent file import. Null cancels the import in progress.
let pendingImport: symbol | null = null;

// New work in the chat makes a history load, a failed load and a file import obsolete.
function cancelPending() {
	loadCount++;
	pendingImport = null;
	historyLoading.set(false);
	failedSession.set(null);
}

// A reply changes the messages until it is complete. During that time, the
// functions below do not change the session or the messages.
export function startReply(): boolean {
	if (get(streamingStore) || get(historyLoading)) return false;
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
	}
};

export async function loadSession(sessionName: string) {
	if (get(streamingStore)) return;
	currentSession.set(sessionName);
	clearMessages();
	const load = loadCount;
	historyLoading.set(true);
	try {
		const history = await sessionAPI.loadSessionMessages(sessionName);
		if (load === loadCount) messageStore.set(history);
	} catch {
		if (load === loadCount) failedSession.set(sessionName);
	} finally {
		if (load === loadCount) historyLoading.set(false);
	}
}

// Returns false if newer work made the import obsolete.
export async function importMessages(): Promise<boolean> {
	if (get(streamingStore)) return false;
	const request = Symbol();
	pendingImport = request;
	const messages = await sessionAPI.importFromFile();
	if (pendingImport !== request) return false;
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
