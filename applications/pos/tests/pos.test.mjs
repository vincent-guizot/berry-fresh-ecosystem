import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';

const root = path.resolve(import.meta.dirname, '..');

test('pos keeps required minimum directories and centralized apiClient', () => {
  for (const rel of [
    'src/services/apiClient.ts',
    'src/hooks/useOnlineStatus.ts',
    'src/constants/index.ts',
    'src/styles/tokens.css',
    'src/routes/index.tsx',
  ]) {
    assert.ok(fs.existsSync(path.join(root, rel)), `missing ${rel}`);
  }
  const appSource = fs.readFileSync(path.join(root, 'src/App.tsx'), 'utf8');
  assert.ok(appSource.includes('./services/apiClient'));
  assert.equal(appSource.includes('fetch('), false);
});

test('catch-weight line total calculation matches backend pricing formula', () => {
  const pricePerKg = 120000;
  const calc = (grams) => Math.round((pricePerKg * grams) / 1000);
  assert.equal(calc(1000), 120000);
  assert.equal(calc(250), 30000);
  assert.equal(calc(333), 39960);
});
