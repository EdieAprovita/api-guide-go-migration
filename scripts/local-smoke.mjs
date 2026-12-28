import { randomUUID } from 'node:crypto';
import { pathToFileURL } from 'node:url';

function validateBaseUrl(value) {
  const url = new URL(value);
  if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password) {
    throw new Error('base-url must be an http(s) URL without embedded credentials');
  }
  return url.toString().replace(/\/$/, '');
}

function tokenFrom(body) {
  return body?.token ?? body?.accessToken ?? body?.data?.token ?? body?.data?.accessToken ?? '';
}

function refreshFrom(body) {
  return body?.refreshToken ?? body?.data?.refreshToken ?? '';
}

function cookieFrom(headers) {
  const value = headers.get('set-cookie') ?? '';
  const match = value.match(/(?:^|,\s*)jwt=([^;]+)/);
  return match ? `jwt=${match[1]}` : '';
}

export async function runSmoke({
  baseUrl,
  runId = randomUUID().slice(0, 12),
  username = `smoke_${runId}`,
  email = `smoke_${runId}@example.test`,
  password = 'SmokePass1!',
  enableWrites = false,
  advanced = false,
  requireCache = false,
  restaurantId = '',
  recipeId = '',
  fetchImpl = fetch,
} = {}) {
  const root = validateBaseUrl(baseUrl);
  const report = {
    status: 'PASS',
    baseUrl: root,
    runId,
    startedAt: new Date().toISOString(),
    checks: [],
    skipped: [],
  };

  async function call(name, path, { method = 'GET', body, token, cookie, expected = [200], allowDegraded = false } = {}) {
    const started = performance.now();
    const headers = {};
    if (body !== undefined) headers['content-type'] = 'application/json';
    if (token) headers.authorization = `Bearer ${token}`;
    if (cookie) headers.cookie = cookie;
    const response = await fetchImpl(new URL(path, `${root}/`), {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    });
    const text = await response.text();
    let parsed;
    try {
      parsed = text ? JSON.parse(text) : undefined;
    } catch {
      parsed = undefined;
    }
    const accepted = Array.isArray(expected) ? expected : [expected];
    const ok = accepted.includes(response.status);
    report.checks.push({
      name,
      method,
      path,
      status: response.status,
      expected: accepted,
      ok,
      degraded: allowDegraded && response.status !== 200,
      latencyMs: Number((performance.now() - started).toFixed(2)),
    });
    if (!ok) {
      const error = new Error(`${name}: expected ${accepted.join('/')} got ${response.status}`);
      error.report = report;
      throw error;
    }
    return { response, body: parsed };
  }

  try {
    await call('health', '/health');
    await call('readiness', '/health/ready');
    await call('deep-health', '/health/deep');
    await call('openapi', '/api-docs/openapi.yaml');
    await call('cache-health', '/api/v1/cache/health', { expected: requireCache ? 200 : [200, 503], allowDegraded: !requireCache });

    const registration = await call('register', '/api/v1/users/register', {
      method: 'POST',
      body: { username, email, password },
      expected: 201,
    });
    let accessToken = tokenFrom(registration.body);
    let refreshToken = refreshFrom(registration.body);
    let jwtCookie = cookieFrom(registration.response.headers);

    const login = await call('login', '/api/v1/users/login', {
      method: 'POST',
      body: { email, password },
      expected: 200,
    });
    accessToken = tokenFrom(login.body) || accessToken;
    refreshToken = refreshFrom(login.body) || refreshToken;
    jwtCookie = cookieFrom(login.response.headers) || jwtCookie;
    if (!accessToken) throw new Error('login did not return an access token');

    await call('profile-bearer', '/api/v1/users/profile', { token: accessToken });
    if (jwtCookie) {
      await call('profile-cookie', '/api/v1/users/profile', { cookie: jwtCookie });
    } else {
      report.skipped.push('profile-cookie: response did not include jwt cookie');
    }
    await call('invalid-login', '/api/v1/users/login', {
      method: 'POST',
      body: { email, password: 'WrongPass1!' },
      expected: 401,
    });

    if (restaurantId) {
      const restaurant = await call('restaurant-by-id', `/api/v1/restaurants/${encodeURIComponent(restaurantId)}`);
      const etag = restaurant.response.headers.get('etag');
      if (!etag) throw new Error('restaurant-by-id did not return ETag');
      const conditional = await fetchImpl(new URL(`/api/v1/restaurants/${encodeURIComponent(restaurantId)}`, `${root}/`), {
        headers: { 'if-none-match': etag },
      });
      report.checks.push({ name: 'restaurant-conditional', method: 'GET', path: `/api/v1/restaurants/${restaurantId}`, status: conditional.status, expected: [304], ok: conditional.status === 304 });
      if (conditional.status !== 304) throw new Error(`restaurant-conditional: expected 304 got ${conditional.status}`);
    } else {
      report.skipped.push('restaurant-conditional: set SMOKE_RESTAURANT_ID to run ETag/304 check');
    }

    if (enableWrites) {
      const created = await call('post-create', '/api/v1/posts', {
        method: 'POST',
        token: accessToken,
        body: { text: `migration smoke ${runId}`, name: 'Migration Smoke' },
        expected: 201,
      });
      const postId = created.body?.data?._id ?? created.body?.data?.id ?? created.body?._id ?? created.body?.id;
      if (!postId) throw new Error('post-create did not return an id');
      await call('post-read-after-write', `/api/v1/posts/${encodeURIComponent(postId)}`);
      await call('post-update', `/api/v1/posts/${encodeURIComponent(postId)}`, {
        method: 'PUT',
        token: accessToken,
        body: { text: `migration smoke updated ${runId}` },
      });
      await call('post-delete', `/api/v1/posts/${encodeURIComponent(postId)}`, {
        method: 'DELETE',
        token: accessToken,
      });
      await call('post-read-after-delete', `/api/v1/posts/${encodeURIComponent(postId)}`, { expected: [404] });
      await call('post-invalid-id', '/api/v1/posts/not-an-object-id', { expected: [400, 404] });
    } else {
      report.skipped.push('post-crud: set SMOKE_ENABLE_WRITES=true to create/update/delete a post owned by the smoke user');
    }

  if (enableWrites && restaurantId) {
    await call('saved-restaurant-create', '/api/v1/saved/restaurants', {
      method: 'POST',
      token: accessToken,
      body: { restaurantId },
    });
    await call('saved-restaurant-read', '/api/v1/saved/restaurants', { token: accessToken });
    await call('saved-restaurant-delete', `/api/v1/saved/restaurants/${encodeURIComponent(restaurantId)}`, {
      method: 'DELETE',
      token: accessToken,
    });

    const review = await call('restaurant-review-create', `/api/v1/restaurants/${encodeURIComponent(restaurantId)}/reviews`, {
      method: 'POST',
      token: accessToken,
      body: { rating: 5, title: 'Local smoke review', content: `Temporary API smoke review ${runId}.` },
      expected: 201,
    });
    const reviewId = review.body?.data?._id ?? review.body?.data?.id ?? review.body?._id ?? review.body?.id;
    if (!reviewId) throw new Error('restaurant-review-create did not return an id');
    await call('restaurant-review-read', `/api/v1/reviews/${encodeURIComponent(reviewId)}`, { token: accessToken });
    await call('restaurant-review-update', `/api/v1/reviews/${encodeURIComponent(reviewId)}`, {
      method: 'PUT',
      token: accessToken,
      body: { content: `Updated temporary API smoke review ${runId}.` },
    });
    await call('restaurant-review-delete', `/api/v1/reviews/${encodeURIComponent(reviewId)}`, {
      method: 'DELETE',
      token: accessToken,
    });
    await call('restaurant-review-read-after-delete', `/api/v1/reviews/${encodeURIComponent(reviewId)}`, { expected: 404 });
  } else if (enableWrites) {
    report.skipped.push('restaurant-flow: set SMOKE_RESTAURANT_ID to test save and review create/read/update/delete');
  }

  if (enableWrites && recipeId) {
    await call('saved-recipe-create', '/api/v1/saved/recipes', {
      method: 'POST',
      token: accessToken,
      body: { recipeId },
      expected: [200, 201],
    });
    await call('saved-recipe-read', '/api/v1/saved/recipes', { token: accessToken });
    await call('saved-recipe-delete', `/api/v1/saved/recipes/${encodeURIComponent(recipeId)}`, {
      method: 'DELETE',
      token: accessToken,
    });
  } else if (enableWrites) {
    report.skipped.push('saved-recipe-flow: set SMOKE_RECIPE_ID to test save/read/delete');
  }

  if (advanced && refreshToken) {
      const refreshed = await call('refresh-token', '/api/v1/auth/refresh-token', {
        method: 'POST',
        body: { refreshToken },
      });
      const refreshedAccess = tokenFrom(refreshed.body) || accessToken;
      const refreshedRefresh = refreshFrom(refreshed.body);
      await call('logout', '/api/v1/auth/logout', { method: 'POST', token: refreshedAccess });
      const relogin = await call('relogin-for-revoke', '/api/v1/users/login', {
        method: 'POST',
        body: { email, password },
      });
      await call('revoke-all-tokens', '/api/v1/auth/revoke-all-tokens', {
        method: 'POST',
        token: tokenFrom(relogin.body),
      });
      if (!refreshedRefresh) report.skipped.push('refresh-rotation: response omitted refresh token');
    } else {
      report.skipped.push('advanced-auth: set SMOKE_ADVANCED=true and configure JWT_REFRESH_SECRET/Redis');
    }
    report.finishedAt = new Date().toISOString();
    return report;
  } catch (error) {
    report.status = 'FAIL';
    report.finishedAt = new Date().toISOString();
    error.report = report;
    throw error;
  }
}

const isMain = process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href;
if (isMain) {
  const [baseUrl = process.env.BASE_URL] = process.argv.slice(2);
  if (!baseUrl) {
    console.error('usage: node scripts/local-smoke.mjs <base-url>');
    process.exit(2);
  }
  runSmoke({
    baseUrl,
    runId: process.env.SMOKE_RUN_ID,
    username: process.env.SMOKE_USERNAME,
    email: process.env.SMOKE_EMAIL,
    password: process.env.SMOKE_PASSWORD,
    enableWrites: process.env.SMOKE_ENABLE_WRITES === 'true',
    advanced: process.env.SMOKE_ADVANCED === 'true',
    requireCache: process.env.SMOKE_REQUIRE_CACHE === 'true' || process.env.SMOKE_ADVANCED === 'true',
    restaurantId: process.env.SMOKE_RESTAURANT_ID,
    recipeId: process.env.SMOKE_RECIPE_ID,
  })
    .then((report) => console.log(JSON.stringify(report, null, 2)))
    .catch((error) => {
      console.log(JSON.stringify(error.report ?? { status: 'FAIL', error: error.message }, null, 2));
      process.exitCode = 1;
    });
}
