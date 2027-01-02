<script lang="ts">
  import { Select } from "$lib/components/ui/select";
  import { Label } from "$lib/components/ui/label";
  import { chooseSession, currentSession, failedSession, loadSession, pendingName, streamingStore } from '$lib/store/chat-store';
  import { sessionAPI, sessions, sessionsStatus } from '$lib/store/session-store';
  import { onMount } from 'svelte';

  // The field shows the name that waits for the session list, or else the current session.
  let sessionInput = $pendingName ?? $currentSession ?? '';

  $: sessionsList = $sessions?.map(s => s.Name) ?? [];

  function handleSessionInput() {
    chooseSession(sessionInput);
    showSession();
  }

  function handleSessionSelect() {
    // The placeholder option has an empty value. It restores the session name.
    if (sessionInput) chooseSession(sessionInput);
    showSession();
  }

  function showSession() {
    sessionInput = $pendingName ?? $currentSession ?? '';
  }

  onMount(async () => {
    try {
      await sessionAPI.loadSessions();
    } catch (error) {
      console.error('Failed to load sessions:', error);
    }
  });
</script>

<div>
  <Label for="session-input" class="text-xs text-white/70 mb-1 block">Session Name</Label>
  <input
    id="session-input"
    type="text"
    bind:value={sessionInput}
    disabled={$streamingStore}
    on:blur={handleSessionInput}
    on:keydown={(e) => e.key === 'Enter' && handleSessionInput()}
    placeholder="Enter session name..."
    class="w-full px-3 py-2 text-sm bg-primary-800/30 border-none rounded-md hover:bg-primary-800/40 transition-colors text-white placeholder-white/50 focus:ring-1 focus:ring-white/20 focus:outline-none disabled:cursor-not-allowed disabled:opacity-50"
  />
  {#if sessionsList.length > 0}
    <Select
      bind:value={sessionInput}
      disabled={$streamingStore}
      on:change={handleSessionSelect}
      class="mt-2 bg-primary-800/30 border-none hover:bg-primary-800/40 transition-colors"
    >
      <option value="">Load existing session...</option>
      {#each sessionsList as session}
        <option value={session}>{session}</option>
      {/each}
    </Select>
  {/if}
  {#if $pendingName && $sessionsStatus === 'failed'}
    <p role="alert" class="mt-2 text-xs text-red-300">
      Could not load the session list, so {$pendingName} is not applied yet.
      <button type="button" class="underline" on:click={() => sessionAPI.loadSessions()}>Retry</button>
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
