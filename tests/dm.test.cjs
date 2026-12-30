const assert = require('node:assert/strict')
const { randomUUID } = require('node:crypto')
const test = require('node:test')
const { chromium } = require('playwright')

test('DMの配信、未読、履歴と所属の境界', { timeout: 120000 }, async t => {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM_PATH,
    args: ['--host-resolver-rules=MAP dotopia.jp 127.0.0.1', '--no-proxy-server'],
  })
  t.after(() => browser.close())
  const button = (p, name) => p.getByRole('button', { name, exact: true })
  async function join() {
    const p = await browser.newPage()
    await p.goto('https://dotopia.jp')
    await button(p, 'アカウントを作成').click()
    await p.getByLabel('メールアドレス').fill(randomUUID() + '@example.invalid')
    await p.getByLabel('パスワード').fill(randomUUID())
    await button(p, '登録して入室').click()
    await button(p, 'DM').waitFor()
    const id = await p.evaluate(async () => (await (await fetch('/api/auth/me')).json()).id)
    return { p, id }
  }
  const { p: owner } = await join()
  const { p: a, id: aid } = await join()
  const { p: b, id: bid } = await join()
  const office = await owner.evaluate(async () => (await (await fetch('/api/offices', {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name: '月面基地' }),
  })).json()).id)
  async function membership(id, method) {
    const result = await owner.evaluate(async ({ office, id, method }) =>
      (await fetch('/api/offices/' + office + '/admins/' + id, { method })).status, { office, id, method })
    assert.equal(result, 204)
  }
  await membership(aid, 'PUT')
  await membership(bid, 'PUT')
  await button(a, 'DM').click()
  await a.getByLabel('相手の利用者ID').fill(String(bid))
  await button(a, '宛先を確認').click()
  const text = '相談です。<strong>明日</strong>はどうですか？ 🌙'
  await a.getByLabel('メッセージを入力').fill(text)
  await button(a, '送信').click()
  await a.getByRole('log').getByText(text).waitFor()
  await b.getByRole('button', { name: /DM.*未読1件/ }).click()
  await b.getByRole('button', { name: /月面基地.*未読1件/ }).click()
  await b.getByRole('log').getByText(text).waitFor()
  assert.equal(await b.getByRole('log').locator('strong').count(), 0)
  await b.getByLabel('メッセージを入力').fill('大丈夫です')
  await button(b, '送信').click()
  await a.getByRole('log').getByText('大丈夫です').waitFor()
  await button(b, '閉じる').click()
  await button(b, 'DM').waitFor()
  const history = (p, peer) => p.evaluate(async ({ office, peer }) => {
    const response = await fetch('/api/dm/' + office + '/' + peer)
    return response.ok ? (await response.json()).messages.length : response.status
  }, { office, peer })
  assert.equal(await history(owner, aid), 0)
  assert.equal(await history(owner, bid), 0)
  assert.deepEqual(await owner.evaluate(async () => (await fetch('/api/dm')).json()), [])
  await b.reload()
  await button(b, 'DM').click()
  await b.getByRole('button', { name: /月面基地/ }).click()
  await b.getByRole('log').getByText(text).waitFor()
  await membership(bid, 'DELETE')
  assert.equal(await history(b, aid), 404)
  assert.equal(await history(a, bid), 404)
  await b.getByRole('alert').waitFor()
  assert.equal(await b.getByRole('log').count(), 0)
})
