import test from 'node:test'
import assert from 'node:assert/strict'
import { combine, mergePage, validPeer } from './dm.ts'

test('DMの履歴と再接続後の新着を重複なく並べる', () => {
  const msg = (id: number) => ({ id, sender: 1, body: '星', sent: 10 })
  assert.deepEqual(combine([msg(2), msg(5)], [msg(1), msg(2)]), [msg(1), msg(2), msg(5)])
})

test('自分自身と不正な利用者IDを宛先にしない', () => {
  for (const v of ['0', '', '1', '2.1', '01', '1e3', '-2', '9007199254740993']) assert.equal(validPeer(v, 1), false)
  assert.ok(validPeer('2', 1))
})

test('再参加後のグループ履歴には以前のキャッシュを混ぜない', () => {
  const message = { id: 5, body: '星', sender: 2, sent: 10 }
  const old = { joined: 1, messages: [{ ...message, id: 3 }, message], more: true, name: '開発' }
  const page = { ...old, joined: 2, messages: [message], more: false }
  assert.deepEqual(mergePage(old, page), page)
  assert.deepEqual(mergePage(old, { ...page, joined: 1 }), old)
})
