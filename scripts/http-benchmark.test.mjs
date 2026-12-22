import assert from 'node:assert/strict';
import { createServer } from 'node:http';
import { after, before, test } from 'node:test';
import { benchmark } from './http-benchmark.mjs';

let server;

before(async () => {
  server = createServer((_request, response) => {
    response.writeHead(200, { 'content-type': 'application/json' });
    response.end('{"success":true}');
  });
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
});

after(async () => {
  await new Promise((resolve) => server.close(resolve));
});

test('collects latency and status metrics', async () => {
  const result = await benchmark({
    baseUrl: `http://127.0.0.1:${server.address().port}`,
    path: '/health',
    requests: 20,
    concurrency: 4,
  });
  assert.equal(result.requests, 20);
  assert.equal(result.failures, 0);
  assert.equal(result.statuses[200], 20);
  assert.ok(result.latencyMs.p50 >= 0);
  assert.ok(result.latencyMs.p95 >= result.latencyMs.p50);
  assert.ok(result.latencyMs.p99 >= result.latencyMs.p95);
});
