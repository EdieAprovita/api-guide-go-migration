import { createServer } from 'node:http';
import { after, before, test } from 'node:test';
import assert from 'node:assert/strict';
import { compareTargets } from './contract-compare.mjs';

const id = '000000000000000000000001';
let servers;

function startServer() {
  const server = createServer((req, res) => {
    const path = req.url ?? '';
    if (path.endsWith('/not-an-object-id')) {
      res.writeHead(400, { 'content-type': 'application/json' });
      res.end(JSON.stringify({ success: false, message: 'Invalid ID format' }));
      return;
    }
    if (path.endsWith('000000000000000000000002')) {
      res.writeHead(404, { 'content-type': 'application/json' });
      res.end(JSON.stringify({ success: false, message: 'Restaurant not found' }));
      return;
    }
    const etag = '"contract-fixture"';
    if (req.headers['if-none-match'] === etag) {
      res.writeHead(304, { etag });
      res.end();
      return;
    }
    res.writeHead(200, { 'content-type': 'application/json', etag });
    res.end(JSON.stringify({ success: true, message: 'Restaurant fetched successfully', data: { _id: id } }));
  });
  return new Promise((resolve) => server.listen(0, '127.0.0.1', () => resolve(server)));
}

before(async () => {
  servers = await Promise.all([startServer(), startServer()]);
});

after(async () => {
  await Promise.all(servers.map((server) => new Promise((resolve) => server.close(resolve))));
});

test('compares Node and Go contract cases', async () => {
  const bases = servers.map((server) => `http://127.0.0.1:${server.address().port}/api/v1/restaurants/`);
  const result = await compareTargets({
    nodeBase: bases[0],
    goBase: bases[1],
    fixturePath: new URL('../docs/contract/restaurant-by-id-cases.json', import.meta.url),
  });
  assert.equal(result.cases, 4);
  assert.deepEqual(result.failures, []);
});
