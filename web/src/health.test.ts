import test from 'node:test'
import assert from 'node:assert/strict'
import { checkHealth } from './health.ts'

test('同一オリジンの正常応答', async () => {
  let path
  const ok = await checkHealth(async url => {
    path = url
    return Response.json({status: 'ok'})
  })
  assert.equal(path, '/api/health')
  assert.equal(ok, true)
})

test('異常応答と通信失敗', async () => {
  for (const response of [
    Response.json({status: 'ok'}, {status: 503}),
    Response.json({status: 'down'}),
    new Response('<html>'),
  ]) {
    assert.equal(await checkHealth(async () => response), false)
  }
  assert.equal(await checkHealth(async () => { throw new Error() }), false)
})
