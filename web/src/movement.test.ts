import assert from 'node:assert/strict'
import test from 'node:test'
import { readFileSync } from 'node:fs'
import { spawn, step } from './movement.ts'

const map = JSON.parse(readFileSync('public/office/office.tmj', 'utf8'))
const furniture = map.layers.find((l: {name: string}) => l.name === 'Furniture')
const room = {
  width: map.width, height: map.height,
  hasTileAt: (x: number, y: number) => furniture.data[y * map.width + x] !== 0,
}

test('開始位置から上下左右へ移動できる', () => {
  assert.equal(room.hasTileAt(spawn.x, spawn.y), false)
  assert.deepEqual(step(spawn, 'ArrowUp', room), { x: 10, y: 6 })
  assert.deepEqual(step(spawn, 'ArrowDown', room), { x: 10, y: 8 })
  assert.deepEqual(step(spawn, 'ArrowRight', room), { x: 11, y: 7 })
  assert.deepEqual(step(spawn, 'ArrowLeft', room), { x: 9, y: 7 })
})

test('上下左右の壁を越えない', () => {
  assert.equal(step({x: 7, y: 3}, 'ArrowUp', room).y, 3)
  assert.equal(step({x: 7, y: 10}, 'ArrowDown', room).y, 10)
  assert.equal(step({x: 1, y: 7}, 'ArrowLeft', room).x, 1)
  assert.equal(step({x: 20, y: 7}, 'ArrowRight', room).x, 20)
})

test('机とソファに進入できない', () => {
  assert.equal(step({x: 6, y: 5}, 'ArrowLeft', room).x, 6)
  assert.equal(step({x: 10, y: 5}, 'ArrowUp', room).y, 5)
})
