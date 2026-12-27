import test from 'node:test'
import assert from 'node:assert/strict'
import { parseSnapshot } from './presence.ts'

const me = { id: 1, x: 10, y: 7 }
const other = { id: 2, x: 10, y: 6 }

test('本人と他の参加者を識別する', () => {
  const snapshot = { self: 1, players: [other, me] }
  assert.deepEqual(parseSnapshot(JSON.stringify(snapshot)), snapshot)
})

test('本人不在、重複、マップ外、壊れたデータを拒否する', () => {
  for (const players of [[other], [me, me], [{ ...me, x: 22 }], [null]]) {
    assert.equal(parseSnapshot(JSON.stringify({ self: 1, players })), null)
  }
  assert.equal(parseSnapshot('{'), null)
})

test('音声の利用可否と矛盾した接続情報は受け取らない', () => {
  const state = { self: 1, players: [me], voiceAvailable: false, grant: {} }
  assert.equal(parseSnapshot(JSON.stringify(state)), null)
})
