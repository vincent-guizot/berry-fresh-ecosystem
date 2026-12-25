import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';

const root = path.resolve(import.meta.dirname, '..');

test('articles ui keeps required minimum directories and files', () => {
  for (const rel of [
    'src/services/apiClient.js',
    'src/hooks/useToast.js',
    'src/constants/index.js',
    'src/styles/tokens.css',
    'src/routes/index.jsx',
  ]) {
    assert.ok(fs.existsSync(path.join(root, rel)), `missing ${rel}`);
  }
});

test('articles ui routes all HTTP calls through centralized apiClient', () => {
  const appSource = fs.readFileSync(path.join(root, 'src/App.jsx'), 'utf8');
  assert.ok(appSource.includes('./services/apiClient'));
  assert.equal(appSource.includes('axios.get('), false);
  assert.equal(appSource.includes('axios.post('), false);
});
