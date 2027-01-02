import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { readFile } from 'node:fs/promises';
import { setTimeout as delay } from 'node:timers/promises';

const fixtures = JSON.parse(await readFile(new URL('./fixtures/production-ui.json', import.meta.url), 'utf8'));
const port = 4179;
const origin = `http://127.0.0.1:${port}`;
const server = spawn(process.execPath, ['node_modules/vite/bin/vite.js', 'preview', '--host', '127.0.0.1', '--port', String(port), '--strictPort'], {
  stdio: 'inherit',
  env: { ...process.env, FABRIC_BASE_URL: 'http://127.0.0.1:1' }
});
let startupError;
server.on('error', (error) => { startupError = error; });

try {
  let ready = false;
  for (let attempt = 0; attempt < 100; attempt++) {
    if (startupError) throw startupError;
    if (server.exitCode !== null) throw new Error(`Preview exited with ${server.exitCode}`);
    try {
      await fetch(origin, { signal: AbortSignal.timeout(500) });
      ready = true;
      break;
    } catch {
      await delay(200);
    }
  }
  assert.ok(ready, 'Preview did not start');
  for (const fixture of fixtures) {
    const response = await fetch(origin + fixture.path, { signal: AbortSignal.timeout(10000) });
    assert.equal(response.status, 200, fixture.path);
    const html = await response.text();
    for (const expected of fixture.contains) {
      assert.ok(html.includes(expected), `${fixture.path} is missing ${expected}`);
    }
    console.log(`Passed ${fixture.path}`);
  }
} finally {
  server.kill();
}
