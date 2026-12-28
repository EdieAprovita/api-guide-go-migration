import assert from 'node:assert/strict';
import http from 'node:http';
import test from 'node:test';
import { runSmoke } from './local-smoke.mjs';

function json(res, status, body, headers = {}) {
  res.writeHead(status, { 'content-type': 'application/json', ...headers });
  res.end(JSON.stringify(body));
}

test('runs auth, saved restaurant, restaurant review and owned post smoke against a simulated API', async () => {
  let postExists = false;
  let reviewExists = false;
  let savedRestaurant = false;
  let savedRecipe = false;
  const server = http.createServer((req, res) => {
    const url = new URL(req.url, 'http://127.0.0.1');
    if (url.pathname === '/health' || url.pathname === '/health/ready' || url.pathname === '/health/deep') return json(res, 200, { success: true });
    if (url.pathname === '/api-docs/openapi.yaml') {
      res.writeHead(200, { 'content-type': 'text/yaml' });
      res.end('openapi: 3.0.0');
      return;
    }
    if (url.pathname === '/api/v1/cache/health') return json(res, 200, { success: true });
    if (url.pathname === '/api/v1/users/register') return json(res, 201, { token: 'access', refreshToken: 'refresh' }, { 'set-cookie': 'jwt=access; HttpOnly' });
    if (url.pathname === '/api/v1/users/login') {
      let raw = '';
      req.on('data', (chunk) => { raw += chunk; });
      req.on('end', () => {
        if (raw.includes('WrongPass1!')) return json(res, 401, { success: false });
        return json(res, 200, { token: 'access', refreshToken: 'refresh' }, { 'set-cookie': 'jwt=access; HttpOnly' });
      });
      return;
    }
    if (url.pathname === '/api/v1/users/profile') return json(res, 200, { _id: 'user' });
    if (url.pathname === '/api/v1/restaurants/restaurant-1') {
      if (req.headers['if-none-match'] === '"restaurant-etag"') return json(res, 304, {}, { etag: '"restaurant-etag"' });
      return json(res, 200, { data: { _id: 'restaurant-1' } }, { etag: '"restaurant-etag"' });
    }
    if (url.pathname === '/api/v1/saved/restaurants' && req.method === 'POST') {
      savedRestaurant = true;
      return json(res, 200, { success: true, created: true });
    }
    if (url.pathname === '/api/v1/saved/restaurants' && req.method === 'GET') {
      return json(res, 200, { success: true, data: savedRestaurant ? [{ restaurantId: 'restaurant-1' }] : [] });
    }
    if (url.pathname === '/api/v1/saved/restaurants/restaurant-1' && req.method === 'DELETE') {
      savedRestaurant = false;
      return json(res, 200, { success: true });
    }
    if (url.pathname === '/api/v1/saved/recipes' && req.method === 'POST') {
      savedRecipe = true;
      return json(res, 201, { success: true });
    }
    if (url.pathname === '/api/v1/saved/recipes' && req.method === 'GET') {
      return json(res, 200, { success: true, data: savedRecipe ? [{ recipeId: 'recipe-1' }] : [] });
    }
    if (url.pathname === '/api/v1/saved/recipes/recipe-1' && req.method === 'DELETE') {
      savedRecipe = false;
      return json(res, 200, { success: true });
    }
    if (url.pathname === '/api/v1/restaurants/restaurant-1/reviews' && req.method === 'POST') {
      reviewExists = true;
      return json(res, 201, { success: true, data: { _id: 'review-1' } });
    }
    if (url.pathname === '/api/v1/reviews/review-1') {
      if (req.method === 'GET') return json(res, reviewExists ? 200 : 404, { data: { _id: 'review-1' } });
      if (req.method === 'PUT') return json(res, 200, { success: true, data: { _id: 'review-1' } });
      if (req.method === 'DELETE') {
        reviewExists = false;
        return json(res, 200, { success: true });
      }
    }
    if (url.pathname === '/api/v1/auth/refresh-token') return json(res, 200, { data: { accessToken: 'refreshed', refreshToken: 'rotated' } });
    if (url.pathname === '/api/v1/auth/logout' || url.pathname === '/api/v1/auth/revoke-all-tokens') return json(res, 200, { success: true });
    if (url.pathname === '/api/v1/posts' && req.method === 'POST') {
      postExists = true;
      return json(res, 201, { success: true, data: { _id: 'post-1' } });
    }
    if (url.pathname === '/api/v1/posts/not-an-object-id') return json(res, 400, { success: false });
    if (url.pathname === '/api/v1/posts/post-1') {
      if (req.method === 'GET') return json(res, postExists ? 200 : 404, { success: postExists });
      if (req.method === 'PUT') return json(res, 200, { success: true });
      if (req.method === 'DELETE') {
        postExists = false;
        return json(res, 200, { success: true });
      }
    }
    return json(res, 404, { success: false });
  });
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  try {
    const address = server.address();
    const report = await runSmoke({
      baseUrl: `http://127.0.0.1:${address.port}`,
      runId: 'test-run',
      enableWrites: true,
      advanced: true,
      restaurantId: 'restaurant-1',
      recipeId: 'recipe-1',
    });
    assert.equal(report.status, 'PASS');
    assert.equal(report.checks.some((check) => check.name === 'post-read-after-delete' && check.ok), true);
    assert.equal(report.checks.some((check) => check.name === 'revoke-all-tokens' && check.ok), true);
    assert.equal(report.checks.some((check) => check.name === 'saved-restaurant-read' && check.ok), true);
    assert.equal(report.checks.some((check) => check.name === 'restaurant-review-delete' && check.ok), true);
    assert.equal(report.checks.some((check) => check.name === 'saved-recipe-read' && check.ok), true);
  } finally {
    await new Promise((resolve, reject) => server.close((error) => (error ? reject(error) : resolve())));
  }
});
