import { readdir } from 'node:fs/promises';
import { basename, dirname, join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { compareTargets } from './contract-compare.mjs';

const defaultFixtureDir = resolve(dirname(fileURLToPath(import.meta.url)), '../docs/contract');

function validateBaseUrl(value, label) {
  const url = new URL(value);
  if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password) {
    throw new Error(`${label} must be an http(s) URL without embedded credentials`);
  }
  return url.toString().replace(/\/$/, '');
}

export async function discoverFixtures(fixtureDir = defaultFixtureDir) {
  const names = (await readdir(fixtureDir))
    .filter((name) => name.endsWith('-cases.json'))
    .sort();
  return names.map((name) => join(fixtureDir, name));
}

export async function compareMatrix({ nodeBase, goBase, fixtureDir = defaultFixtureDir, fetchImpl = fetch }) {
  const nodeUrl = validateBaseUrl(nodeBase, 'node-base-url');
  const goUrl = validateBaseUrl(goBase, 'go-base-url');
  const fixtures = await discoverFixtures(fixtureDir);
  const results = [];

  for (const fixturePath of fixtures) {
    const result = await compareTargets({ nodeBase: nodeUrl, goBase: goUrl, fixturePath, fetchImpl });
    results.push({ fixture: basename(fixturePath), ...result });
  }

  return {
    fixtures: results.length,
    cases: results.reduce((total, result) => total + result.cases, 0),
    failures: results.flatMap((result) => result.failures.map((failure) => `${result.fixture}: ${failure}`)),
    results,
  };
}

const isMain = process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href;
if (isMain) {
  const [nodeBase, goBase, fixtureDir = defaultFixtureDir] = process.argv.slice(2);
  if (!nodeBase || !goBase) {
    console.error('usage: node scripts/staging-gate.mjs <node-url> <go-url> [fixture-dir]');
    process.exit(2);
  }

  compareMatrix({ nodeBase, goBase, fixtureDir })
    .then((result) => {
      console.log(JSON.stringify(result, null, 2));
      if (result.failures.length > 0) process.exitCode = 1;
    })
    .catch((error) => {
      console.error(error.message);
      process.exitCode = 1;
    });
}
