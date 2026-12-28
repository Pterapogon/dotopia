const assert = require('node:assert/strict')
const { randomUUID } = require('node:crypto')
const test = require('node:test')
const { chromium } = require('playwright')

test('所属先を作成して共有ロビーとの間を移動する', { timeout: 90000 }, async t => {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM_PATH,
    args: ['--host-resolver-rules=MAP dotopia.jp 127.0.0.1', '--no-proxy-server'],
  })
  t.after(() => browser.close())
  async function join() {
    const page = await browser.newPage()
    await page.goto('https://dotopia.jp')
    await page.getByText('アカウントを作成').click()
    await page.getByLabel('メールアドレス').fill(randomUUID() + '@example.invalid')
    await page.getByLabel('パスワード').fill(randomUUID())
    await page.getByText('登録して入室').click()
    await page.locator('canvas').waitFor()
    return page
  }
  const a = await join()
  const b = await join()
  const click = (page, name) => page.getByRole('button', { name, exact: true }).first().click()
  await a.getByText('2人が在室中').waitFor()
  await click(a, 'オフィス一覧')
  async function add(action, name) {
    await click(a, action)
    await a.getByLabel(action).fill(name)
    await click(a, '作成する')
    await a.locator('dialog').getByText(name, { exact: true }).waitFor()
  }
  await add('オフィスを作成', '月の工房')
  await add('ルームを追加', '図書室')
  await add('フロアを追加', '屋上')
  await click(a, '図書室')
  await a.getByText('月の工房 / 1F / 図書室').waitFor()
  await b.getByText('1人が在室中').waitFor()
  await a.getByText('1人が在室中').waitFor()
  assert.deepEqual(await b.evaluate(async () => (await fetch('/api/offices')).json()), [])
  await click(a, 'オフィス一覧')
  await click(a, '共有ロビー')
  await b.getByText('2人が在室中').waitFor()
  await a.getByText('2人が在室中').waitFor()
})
