import test from 'node:test'
import assert from 'node:assert/strict'
import { wearsOutfits, outfits, artwork, styles, hairColors, dressed, hats, inks, frames, kinds } from './avatars.ts'

test('全種類の動作を同じサイズとパレットで描ける', () => {
  for (const kind of kinds) {
    for (const [pose, rows] of Object.entries(frames[kind])) {
      assert.equal(rows.length, 12, kind + pose)
      for (const row of rows) assert.match(row, /^[A-ENML.]{16}$/, kind + pose + row)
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

test('人間と獣人の全衣装・髪型・髪色とポーズで頭飾りを描画できる', () => {
  for (const kind of kinds.filter(wearsOutfits)) for (const outfit of outfits) for (const style of styles) for (const color of hairColors) {
    const paint = inks(['#000', '#fff'], color)
    for (const frame of Object.values(artwork(kind, style, outfit))) for (const hat of hats) {
      const rows = dressed(frame, hat)
      assert.ok(rows.some(row => row.includes('L')))
      for (const row of rows) {
        assert.equal(row.length, 16)
        assert.ok([...row].every(x => x === '.' || paint[x]))
      }
    }
  }
})

test('衣装は全ポーズで見分けられ、着替え対象外の姿には影響しない', () => {
  assert.deepEqual(artwork('human'), artwork('human', 'short', 'shirt'))
  for (const pose of ['stand', 'sit', 'sleep', 'dance'] as const) {
    const rows = outfits.map(outfit => artwork('human', 'short', outfit)[pose].join(''))
    assert.equal(new Set(rows).size, outfits.length)
  }
  for (const kind of kinds) {
    if (wearsOutfits(kind)) continue
    assert.deepEqual(artwork(kind, 'bob', 'coat'), artwork(kind))
  }
})
