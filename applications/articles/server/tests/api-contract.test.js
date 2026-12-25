const test = require('node:test');
const assert = require('node:assert/strict');
const http = require('node:http');

process.env.NODE_ENV = 'test';

const app = require('../src/app');
const { buildPagination } = require('../src/common/contract');
const { resolveMongoURI, isPlaceholderURI, DEFAULT_LOCAL_MONGO_URI } = require('../src/config/db');
const { seedDatabase } = require('../src/seed');
const { openapiSpec } = require('../src/docs/openapi');

function requestJSON(server, method, path, body = null, headers = {}) {
  return new Promise((resolve, reject) => {
    const addr = server.address();
    const payload = body ? JSON.stringify(body) : null;
    const req = http.request(
      {
        hostname: '127.0.0.1',
        port: addr.port,
        path,
        method,
        headers: {
          ...(payload ? { 'Content-Type': 'application/json', 'Content-Length': Buffer.byteLength(payload) } : {}),
          ...headers,
        },
      },
      (res) => {
        let raw = '';
        res.on('data', (chunk) => { raw += chunk; });
        res.on('end', () => {
          resolve({ status: res.statusCode, headers: res.headers, body: JSON.parse(raw) });
        });
      }
    );
    req.on('error', reject);
    if (payload) req.write(payload);
    req.end();
  });
}

function assertEnvelope(body, expectedSuccess = true) {
  for (const key of ['success', 'message', 'data', 'meta', 'error', 'requestId']) {
    assert.ok(Object.prototype.hasOwnProperty.call(body, key), `missing key: ${key}`);
  }
  assert.equal(body.success, expectedSuccess);
  assert.ok(typeof body.requestId === 'string' && body.requestId.length > 0);
}

test('db config resolves default URI when env is empty or placeholder', () => {
  const prev = process.env.MONGODB_URI;
  delete process.env.MONGODB_URI;
  assert.equal(resolveMongoURI(), DEFAULT_LOCAL_MONGO_URI);
  process.env.MONGODB_URI = 'mongodb://placeholder-host/db';
  assert.equal(isPlaceholderURI(process.env.MONGODB_URI), true);
  assert.equal(resolveMongoURI(), DEFAULT_LOCAL_MONGO_URI);
  if (prev === undefined) delete process.env.MONGODB_URI;
  else process.env.MONGODB_URI = prev;
});

test('seed script dry-run validates seed datasets', async () => {
  const result = await seedDatabase({ dryRun: true });
  assert.equal(result.mode, 'dry-run');
  assert.ok(result.categoriesPrepared >= 5);
  assert.ok(result.articlesPrepared >= 4);
});

test('pagination clamps limit and calculates flags accurately', () => {
  const p = buildPagination(2, 200, 250);
  assert.equal(p.limit, 100);
  assert.equal(p.totalPages, 3);
  assert.equal(p.hasNextPage, true);
  assert.equal(p.hasPrevPage, true);
});

test('OpenAPI spec contains expected paths and zero missing refs', () => {
  const raw = JSON.stringify(openapiSpec);
  const refs = [...raw.matchAll(/"\$ref":"#\/components\/schemas\/([^"]+)"/g)].map((m) => m[1]);
  for (const ref of refs) {
    assert.ok(openapiSpec.components.schemas[ref], `missing schema ref: ${ref}`);
  }
  assert.ok(Object.keys(openapiSpec.paths).length >= 10);
});

test('Express HTTP routes conform to 6-key envelope and X-Request-Id', async () => {
  const server = app.listen(0);
  try {
    const health = await requestJSON(server, 'GET', '/health', null, { 'X-Request-Id': 'req-art-01' });
    assert.equal(health.status, 200);
    assert.equal(health.headers['x-request-id'], 'req-art-01');
    assertEnvelope(health.body, true);
    assert.equal(health.body.data.status, 'healthy');

    const docs = await requestJSON(server, 'GET', '/api/docs.json');
    assert.equal(docs.status, 200);
    assert.equal(docs.body.openapi, '3.0.3');

    const list = await requestJSON(server, 'GET', '/api/articles');
    assert.equal(list.status, 200);
    assertEnvelope(list.body, true);
    assert.ok(Array.isArray(list.body.data) && list.body.data.length >= 4);

    const invalidCreate = await requestJSON(server, 'POST', '/api/articles', { title: '' });
    assert.equal(invalidCreate.status, 400);
    assertEnvelope(invalidCreate.body, false);
    assert.equal(invalidCreate.body.data, null);
    assert.equal(invalidCreate.body.meta, null);

    const created = await requestJSON(server, 'POST', '/api/articles', {
      title: 'Cold Chain Test Article',
      content: 'Short content for verifying article creation envelope and derived excerpt.',
    });
    assert.equal(created.status, 201);
    assertEnvelope(created.body, true);
    assert.ok(created.body.data.excerpt.length > 0);

    const notFound = await requestJSON(server, 'GET', '/api/does-not-exist');
    assert.equal(notFound.status, 404);
    assertEnvelope(notFound.body, false);
    assert.equal(notFound.body.error.code, 'NOT_FOUND');

    const categories = await requestJSON(server, 'GET', '/api/categories');
    assert.equal(categories.status, 200);
    assertEnvelope(categories.body, true);
    assert.ok(Array.isArray(categories.body.data) && categories.body.data.length >= 5);

    const monitoring = await requestJSON(server, 'GET', '/monitoring');
    assert.equal(monitoring.status, 200);
    assertEnvelope(monitoring.body, true);
    assert.ok(monitoring.body.data.requests.total >= 5);
  } finally {
    await new Promise((resolve) => server.close(resolve));
  }
});

test('static documentations/api/openapi.articles.json matches live openapiSpec', () => {
  const fs = require('node:fs');
  const path = require('node:path');
  const staticPath = path.resolve(__dirname, '../../../../documentations/api/openapi.articles.json');
  const staticSpec = JSON.parse(fs.readFileSync(staticPath, 'utf8'));
  assert.deepEqual(staticSpec, openapiSpec);
});
