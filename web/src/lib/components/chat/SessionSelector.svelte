<script lang="ts">
  import { Select } from "$lib/components/ui/select";
  import { Label } from "$lib/components/ui/label";
  import { currentSession, failedSession, loadSession, setSession, streamingStore } from '$lib/store/chat-store';
  import { sessionAPI } from '$lib/store/session-store';
  import { onMount } from 'svelte';

  let sessionInput = $currentSession ?? '';
  let names: string[] = [];
  let namesState: 'loading' | 'ready' | 'failed' = 'loading';

  // The answer sets only this selector's state. A selector that has unmounted
  // has no view left to update, so its late answer changes nothing visible.
  function loadNames() {
    namesState = 'loading';
    sessionAPI.listSessionNames().then(
      (list) => {
        names = list;
        namesState = 'ready';
      },
      (error) => {
        console.error('Failed to load session names:', error);
        namesState = 'failed';
      }
    );
  }

  // Naming waits for the list. Until then, the field and the dropdown are disabled.
  function handleSessionInput() {
    if (namesState !== 'ready') return;
    const name = sessionInput.trim() || null;
    if (name !== $currentSession) {
      if (name && names.includes(name)) loadSession(name);
      else setSession(name);
    }
    sessionInput = $currentSession ?? '';
  }

  function handleSessionSelect() {
    // The placeholder option has an empty value. It keeps the current session.
    if (sessionInput) handleSessionInput();
    else sessionInput = $currentSession ?? '';
  }

  onMount(loadNames);
</script>

<div>
  <Label for="session-input" class="text-xs text-white/70 mb-1 block">Session Name</Label>
  <input
    id="session-input"
    type="text"
    bind:value={sessionInput}
    disabled={namesState !== 'ready' || $streamingStore}
    on:blur={handleSessionInput}
    on:keydown={(e) => e.key === 'Enter' && handleSessionInput()}
    placeholder="Enter session name..."
    class="w-full px-3 py-2 text-sm bg-primary-800/30 border-none rounded-md hover:bg-primary-800/40 transition-colors text-white placeholder-white/50 focus:ring-1 focus:ring-white/20 focus:outline-none disabled:cursor-not-allowed disabled:opacity-50"
  />
  {#if names.length > 0}
    <Select
      bind:value={sessionInput}
      disabled={namesState !== 'ready' || $streamingStore}
      on:change={handleSessionSelect}
      class="mt-2 bg-primary-800/30 border-none hover:bg-primary-800/40 transition-colors"
    >
      <option value="">Load existing session...</option>
      {#each names as session}
        <option value={session}>{session}</option>
      {/each}
    </Select>
  {/if}
  {#if namesState === 'failed'}
    <p role="alert" class="mt-2 text-xs text-red-300">
      Could not load the session list.
      <button type="button" class="underline" on:click={loadNames}>Retry</button>
    </p>
  {/if}
  {#if $failedSession}
    {@const name = $failedSession}
    <p role="alert" class="mt-2 text-xs text-red-300">
      Could not load the history of {name}.
      <button type="button" class="underline" on:click={() => loadSession(name)}>Retry</button>
    </p>
  {/if}
</div>
