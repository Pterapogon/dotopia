const assert = require('node:assert/strict')
const { randomUUID } = require('node:crypto')
const test = require('node:test')
const { chromium } = require('playwright')

const click = (page, name) => page.getByRole('button', { name, exact: true }).click()

// Check authorization at the socket boundary, independently of the picker.
async function connects(page, path) {
  return page.evaluate(path => new Promise(resolve => {
    const socket = new WebSocket('wss://' + location.host + path)
    socket.onopen = () => { socket.close(); resolve(true) }
    socket.onerror = () => resolve(false)
  }), path)
}

test('ゲスト招待の範囲・申請・承認・拒否', { timeout: 100000 }, async t => {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM_PATH,
    args: ['--host-resolver-rules=MAP dotopia.jp 127.0.0.1', '--no-proxy-server'],
  })
  t.after(() => browser.close())
  const host = await browser.newPage()
  await host.goto('https://dotopia.jp')
  await click(host, 'アカウントを作成')
  await host.getByLabel('メールアドレス').fill(randomUUID() + '@example.invalid')
  await host.getByLabel('パスワード').fill(randomUUID())
  await click(host, '登録して入室')
  await click(host, 'オフィス一覧')
  for (const [action, name] of [['オフィスを作成', '空の城'], ['ルームを追加', '応接室']]) {
    await click(host, action)
    await host.getByLabel(action).fill(name)
    await click(host, '作成する')
    await host.getByText(name, { exact: true }).waitFor()
  }
  const [other, room] = await host.evaluate(async () =>
    (await (await fetch('/api/offices')).json())[0].floors[0].rooms.map(r => r.id))
  const socket = id => '/api/guest/rooms/' + id + '/socket'
  await click(host, '応接室')
  await host.getByText('1人が在室中').waitFor()
  await click(host, 'オフィス一覧')
  await click(host, 'ゲスト招待')
  await host.getByLabel('移動できる範囲').selectOption({ label: '空の城 / 1F / 応接室' })

  async function apply(name) {
    await click(host, '招待URLを発行')
    const link = await host.getByLabel('招待URL', { exact: true }).inputValue()
    await click(host, '非表示')
    const guest = await browser.newPage()
    // Keep generated invitation data out of navigation errors.
    await guest.goto('https://dotopia.jp')
    await guest.getByRole('button', { name: 'アカウントを作成', exact: true }).waitFor()
    await guest.evaluate(url => { location.href = url }, link)
    await guest.getByLabel('表示名').fill(name)
    await click(guest, '参加を申請')
    await guest.getByText('招待者の承認を待っています').waitFor()
    await host.getByText(name, { exact: true }).waitFor()
    return guest
  }

  const first = await apply('訪問者A')
  await t.test('承認前は入室できない', async () => {
    assert.equal(await first.locator('canvas').count(), 0)
    assert.equal(await connects(first, socket(room)), false)
  })
  await t.test('拒否した申請では入室できない', async () => {
    await click(host, '拒否')
    await first.getByText('参加申請が拒否されました').waitFor()
    assert.equal(await connects(first, socket(room)), false)
  })
  const second = await apply('訪問者B')
  await click(host, '承認')
  await second.getByText('承認されました').waitFor()
  await second.reload()
  await second.getByText('承認されました').waitFor()
  await t.test('承認後も隣室・共有ロビー・会員APIにはアクセスできない', async () => {
    assert.equal(await second.locator('option').count(), 1)
    assert.equal(await second.evaluate(async () => (await fetch('/api/dm')).status), 401)
    assert.equal(await second.evaluate(async () => (await fetch('/api/groups')).status), 401)
    assert.equal(await second.evaluate(async () => (await fetch('/api/profile/avatar', {
      method: 'POST', headers: { 'Content-Type': 'application/json', 'X-Dotopia-User': '1' },
      body: JSON.stringify({ pet: 'cat' }),
    })).status), 401)
    assert.equal(await connects(second, socket(other)), false)
    assert.equal(await connects(second, '/api/office'), false)
    assert.equal(await second.evaluate(async () => (await fetch('/api/offices')).status), 401)
  })
  await click(host, '閉じる')
  await click(second, '入室する')
  for (const p of [host, second]) await p.getByText('2人が在室中').waitFor()
  for (const p of [host, second]) {
    await click(p, '2人が在室中')
    const row = p.getByRole('listitem').filter({ hasText: '訪問者B' })
    await row.getByText('ゲスト', { exact: true }).waitFor()
    assert.equal(await p.getByLabel('表示名').count(), p === host ? 1 : 0)
    if (p === second) {
      await p.getByText('アバターを着替える', { exact: true }).click()
      await click(p, '人間')
      await click(p, 'オーバーオール')
      await row.getByRole('img', { name: /オーバーオール/ }).waitFor()
      await click(p, 'リボン')
      await p.getByRole('button', { name: 'リボン', pressed: true }).waitFor()
      await click(p, 'ドラゴン')
      await row.getByRole('img', { name: 'ドラゴン、ミント、リボン' }).waitFor()
      await click(host, '2人が在室中')
      await host.getByRole('listitem').filter({ hasText: '訪問者B' }).getByRole('img', { name: 'ドラゴン、ミント、リボン' }).waitFor()
      await click(host, '閉じる')
      await click(p, '飾りなし')
      await p.getByRole('button', { name: '飾りなし', pressed: true }).waitFor()
      await click(p, '白うさぎ')
      await p.getByRole('button', { name: '白うさぎ', pressed: true }).waitFor()
      await p.getByText('アバター設定は今回の入室中だけ変更できます。').waitFor()
    }
    await click(p, '閉じる')
  }
  for (const p of [host, second]) await click(p, '近くの人と通話する')
  for (const p of [host, second]) await p.getByText('ミュート解除').waitFor()
  await click(second, '退室して移動先を選ぶ')
  await host.getByText('1人が在室中').waitFor()
  await host.getByText('近くの参加者を待っています').waitFor()
})
