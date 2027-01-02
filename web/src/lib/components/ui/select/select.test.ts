import { readFileSync } from 'node:fs';
import { expect, it } from 'vitest';

const source = readFileSync(new URL('./select.svelte', import.meta.url), 'utf8');

it('passes the change event of the dropdown to the parent component', () => {
  expect(source).toMatch(/<select[^>]*\son:change\s/);
});
