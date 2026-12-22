import { performance } from 'node:perf_hooks';

function usage() {
  console.error('usage: node scripts/http-benchmark.mjs <base-url> <path> [requests] [concurrency]');
  process.exit(2);
}

function positiveInteger(value, fallback) {
  if (value === undefined) return fallback;
  const parsed = Number(value);
  if (!Number.isInteger(parsed) || parsed < 1) usage();
  return parsed;
}

function percentile(values, ratio) {
  if (values.length === 0) return null;
  return values[Math.min(values.length - 1, Math.floor((values.length - 1) * ratio))];
}

export async function benchmark({ baseUrl, path, requests = 100, concurrency = 10, fetchImpl = fetch }) {
  const target = new URL(path, `${baseUrl.replace(/\/$/, '')}/`);
  if (!['http:', 'https:'].includes(target.protocol) || target.username || target.password) {
    throw new Error('base-url must be an http(s) URL without embedded credentials');
  }
  if (!Number.isInteger(requests) || requests < 1 || !Number.isInteger(concurrency) || concurrency < 1) {
    throw new Error('requests and concurrency must be positive integers');
  }

  const durations = [];
  const statuses = {};
  let failures = 0;
  let next = 0;
  async function worker() {
    while (true) {
      const index = next++;
      if (index >= requests) return;
      const started = performance.now();
      try {
        const response = await fetchImpl(target);
        durations.push(performance.now() - started);
        statuses[response.status] = (statuses[response.status] ?? 0) + 1;
      } catch {
        failures += 1;
      }
    }
  }

  const started = performance.now();
  await Promise.all(Array.from({ length: Math.min(concurrency, requests) }, worker));
  const elapsedMs = performance.now() - started;
  durations.sort((a, b) => a - b);
  return {
    requests,
    concurrency: Math.min(concurrency, requests),
    elapsedMs: Number(elapsedMs.toFixed(2)),
    requestsPerSecond: Number((requests / (elapsedMs / 1000)).toFixed(2)),
    failures,
    statuses,
    latencyMs: {
      p50: Number(percentile(durations, 0.5)?.toFixed(2) ?? 0),
      p95: Number(percentile(durations, 0.95)?.toFixed(2) ?? 0),
      p99: Number(percentile(durations, 0.99)?.toFixed(2) ?? 0),
    },
  };
}

if (process.argv[1] && new URL(`file://${process.argv[1]}`).href === import.meta.url) {
  const [baseUrl, path, requestsArg, concurrencyArg] = process.argv.slice(2);
  if (!baseUrl || !path) usage();
  benchmark({
    baseUrl,
    path,
    requests: positiveInteger(requestsArg, 100),
    concurrency: positiveInteger(concurrencyArg, 10),
  }).then((result) => {
    console.log(JSON.stringify(result, null, 2));
    if (result.failures > 0) process.exitCode = 1;
  }).catch((error) => {
    console.error(error.message);
    process.exitCode = 1;
  });
}
