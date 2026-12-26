const assert = require('node:assert/strict')
const { randomUUID } = require('node:crypto')
const test = require('node:test')
const { chromium } = require('playwright')

test('2画面で入退室・距離・マイク・再参加を確認する', { timeout: 120000 }, async t => {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM_PATH,
    args: [
      '--host-resolver-rules=MAP dotopia.jp 127.0.0.1',
      '--no-proxy-server',
      '--use-fake-device-for-media-stream',
      '--use-fake-ui-for-media-stream',
      '--autoplay-policy=no-user-gesture-required',
    ],
  })
  t.after(() => browser.close())

  const button = (page, name) => page.getByRole('button', { name, exact: true })
  async function join(checkLogin = false) {
    const context = await browser.newContext()
    const page = await context.newPage()
    // Inspect only aggregate audio counters. Never record tokens or raw audio.
    await page.addInitScript(() => {
      const connections = new Set()
      window.RTCPeerConnection = class extends RTCPeerConnection {
        constructor(...args) {
          super(...args)
          connections.add(this)
        }
      }
      window.micActive = () => [...connections].some(pc =>
        pc.connectionState !== 'closed' && pc.getSenders().some(({ track }) =>
          track?.kind === 'audio' && track.readyState === 'live' && track.enabled))
      window.receivingAudio = async () => {
        for (const connection of connections) {
          for (const stats of (await connection.getStats()).values()) {
            if (stats.type === 'inbound-rtp' && stats.kind === 'audio' &&
                stats.bytesReceived > 0 && stats.totalAudioEnergy > 0) return true
          }
        }
        return false
      }
    })
    await page.goto('https://dotopia.jp')
    await button(page, 'アカウントを作成').click()
    assert.equal(await page.locator('canvas').count(), 0)
    const email = randomUUID() + '@example.invalid'
    const secret = randomUUID()
    await page.getByLabel('メールアドレス').fill(email)
    await page.getByLabel('パスワード').fill(secret)
    await button(page, '登録して入室').click()
    await page.locator('canvas').waitFor()
    if (checkLogin) {
      await page.reload()
      await page.locator('canvas').waitFor()
      const other = await page.context().newPage()
      await other.goto('https://dotopia.jp')
      await other.getByText('2人が在室中').waitFor()
      await button(page, 'ログアウト').click()
      await button(other, 'ログイン').waitFor()
      await other.close()
      await page.getByLabel('メールアドレス').fill(email)
      await page.getByLabel('パスワード').fill(randomUUID())
      await button(page, 'ログイン').click()
      await page.getByRole('alert').waitFor()
      await page.getByLabel('パスワード').fill(secret)
      await button(page, 'ログイン').click()
    }
    await button(page, '近くの人と通話する').click()
    return page
  }

  const a = await join(true)
  const waiting = '近くの参加者を待っています'
  await a.getByText(waiting).waitFor()
  const b = await join()
  const bothMuted = () => Promise.all([a, b].map(async p => {
    await button(p, 'ミュート解除').waitFor()
    await p.waitForFunction(() => !window.micActive())
  }))
  await a.getByText('2人が在室中').waitFor()
  await bothMuted()

  await button(a, 'ミュート解除').click()
  await a.waitForFunction(() => window.micActive())
  await b.waitForFunction(() => window.receivingAudio())
  await button(a, 'ミュート').click()
  await bothMuted()

  // Only A moves. B must also leave the call and release its audio element.
  await a.keyboard.down('ArrowDown')
  await Promise.all([a, b].map(p => p.getByText(waiting).waitFor()))
  await a.keyboard.up('ArrowDown')
  await b.waitForFunction(() => !document.querySelector('audio'))

  await a.keyboard.down('ArrowUp')
  await a.getByText(waiting).waitFor({ state: 'hidden' })
  await a.keyboard.up('ArrowUp')
  await bothMuted()
  await button(b, '通話を終了').click()
  await a.getByText(waiting).waitFor()
  await b.close()
  await a.getByText('1人が在室中').waitFor()
})

test('Google ログインの表示と認証失敗後の復帰', async t => {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM_PATH,
    args: ['--host-resolver-rules=MAP dotopia.jp 127.0.0.1', '--no-proxy-server'],
  })
  t.after(() => browser.close())
  const page = await browser.newPage()
  let enabled = true
  await page.route('**/api/auth/providers', route =>
    route.fulfill({ json: { google: enabled } }))
  await page.goto('https://dotopia.jp/?login=conflict')
  const google = page.getByRole('link', { name: 'Google でログイン' })
  await google.waitFor()
  assert.equal(await google.getAttribute('href'), '/api/auth/google/start')
  await page.getByText(/登録時の方法でログイン/).waitFor()
  assert.equal(new URL(page.url()).search, '')
  enabled = false
  await page.goto('https://dotopia.jp/?login=failed')
  await page.getByText(/Google でのログインに失敗/).waitFor()
  assert.equal(await google.count(), 0)
  await page.getByRole('button', { name: 'ログイン', exact: true }).waitFor()
})
