import test from 'node:test'
import assert from 'node:assert/strict'
import { dressed, hats, inks, frames, kinds } from './avatars.ts'

test('全種類の動作を同じサイズとパレットで描ける', () => {
  for (const kind of kinds) {
    for (const [pose, rows] of Object.entries(frames[kind])) {
      assert.equal(rows.length, 12, kind + pose)
      for (const row of rows) assert.match(row, /^[A-E.]{16}$/, kind + pose + row)
    }
  }
})

test('どの姿勢でも頭飾りが収まり、足元の位置が変わらない', () => {
  const paint = inks(['#000', '#fff'])
  for (const kind of kinds) for (const rows of Object.values(frames[kind])) {
    for (const hat of hats) {
      const data = dressed(rows, hat)
      assert.equal(data.length, 16)
      assert.equal(data.at(-1), rows.at(-1))
      for (const row of data) {
        assert.equal(row.length, 16)
        for (const pixel of row) assert.ok(pixel === '.' || paint[pixel])
      }
      if (hat !== 'bare') assert.notDeepEqual(data, dressed(rows, 'bare'))
    }
  }
})
