import { readFile } from 'node:fs/promises';
import { pathToFileURL } from 'node:url';

export async function loadCases(fixturePath) {
  const rawCases = JSON.parse(await readFile(fixturePath, 'utf8'));
  return rawCases.map((testCase) => ({
    ...testCase,
    path: testCase.path ?? testCase.request?.path,
  }));
}

async function requestCase(baseUrl, testCase, fetchImpl = fetch) {
  const url = new URL(testCase.path, `${baseUrl.replace(/\/$/, '')}/`);
  const first = await fetchImpl(url);
  if (testCase.name !== 'conditional_not_modified') {
    return first;
  }
  const etag = first.headers.get('etag');
  return fetchImpl(url, { headers: { 'If-None-Match': etag ?? '' } });
}

export async function compareTargets({ nodeBase, goBase, fixturePath, fetchImpl = fetch }) {
  const cases = await loadCases(fixturePath);
  const failures = [];
  for (const testCase of cases) {
    const [nodeResponse, goResponse] = await Promise.all([
      requestCase(nodeBase, testCase, fetchImpl),
      requestCase(goBase, testCase, fetchImpl),
    ]);
    if (nodeResponse.status !== testCase.expectedStatus) {
      failures.push(`${testCase.name}: Node status ${nodeResponse.status}, expected ${testCase.expectedStatus}`);
    }
    if (goResponse.status !== testCase.expectedStatus) {
      failures.push(`${testCase.name}: Go status ${goResponse.status}, expected ${testCase.expectedStatus}`);
    }
    if (nodeResponse.status !== goResponse.status) {
      failures.push(`${testCase.name}: Node/Go status mismatch ${nodeResponse.status}/${goResponse.status}`);
    }
  }
  return { cases: cases.length, failures };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [nodeBase, goBase, fixturePath] = process.argv.slice(2);
  if (!nodeBase || !goBase || !fixturePath) {
    console.error('usage: node scripts/contract-compare.mjs <node-url> <go-url> <fixture.json>');
    process.exit(2);
  }
  const result = await compareTargets({ nodeBase, goBase, fixturePath });
  if (result.failures.length > 0) {
    console.error(result.failures.join('\n'));
    process.exit(1);
  }
  console.log(`Contract parity passed for ${result.cases} cases`);
}
