// See https://svelte.dev/docs/kit/types#app.d.ts for the App interfaces
// and for how to import types into this file.
declare namespace App {
}

declare module '*.md' {
  import type { Component } from 'svelte';
  const component: Component;
  export default component;
}
