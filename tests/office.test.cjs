const assert = require('node:assert/strict')
const { randomUUID } = require('node:crypto')
const test = require('node:test')
const { chromium } = require('playwright')

async function voiceBrowser(t) {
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
  async function join(checkLogin = false, proximity = true) {
    const context = await browser.newContext()
    const page = await context.newPage()
    // Inspect only media state and counters. Never record tokens or raw media.
    await page.addInitScript(() => {
      const connections = new Set()
      window.RTCPeerConnection = class extends RTCPeerConnection {
        constructor(...args) {
          super(...args)
          connections.add(this)
        }
      }
      window.cameraActive = () => [...connections].some(pc =>
        pc.connectionState !== 'closed' && pc.getSenders().some(({ track }) =>
          track?.kind === 'video' && track.readyState === 'live' && track.enabled))
      window.receivingVideo = async () => {
        for (const connection of connections) {
          for (const stats of (await connection.getStats()).values()) {
            if (stats.type === 'inbound-rtp' && stats.kind === 'video' && stats.bytesReceived > 0) return true
          }
        }
        return false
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
    if (proximity) await button(page, '近くの人と通話する').click()
    return page
  }

  return { join, button }
}

test('2画面で入退室・距離・マイク・再参加を確認する', { timeout: 120000 }, async t => {
  const { join, button } = await voiceBrowser(t)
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

test('同じルームの近接通話に限定通話の音声と映像が届かない', { timeout: 120000 }, async t => {
  const { join, button } = await voiceBrowser(t)
  const host = await join(false, false)
  const invited = await join(false, false)
  await host.getByText('2人が在室中').waitFor()

  async function invite() {
    await button(host, '限定通話').click()
    await host.getByRole('checkbox').check()
    await button(host, '選んだ相手を招待').click()
  }
  await invite()
  await button(invited, '辞退する').click()
  await button(host, '限定通話').waitFor()
  await invite()
  await button(invited, '参加する').click()
  for (const page of [host, invited]) await button(page, 'ミュート解除').waitFor()

  for (const page of [host, invited]) {
    await button(page, 'カメラをオン').waitFor()
    assert.equal(await page.locator('video').count(), 0)
  }
  const c = await join()
  const d = await join()
  await host.getByText('4人が在室中').waitFor()
  for (const page of [c, d]) {
    await button(page, 'ミュート解除').waitFor()
    assert.equal(await page.getByText(/参加中　|応答待ち　/).count(), 0)
  }
  // Nearby listeners see their own pair, never the other two private callers.
  for (const [page, count] of [[host, 4], [c, 2]]) {
    await button(page, '4人が在室中').click()
    await page.getByText(/通話中の相手/).nth(count - 1).waitFor()
    assert.equal(await page.getByText(/通話中の相手/).count(), count)
    await button(page, '閉じる').click()
  }
  await button(host, 'ミュート解除').click()
  await invited.waitForFunction(() => window.receivingAudio())
  // Refusing the camera must leave the ongoing audio call intact.
  await invited.evaluate(() => {
    const devices = navigator.mediaDevices
    const capture = devices.getUserMedia.bind(devices)
    devices.getUserMedia = options => options.video
      ? Promise.reject(new DOMException('denied', 'NotAllowedError')) : capture(options)
  })
  await button(invited, 'カメラをオン').click()
  await invited.getByText(/カメラを開始できません/).waitFor()
  assert.equal(await invited.evaluate(() => window.cameraActive()), false)
  await button(invited, 'ミュート解除').waitFor()
  const startCamera = async () => {
    await button(host, 'カメラをオン').click()
    await host.waitForFunction(() => window.cameraActive())
    for (const page of [host, invited]) {
      await page.waitForFunction(() => document.querySelector('video')?.videoWidth > 0)
    }
  }
  await startCamera()
  await invited.waitForFunction(() => window.receivingVideo())
  await button(host, 'カメラをオフ').click()
  await host.waitForFunction(() => !window.cameraActive())
  for (const page of [host, invited]) await page.locator('video').waitFor({ state: 'detached' })
  assert.equal(await host.evaluate(() => window.micActive()), true)
  await startCamera()
  // Both outsiders have working WebRTC connections, with their own mics muted.
  for (const page of [c, d]) {
    assert.equal(await page.evaluate(() => window.receivingAudio()), false)
    assert.equal(await page.locator('audio').count(), 0)
    assert.equal(await page.locator('video').count(), 0)
    assert.equal(await button(page, 'カメラをオン').count(), 0)
    assert.equal(await page.evaluate(() => window.receivingVideo()), false)
  }
  await button(host, '全員の通話を終了').click()
  await host.waitForFunction(() => !window.micActive())
  await host.waitForFunction(() => !window.cameraActive())
  for (const page of [host, invited]) await page.locator('video').waitFor({ state: 'detached' })
  await button(invited, '限定通話').waitFor()
  await button(c, 'ミュート解除').click()
  await d.waitForFunction(() => window.receivingAudio())
})

test('同室で表示名と状態を共有し、再入室で表示名・体色・ペットを復元する', { timeout: 90000 }, async t => {
  const { join, button } = await voiceBrowser(t)
  const a = await join(false, false)
  const b = await join(false, false)
  for (const page of [a, b]) await button(page, '2人が在室中').click()
  const wardrobe = page => page.getByText('アバターを着替える', { exact: true })
  assert.equal(await button(a, '茶トラ').isVisible(), false)
  await wardrobe(a).focus()
  await a.keyboard.press('Enter')
  await button(a, '茶トラ').click()
  await b.getByRole('listitem').filter({ hasText: '茶トラ' }).waitFor()
  const catY = () => {
    const data = document.querySelector('canvas').getContext('2d').getImageData(0, 0, 352, 192).data
    for (let i = 0; i < data.length; i += 4) {
      if (data[i] === 255 && data[i + 1] === 171 && data[i + 2] === 66) return Math.floor(i / 1408)
    }
    return 0
  }
  await b.waitForFunction(catY)
  const before = await b.evaluate(catY)
  assert.ok(before > 0)
  await button(a, '閉じる').click()
  await a.keyboard.press('ArrowDown')
  await b.waitForFunction(start => {
    const ctx = document.querySelector('canvas').getContext('2d')
    const data = ctx.getImageData(0, start + 16, 352, 1).data
    return data.some((v, i) => i % 4 === 0 && v === 255 && data[i+1] === 171 && data[i+2] === 66)
  }, before)
  await button(a, '2人が在室中').click()
  await wardrobe(a).click()
  await button(a, '白うさぎ').click()
  const rabbit = b.getByRole('listitem').filter({ hasText: '白うさぎ' })
  await rabbit.waitFor()
  await button(a, '連れない').click()
  await rabbit.waitFor({ state: 'detached' })
  await button(a, '王冠').click()
  await a.getByRole('button', { name: '王冠', pressed: true }).waitFor()
  await b.waitForFunction(() => {
    const data = document.querySelector('canvas').getContext('2d').getImageData(0, 0, 352, 192).data
    return data.some((v, i) => i % 4 === 0 && v === 255 && data[i + 1] === 165 && data[i + 2] === 50)
  })
  await button(a, '幽霊').click()
  await a.getByRole('button', { name: '幽霊', pressed: true }).waitFor()
  await button(a, 'ぶどう').click()
  const portrait = b.getByRole('listitem').getByRole('img', { name: '幽霊、ぶどう、王冠', exact: true })
  await portrait.locator('svg rect[fill="#ffa532"]').first().waitFor()
  await portrait.locator('svg rect[fill="#d8acff"]').first().waitFor()
  await b.waitForFunction(() => {
    const ctx = document.querySelector('canvas').getContext('2d')
    const data = ctx.getImageData(0, 0, 352, 192).data
    let pixels = 0
    for (let i = 0; i < data.length; i += 4) {
      if (data[i] === 216 && data[i + 1] === 172 && data[i + 2] === 255) pixels++
    }
    return pixels > 20
  })
  await button(a, '茶トラ').click()
  await b.getByRole('listitem').filter({ hasText: '茶トラ' }).waitFor()
  await a.getByLabel('表示名').fill('月見うさぎ')
  await button(a, '名前を保存').click()
  const row = b.getByRole('listitem').filter({ hasText: '月見うさぎ' })
  await row.waitFor()
  for (const status of ['離席中', '集中中']) {
    await button(a, status).click()
    await row.getByText(status).waitFor()
  }
  await a.reload()
  await button(a, '2人が在室中').click()
  await row.getByText('在席', { exact: true }).waitFor()
  for (const page of [a, b]) await wardrobe(page).click()
  for (const choice of ['幽霊', 'ぶどう', '茶トラ', '王冠']) {
    assert.equal(await button(a, choice).getAttribute('aria-pressed'), 'true')
    assert.equal(await button(b, choice).getAttribute('aria-pressed'), 'false')
  }
  assert.equal(await a.getByLabel('表示名').inputValue(), '月見うさぎ')
  await a.getByLabel('表示名').fill('')
  await button(a, '名前を保存').click()
  await row.waitFor({ state: 'detached' })
  assert.equal(await b.getByRole('listitem').count(), 2)
})

test('3画面でリアクション・挙手・ノックの配信範囲を確認する', { timeout: 90000 }, async t => {
  const { join, button } = await voiceBrowser(t)
  const a = await join(false, false)
  const b = await join(false, false)
  const c = await join(false, false)
  for (const p of [a, b, c]) await button(p, '3人が在室中').waitFor()
  await button(b, '3人が在室中').click()
  const portrait = b.getByRole('listitem').getByRole('img', { name: /スライム、ミント、/ })
  const drawings = new Set()
  for (const pose of ['座る', '寝る', '踊る']) {
    await button(a, pose).click()
    await c.getByRole('img', { name: new RegExp(pose) }).waitFor()
    await b.getByRole('listitem').getByRole('img', { name: 'スライム、ミント、' + pose }).waitFor()
    drawings.add(await portrait.locator('svg').innerHTML())
  }
  await a.keyboard.press('ArrowDown')
  await c.getByRole('img', { name: /踊る/ }).waitFor({ state: 'detached' })
  await portrait.waitFor({ state: 'detached' })
  assert.equal(drawings.size, 3)
  const heartPixels = visible => {
    const ctx = document.querySelector('canvas').getContext('2d')
    const data = ctx.getImageData(0, 0, ctx.canvas.width, ctx.canvas.height).data
    return data.some((v, i) => i % 4 === 0 && v === 255 && data[i + 1] === 56 && data[i + 2] === 110) === visible
  }
  const heart = b.getByRole('listitem').getByRole('img', { name: 'スライム、ミント、ハート' })
  await button(a, 'ハート').click()
  await heart.locator('rect[fill="#ff386e"]').first().waitFor({ timeout: 5000 })
  await c.waitForFunction(heartPixels, true, { timeout: 5000 })
  await heart.waitFor({ state: 'detached', timeout: 7000 })
  await c.waitForFunction(heartPixels, false, { timeout: 5000 })
  await button(b, '閉じる').click()
  await button(b, '挙手').click()
  await c.getByRole('img', { name: /挙手中/ }).waitFor()
  await button(a, '挙手').click()
  await button(b, '拍手').click()
  const clap = c.getByRole('img', { name: /拍手/ })
  await clap.waitFor()
  await clap.waitFor({ state: 'hidden', timeout: 7000 })
  assert.equal(await c.getByRole('img', { name: /挙手中/ }).count(), 2)

  await button(a, '3人が在室中').click()
  const rows = a.getByRole('listitem')
  await rows.nth(1).getByText('（自分）').waitFor()
  await rows.first().getByRole('button', { name: /にノック/ }).click()
  await a.getByText(/ノックしました/).waitFor()
  await b.getByText('ノックが届きました').waitFor()
  await b.locator('.notice-card').getByRole('img', { name: 'スライム、ミント' }).waitFor()
  assert.equal(await c.locator('.notice-card').count(), 0)
  await button(b, '確認しました').click()
  await a.getByText('ノックを確認してくれました').waitFor()
  assert.equal(await c.locator('.notice-card').count(), 0)
  await button(a, '返信を閉じる').click()
  await button(a, '閉じる').click()
  await button(b, '手を下ろす').click()
  await a.close()
  await c.getByText('2人が在室中').waitFor()
  await c.getByRole('img', { name: /挙手中/ }).waitFor({ state: 'hidden' })

  await button(c, '2人が在室中').click()
  await c.getByRole('button', { name: /にノック/ }).click()
  await button(b, '返信せず閉じる').click()
  assert.equal(await c.locator('.notice-card').count(), 0)
  await button(b, '近くの人と通話する').waitFor()
})

test('限定通話で参加者が増えると映像を停止し、遅れた許可を引き継がない', { timeout: 90000 }, async t => {
  const { join, button } = await voiceBrowser(t)
  const host = await join(false, false)
  const guest = await join(false, false)
  const later = await join(false, false)
  await host.getByText('3人が在室中').waitFor()
  await button(host, '限定通話').click()
  for (const box of await host.getByRole('checkbox').all()) await box.check()
  await button(host, '選んだ相手を招待').click()
  await button(guest, '参加する').click()
  await button(host, 'カメラをオン').click()
  await guest.waitForFunction(() => document.querySelector('video')?.videoWidth > 0)
  assert.equal(await later.locator('video').count(), 0)

  // Delay a camera request until the original call has been replaced.
  await guest.evaluate(() => {
    const devices = navigator.mediaDevices
    const capture = devices.getUserMedia.bind(devices)
    devices.getUserMedia = async options => {
      if (!options.video) return capture(options)
      await new Promise(resolve => { window.allowCamera = resolve })
      const stream = await capture(options)
      window.lateTrack = stream.getVideoTracks()[0]
      return stream
    }
  })
  await button(guest, 'カメラをオン').click()
  await guest.waitForFunction(() => !!window.allowCamera)
  await button(later, '参加する').click()
  for (const page of [host, guest, later]) {
    await page.locator('video').waitFor({ state: 'detached' })
    await button(page, 'カメラをオン').waitFor()
  }
  await guest.evaluate(() => window.allowCamera())
  await guest.waitForFunction(() => window.lateTrack?.readyState === 'ended')
  for (const page of [host, guest, later]) {
    assert.equal(await page.evaluate(() => window.cameraActive()), false)
    assert.equal(await page.locator('video').count(), 0)
  }
  assert.equal(await later.evaluate(() => window.receivingVideo()), false)
  await button(host, '全員の通話を終了').click()
})

test('限定通話の画面共有は映像だけを送り、ブラウザとアプリの両方から停止できる', { timeout: 120000 }, async t => {
  const { join, button } = await voiceBrowser(t)
  const host = await join(false, false)
  const peer = await join(false, false)
  await host.getByText('2人が在室中').waitFor()
  await button(host, '限定通話').click()
  await host.getByRole('checkbox').check()
  await button(host, '選んだ相手を招待').click()
  await button(peer, '参加する').click()
  await button(host, '画面を共有').waitFor()
  const outside = await join()
  const other = await join()
  for (const page of [outside, other]) {
    await button(page, 'ミュート解除').waitFor()
    assert.equal(await button(page, '画面を共有').count(), 0)
  }

  // Capture only generated pixels, never the desktop. Cancel the first prompt.
  await host.evaluate(() => {
    let cancelled = false
    navigator.mediaDevices.getDisplayMedia = async options => {
      if (!cancelled) {
        cancelled = true
        throw new DOMException('cancelled', 'NotAllowedError')
      }
      window.audioRequested = !!options.audio
      const canvas = document.createElement('canvas')
      canvas.width = 640
      canvas.height = 360
      const ctx = canvas.getContext('2d')
      const stream = canvas.captureStream(12)
      const [track] = stream.getVideoTracks()
      window.display = track
      const timer = setInterval(() => {
        if (track.readyState === 'ended') return clearInterval(timer)
        ctx.fillStyle = '#304880'
        ctx.fillRect(0, 0, 640, 360)
        ctx.fillStyle = 'white'
        ctx.fillText(String(performance.now()), 30, 30)
      }, 80)
      return stream
    }
  })
  await button(host, '画面を共有').click()
  await host.getByText(/画面共有を開始できません/).waitFor()
  const start = async () => {
    await button(host, '画面を共有').click()
    await peer.waitForFunction(() => document.querySelector('.screen-strip video')?.videoWidth > 0)
    assert.equal(await host.evaluate(() => window.audioRequested), false)
  }
  await start()
  await peer.waitForFunction(() => window.receivingVideo())
  await button(peer, '全画面表示').click()
  await peer.waitForFunction(() => document.fullscreenElement?.tagName === 'VIDEO')
  await peer.evaluate(() => document.exitFullscreen())
  for (const page of [outside, other]) assert.equal(await page.evaluate(() => window.receivingVideo()), false)
  await host.evaluate(() => {
    window.display.stop()
    window.display.dispatchEvent(new Event('ended'))
  })
  await peer.locator('.screen-strip').waitFor({ state: 'detached' })
  await start()
  await button(host, 'カメラをオン').click()
  await peer.waitForFunction(() => document.querySelectorAll('video').length === 2)
  await button(host, '共有を停止').click()
  await peer.locator('.screen-strip').waitFor({ state: 'detached' })
  assert.equal(await host.evaluate(() => window.display.readyState), 'ended')
  assert.equal(await peer.locator('video').count(), 1)
  await start()
  await button(host, '全員の通話を終了').click()
  await host.waitForFunction(() => window.display.readyState === 'ended')
  await peer.locator('video').first().waitFor({ state: 'detached' })
})

test('ホワイトボードを共同編集し、参加者が変わったら破棄する', { timeout: 90000 }, async t => {
  const { join, button } = await voiceBrowser(t)
  const a = await join(false, false)
  const b = await join(false, false)
  const c = await join(false, false)
  await a.getByText('3人が在室中').waitFor()
  await button(a, '限定通話').click()
  for (const box of await a.getByRole('checkbox').all()) await box.check()
  await button(a, '選んだ相手を招待').click()
  await button(b, '参加する').click()
  assert.equal(await button(c, 'ホワイトボード').count(), 0)
  for (const page of [a, b]) await button(page, 'ホワイトボード').click()
  const svg = page => page.locator('.whiteboard svg')
  const rect = await svg(a).boundingBox()
  await a.mouse.move(rect.x + 40, rect.y + 40)
  await a.mouse.down()
  await a.mouse.move(rect.x + 150, rect.y + 120, { steps: 8 })
  await a.mouse.up()
  await svg(b).locator('polyline').waitFor()
  assert.ok(await button(b, '自分の線を戻す').isDisabled())
  await button(b, '赤').click()
  await svg(b).click()
  await svg(a).locator('circle').waitFor()
  await button(a, '自分の線を戻す').click()
  await svg(b).locator('polyline').waitFor({ state: 'detached' })
  assert.equal(await svg(b).locator('circle').count(), 1)
  await button(c, '参加する').click()
  for (const page of [a, b, c]) {
    await button(page, 'ホワイトボード').click()
    assert.equal(await svg(page).locator('circle,polyline').count(), 0)
  }
})
