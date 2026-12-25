import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';

const root = path.resolve(import.meta.dirname, '..');

test('studio keeps minimum structure and removes redundant api shim', () => {
  for (const rel of [
    'src/services/apiClient.ts',
    'src/hooks/useApiConfig.ts',
    'src/constants/index.ts',
    'src/styles/tokens.css',
    'src/routes/index.tsx',
  ]) {
    assert.ok(fs.existsSync(path.join(root, rel)), `missing ${rel}`);
  }
  assert.equal(fs.existsSync(path.join(root, 'src/api.ts')), false);
});

test('studio views use centralized apiClient instead of raw fetch', () => {
  for (const rel of [
    'src/views/BatchesFEFOView.tsx',
    'src/views/CatalogView.tsx',
    'src/views/InventoryView.tsx',
    'src/views/OrdersView.tsx',
    'src/views/OverviewView.tsx',
    'src/views/POSShiftsView.tsx',
  ]) {
    const src = fs.readFileSync(path.join(root, rel), 'utf8');
    assert.ok(src.includes('../services/apiClient'), `${rel} missing apiClient import`);
    assert.equal(src.includes('fetch('), false, `${rel} still contains raw fetch()`);
  }
});
