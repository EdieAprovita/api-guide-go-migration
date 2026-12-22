import assert from 'node:assert/strict';
import { mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import { compareMatrix, discoverFixtures } from './staging-gate.mjs';

test('discovers and compares every contract fixture', async () => {
  const fixtureDir = await mkdtemp(join(tmpdir(), 'api-guide-staging-gate-'));
  try {
    await writeFile(join(fixtureDir, 'b-cases.json'), JSON.stringify([
      { name: 'second', path: '/second', expectedStatus: 200 },
    ]));
    await writeFile(join(fixtureDir, 'a-cases.json'), JSON.stringify([
      { name: 'first', path: '/first', expectedStatus: 200 },
    ]));

    assert.deepEqual(
      (await discoverFixtures(fixtureDir)).map((path) => path.split('/').pop()),
      ['a-cases.json', 'b-cases.json'],
    );
    const result = await compareMatrix({
      nodeBase: 'http://node.test',
      goBase: 'http://go.test',
      fixtureDir,
      fetchImpl: async () => new Response('{}', { status: 200 }),
    });
    assert.equal(result.fixtures, 2);
    assert.equal(result.cases, 2);
    assert.deepEqual(result.failures, []);
  } finally {
    await rm(fixtureDir, { recursive: true, force: true });
  }
});

test('rejects credentials embedded in base URLs', async () => {
  await assert.rejects(
    () => compareMatrix({
      nodeBase: 'https://user:password@example.test',
      goBase: 'https://go.example.test',
      fixtureDir: '/does-not-matter',
    }),
    /without embedded credentials/,
  );
});
