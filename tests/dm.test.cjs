const assert = require('node:assert/strict')
const { randomUUID } = require('node:crypto')
const test = require('node:test')
const { chromium } = require('playwright')

async function accounts(t) {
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
  const { p: owner, id: ownerId } = await join()
  const { p: a, id: aid } = await join()
  const { p: b, id: bid } = await join()
  assert.ok(await a.evaluate(async () => (await fetch('/api/profile', {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ displayName: '星読み' }),
  })).ok))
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
  return { owner, ownerId, office, a, aid, b, bid, button, membership }
}

test('DMの配信、未読、履歴と所属の境界', { timeout: 120000 }, async t => {
  const { owner, office, a, aid, b, bid, button, membership } = await accounts(t)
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
  await b.getByRole('log').locator('small').filter({ hasText: '星読み #' + aid }).first().waitFor()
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

test('グループの参加期間、未読、管理権限の引き継ぎ', { timeout: 120000 }, async t => {
  const { owner, ownerId, a, aid, b, bid, button } = await accounts(t)
  const post = async (p, text) => {
    await p.getByLabel('メッセージを入力').fill(text)
    await button(p, '送信').click()
    await p.getByRole('log').getByText(text).waitFor()
  }
  for (const p of [a, b]) p.on('dialog', dialog => dialog.accept())
  await button(a, 'グループ').click()
  await a.getByLabel('グループ名').fill('星空観測部')
  await button(a, 'グループを作成').click()
  await post(a, '結成時の投稿')
  const id = await a.evaluate(async () => (await (await fetch('/api/groups')).json())[0].id)
  const status = p => p.evaluate(async id => (await fetch('/api/groups/' + id)).status, id)
  assert.equal(await status(owner), 404)
  assert.equal(await status(b), 404)
  await a.locator('.group-people summary').click()
  async function add(user, count) {
    await a.getByLabel('追加する利用者ID').fill(String(user))
    await button(a, 'メンバーを追加').click()
    await a.getByText('メンバー（' + count + '人）').waitFor()
  }
  await add(bid, 2)
  await post(a, '今夜の観測')
  await b.getByRole('button', { name: /グループ.*未読1件/ }).click()
  await b.getByRole('button', { name: /星空観測部.*未読1件/ }).click()
  await b.getByRole('log').getByText('今夜の観測').waitFor()
  await b.getByRole('log').locator('small').filter({ hasText: '星読み #' + aid }).first().waitFor()
  assert.equal(await b.getByText('結成時の投稿').count(), 0)
  await b.locator('.group-people summary').click()
  assert.equal(await button(b, 'メンバーを追加').count(), 0)
  await a.getByText('ファイルを共有', { exact: true }).click()
  const pick = buffer => a.getByLabel('ファイルを選択').setInputFiles({
    name: '観測メモ.txt', mimeType: 'text/plain', buffer,
  })
  await pick(Buffer.alloc(1048577))
  assert.ok(await button(a, 'ファイルを送信').isDisabled())
  const bytes = Buffer.from('星空の観測メモ')
  await pick(bytes)
  await button(a, 'ファイルを送信').click()
  const saving = b.waitForEvent('download')
  await b.getByRole('button', { name: /観測メモ.txt.*保存/ }).click()
  const saved = await saving
  assert.equal(saved.suggestedFilename(), '観測メモ.txt')
  assert.deepEqual(await require('node:fs/promises').readFile(await saved.path()), bytes)
  const fileStatus = p => p.evaluate(async id =>
    (await fetch('/api/groups/' + id + '/files/3')).status, id)
  assert.equal(await fileStatus(b), 200)
  assert.equal(await fileStatus(owner), 404)
  assert.equal(await button(b, '共有を取り消す').count(), 0)
  await b.getByText('ファイルを共有', { exact: true }).click()
  await b.getByLabel('ファイルを選択').setInputFiles({
    name: '下書き.txt', mimeType: 'text/plain', buffer: bytes,
  })
  await button(b, 'ファイルを送信').click()
  await a.getByRole('button', { name: /下書き.txt.*保存/ }).waitFor()
  await button(b, '共有を取り消す').click()
  for (const page of [a, b]) {
    await page.getByText('ファイルの共有が取り消されました').waitFor()
    assert.equal(await page.getByRole('button', { name: /下書き.txt.*保存/ }).count(), 0)
  }
  await post(b, '参加します')
  await a.getByRole('log').getByText('参加します').waitFor()
  await button(a, '外す').click()
  await b.getByText('参加中のグループはありません。').waitFor()
  assert.equal(await status(b), 404)
  assert.equal(await fileStatus(b), 404)
  await post(a, '休止中の投稿')
  await add(bid, 2)
  await b.getByRole('button', { name: /星空観測部/ }).click()
  await b.getByText('参加後のメッセージがここに表示されます。').waitFor()
  assert.equal(await b.getByRole('log').locator('article').count(), 0)
  assert.equal(await fileStatus(b), 404)
  await add(ownerId, 3)
  await post(a, '全員集合')
  await b.getByRole('log').getByText('全員集合').waitFor()
  await owner.getByRole('button', { name: /グループ.*未読1件/ }).waitFor()
  await button(a, '退出する').click()
  await a.getByText('参加中のグループはありません。').waitFor()
  await b.locator('.group-people summary').click()
  await button(b, 'メンバーを追加').waitFor()
  assert.equal(await status(a), 404)
  assert.equal(await b.getByRole('log').getByText('星読み').count(), 0)
})
