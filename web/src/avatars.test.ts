import test from 'node:test'
import assert from 'node:assert/strict'
import { frames, kinds } from './avatars.ts'

test('全種類の動作を同じサイズとパレットで描ける', () => {
  for (const kind of kinds) {
    for (const [pose, rows] of Object.entries(frames[kind])) {
      assert.equal(rows.length, 12, kind + pose)
      for (const row of rows) assert.match(row, /^[A-E.]{16}$/, kind + pose + row)
    }
  }
})
