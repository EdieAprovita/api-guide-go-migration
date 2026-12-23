import assert from 'node:assert/strict';
import { mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { spawnSync } from 'node:child_process';
import test from 'node:test';

test('OpenAPI validator rejects unresolved local references', async () => {
  const dir = await mkdtemp(join(tmpdir(), 'api-guide-openapi-'));
  try {
    const fixture = join(dir, 'invalid.yaml');
    await writeFile(fixture, [
      'openapi: 3.0.0', 'paths:', '  /sample:', '    get:', '      responses:',
      '        "200":', '          description: OK', '          content:',
      '            application/json:', '              schema:',
      '                $ref: "#/components/schemas/Missing"', 'components:', '  schemas: {}',
    ].join('\n'));
    const result = spawnSync('ruby', ['scripts/validate-openapi.rb', fixture], { encoding: 'utf8' });
    assert.notEqual(result.status, 0);
    assert.match(result.stderr, /unresolved #\/components\/schemas\/Missing/);
  } finally {
    await rm(dir, { recursive: true, force: true });
  }
});
