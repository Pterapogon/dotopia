import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'

test('オフィスの表示サイズとタイル参照が一致する', () => {
  const map = JSON.parse(readFileSync('public/office/office.tmj', 'utf8'))
  assert.equal(map.width * map.tilewidth, 352)
  assert.equal(map.height * map.tileheight, 192)
  const [tiles] = map.tilesets
  assert.equal(tiles.name, 'office')
  const image = readFileSync('public/office/office.png')
  assert.equal(image.readUInt32BE(16), tiles.imagewidth)
  assert.equal(image.readUInt32BE(20), tiles.imageheight)
  for (const name of ['Floor', 'Furniture']) {
    const layer = map.layers.find((l: {name: string}) => l.name === name)
    assert.equal(layer.data.length, map.width * map.height)
    for (const id of layer.data) assert.ok(id >= 0 && id <= tiles.tilecount)
  }
})
