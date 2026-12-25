import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';

const root = path.resolve(import.meta.dirname, '..');

test('shop keeps minimum structure and removes redundant api shim', () => {
  for (const rel of [
    'src/services/apiClient.ts',
    'src/hooks/useApiConfig.ts',
    'src/constants/index.ts',
    'src/styles/tokens.css',
  ]) {
    assert.ok(fs.existsSync(path.join(root, rel)), `missing ${rel}`);
  }
  assert.equal(fs.existsSync(path.join(root, 'src/lib/api.ts')), false);
});

test('shop app pages use centralized apiClient instead of raw fetch', () => {
  for (const rel of [
    'src/app/catalog/page.tsx',
    'src/app/checkout/page.tsx',
    'src/app/track/page.tsx',
  ]) {
    const src = fs.readFileSync(path.join(root, rel), 'utf8');
    assert.ok(src.includes('services/apiClient'), `${rel} missing apiClient import`);
    assert.equal(src.includes('fetch('), false, `${rel} still contains raw fetch()`);
  }
});
