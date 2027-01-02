<script lang="ts">
  import { RotateCcw, Trash2, Save, Copy, File as FileIcon } from 'lucide-svelte';
  import { sessionAPI } from '$lib/store/session-store';
  import { chatState, clearMessages, importMessages, revertLastMessage, currentSession, streamingStore } from '$lib/store/chat-store';
  import { Button } from '$lib/components/ui/button';
  import { toastService } from '$lib/services/toast-service';
  
  $: sessionName = $currentSession;
  
  async function saveSession() {
    try {
      await sessionAPI.exportToFile($chatState.messages);
    } catch (error) {
      console.error('Failed to save session:', error);
    }
  }

  async function loadSession() {
    try {
      if (await importMessages()) {
        toastService.success('Session imported successfully');
      }
    } catch (error) {
      console.error('Failed to load session:', error);
    }
  }

  async function copyToClipboard() {
    try {
      await navigator.clipboard.writeText($chatState.messages.map(m => m.content).join('\n'));
      toastService.success('Chat copied to clipboard!');
    } catch (err) {
      toastService.error('Failed to copy transcript');
    }
  }
</script>

<div class="p-1 m-1 mr-2">
  <div class="flex gap-2">
    <Button variant="outline" size="icon" aria-label="Revert Last Message" disabled={$streamingStore} on:click={revertLastMessage}>
        <RotateCcw class="h-4 w-4" />
    </Button>
    <Button variant="outline" size="icon" aria-label="Clear Chat" disabled={$streamingStore} on:click={clearMessages}>
        <Trash2 class="h-4 w-4" />
    </Button>
    <Button variant="outline" size="icon" aria-label="Copy Chat" on:click={copyToClipboard}>
        <Copy class="h-4 w-4" />
    </Button>
    <Button variant="outline" size="icon" aria-label="Load Session" disabled={$streamingStore} on:click={loadSession}>
        <FileIcon class="h-4 w-4" />
    </Button>
    <Button variant="outline" size="icon" aria-label="Save Session" on:click={saveSession}>
        <Save class="h-4 w-4" />
    </Button>
  </div>
</div>
