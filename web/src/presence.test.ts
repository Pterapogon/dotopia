import test from 'node:test'
import assert from 'node:assert/strict'
import { orderedPlayers, parseSnapshot } from './presence.ts'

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

test('限定通話の宛先と承諾状態を検証する', () => {
  const state = { self: 1, players: [me, other], voiceAvailable: true }
  const call = { id: 1, host: 2, joined: [2], pending: [1] }
  const parse = (value: object) => parseSnapshot(JSON.stringify({ ...state, ...value }))
  assert.ok(parse({ private: call }))
  assert.equal(parse({ private: call, listening: true }), null)
  assert.equal(parse({ private: call, grant: { token: '', room: '' } }), null)
  assert.equal(parse({ private: { ...call, pending: [] } }), null)
  assert.equal(parse({ private: { ...call, pending: [1, 2] } }), null)
  assert.equal(parse({ private: { ...call, pending: [1, 3] } }), null)
  assert.ok(parse({ private: { ...call, joined: [1, 2], pending: [] } }))
})

test('表示名、ゲスト区分、在席状態を検査する', () => {
  const parse = (p: object) => parseSnapshot(JSON.stringify({ self: 1, players: [{ ...me, ...p }] }))
  assert.ok(parse({ availability: 'focus', guest: true, displayName: '月' }))
  for (const p of [{ guest: 'true' }, { availability: 'admin' }, { displayName: [] }, { displayName: '月'.repeat(61) }]) {
    assert.equal(parse(p), null)
  }
})

test('通話相手は同室の自分以外の参加者に限る', () => {
  const parse = (talkingWith: unknown, voiceAvailable = true) => parseSnapshot(JSON.stringify({
    self: 1, voiceAvailable, players: [{ ...me, talkingWith }, other],
  }))
  assert.ok(parse([2]))
  for (const peers of [[1], [3], [2, 2], '2']) assert.equal(parse(peers), null)
  assert.equal(parse([2], false), null)
})

test('定義されたリアクションだけを表示する', () => {
  const parse = (reaction: string) => parseSnapshot(JSON.stringify({ self: 1, players: [{ ...me, reaction }] }))
  assert.ok(parse('clap'))
  assert.equal(parse('other'), null)
})

test('挙手順に並べ、本人の行を未挙手の先頭に置く', () => {
  const players = [me, { ...other, hand: 2 }, { ...other, id: 3, hand: 1 }]
  assert.deepEqual(orderedPlayers({ self: 1, players }).map(p => p.id), [3, 2, 1])
  assert.equal(parseSnapshot(JSON.stringify({ self: 1, players: [{ ...me, hand: -1 }] })), null)
})

test('同室の相手からのノックだけを受け付ける', () => {
  const parse = (knocks: unknown) => parseSnapshot(JSON.stringify({ self: 1, players: [me, other], knocks }))
  const k = { id: 3, from: 2 }
  assert.ok(parse([k]))
  for (const notices of [[k, k], [{ ...k, from: 1 }], [{ ...k, from: 3 }], [{ ...k, confirmed: 'yes' }]]) {
    assert.equal(parse(notices), null)
  }
})

test('参加者以外の描画や範囲外の座標を拒否する', () => {
  const state = { self: 1, players: [me, other], voiceAvailable: true, grant: { room: 'room', token: '' },
    private: { id: 1, host: 1, joined: [1, 2], pending: [] } }
  const parse = (author: number, points: number[]) => parseSnapshot(JSON.stringify({
    ...state, board: { revision: 1, strokes: [{ author, color: 1, points }] },
  }))
  assert.ok(parse(2, [0, 0, 960, 540]))
  assert.equal(parse(3, [1, 1]), null)
  assert.equal(parse(1, [0, 541]), null)
})

test('体色はパレット内の値のみ受け取る', () => {
  const parse = (avatarColor: string) => parseSnapshot(JSON.stringify({ self: 1, players: [{ ...me, avatarColor }] }))
  assert.ok(parse('grape'))
  assert.equal(parse('unknown'), null)
})

test('アバターの動作は既知の3種類だけを許可する', () => {
  const parse = (pose: string) => parseSnapshot(JSON.stringify({ self: 1, players: [{ ...me, pose }] }))
  for (const pose of ['sit', 'sleep', 'dance']) assert.ok(parse(pose))
  assert.equal(parse('unknown'), null)
})

test('ペットの種類を検証する', () => {
  const parse = (pet: string) => parseSnapshot(JSON.stringify({ self: 1, players: [{ ...me, pet }] }))
  assert.ok(parse('cat'))
  assert.ok(parse('bunny'))
  assert.equal(parse('other'), null)
})

test('既存の種類未指定と7種類のアバターだけを受け取る', () => {
  const parse = (avatarKind?: string) => parseSnapshot(JSON.stringify({ self: 1, players: [{ ...me, avatarKind }] }))
  for (const kind of [undefined, 'slime', 'robot', 'ghost', 'human', 'fox', 'dragon', 'catfolk']) assert.ok(parse(kind))
  assert.equal(parse('unknown'), null)
})

test('頭飾りの指定は既知の3種類に制限する', () => {
  const parse = (hat: string) => parseSnapshot(JSON.stringify({ self: 1, players: [{ ...me, hat }] }))
  for (const hat of ['crown', 'sprout', 'bow']) assert.ok(parse(hat))
  for (const hat of ['bare', 'none', 'unknown']) assert.equal(parse(hat), null)
})

test('衣装は未指定または選択肢の3種類に限る', () => {
  const parse = (outfit?: string) => parseSnapshot(JSON.stringify({ self: 1, players: [{ ...me, outfit }] }))
  for (const outfit of [undefined, 'shirt', 'coat', 'overalls']) assert.ok(parse(outfit))
  assert.equal(parse('unknown'), null)
})
