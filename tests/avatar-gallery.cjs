const assert = require('node:assert/strict')
const path = require('node:path')
const { chromium } = require('playwright')
const { avatarFrame, expression, inks, kinds, styles, hairColors } = require('../web/src/avatars.ts')
const { palette, colors } = require('../web/src/presence.ts')
const ja = require('../web/src/ja.json')

const columns = [
  ['stand', 'bare', 'shirt'],
  ['sit', 'sprout', 'coat'],
  ['sleep', 'bow', 'overalls'],
  ['dance', 'crown', 'overalls'],
]

const reactions = ['wave', 'laugh', 'heart', 'surprise']

function sprite(kind, row, column, faces) {
  const [pose, hat, outfit] = columns[column]
  const color = colors[(row + column) % colors.length]
  const paint = inks(palette[color], hairColors[column % hairColors.length])
  const pixels = avatarFrame(kind, faces ? 'stand' : pose, hat, styles[column % styles.length],
    outfit, faces ? expression(reactions[column]) : undefined)
  const rects = pixels.map((line, y) => [...line].map((key, x) => {
    if (key === '.') return ''
    assert.ok(paint[key], kind + ' / ' + pose + ' / ' + key)
    return `<rect width="1" height="1" x="${x}" y="${y}" fill="${paint[key]}"/>`
  }).join('')).join('')
  return `<div><svg viewBox="0 0 16 16" width="96" height="96">${rects}</svg></div>`
}

async function generate(faces) {
  const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH })
  try {
    const page = await browser.newPage({ viewport: { width: 920, height: 156 + kinds.length * 126 } })
    const labels = faces ? reactions.map(key => ja[key]) : columns.map(([pose]) => pose === 'stand' ? '立つ' : ja[pose])
    const headings = labels.map(label => `<strong>${label}</strong>`)
    const rows = kinds.map((kind, row) => {
      assert.ok(ja[kind], kind)
      return `<strong>${ja[kind]}</strong>` + columns.map((_, col) => sprite(kind, row, col, faces)).join('')
    })
    await page.setContent(`
      <meta charset="utf-8">
      <style>
        body { margin:26px 44px; background:#191532; color:#f0efff; font:16px "Noto Sans CJK JP" }
        header { font:bold 38px sans-serif; color:#83f3cb }
        b { font:600 18px "Noto Sans CJK JP"; color:white; margin-left:16px }
        main { display:grid; grid-template-columns:110px repeat(4,1fr); gap:10px; align-items:center;
          text-align:center; margin-top:18px }
        div { background:radial-gradient(#514776 1px,transparent 1px) 0 0/16px 16px,#39315a;
          border-radius:14px; height:116px; display:grid; place-items:center }
        strong { font-weight:500; color:#ddd6ff }
      </style>
      <header>dotopia <b>${faces ? '表情見本帳' : 'アバター見本帳'}</b></header>
      <main><i></i>${headings.join('')}${rows.join('')}</main>`)
    assert.equal(await page.locator('svg').count(), kinds.length * columns.length)
    await page.screenshot({ path: path.resolve(__dirname, faces ? '../docs/expressions.png' : '../docs/avatars.png') })
  } finally {
    await browser.close()
  }
}

generate(false).then(() => generate(true)).catch(error => {
  console.error(error)
  process.exitCode = 1
})
