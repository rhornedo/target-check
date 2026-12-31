import { GIFEncoder, applyPalette } from 'gifenc'
import { strip, framePlan } from './review.mjs'
export const themes = {
  Tide: ['#092b36', '#fff8db', '#ffac58', '#075161', '#097885', '#20a59a'],
  Dusk: ['#35294d', '#fff8e9', '#ffcc78', '#6f3d69', '#ae5364', '#fa885d'],
  Paper: ['#fff2d6', '#272334', '#ef5b30', '#ffd280', '#ff9865', '#db4836'],
}
const width = 640,
  height = 360
function circle(c, x, y, r, col) {
  c.fillStyle = col
  c.beginPath()
  c.arc(x, y, r, 0, 2 * Math.PI)
  c.fill()
}
export function draw(c, text, t, theme) {
  const [bg, ink, sun, ...waves] = themes[theme]
  c.fillStyle = bg
  c.fillRect(0, 0, width, height)
  const phase = t / 1600
  circle(c, 499 + 9 * Math.sin(phase * 0.61), 304, 48, sun)
  waves.forEach((color, i) => {
    c.fillStyle = color
    c.beginPath()
    c.moveTo(0, 360)
    for (let x = 0; x <= 640; x += 4) {
      const h =
        292 +
        i * 25 +
        15 * Math.sin(phase * (i === 1 ? -1 : 1) + x * 0.014 + i * 4) +
        7 * Math.sin(x * 0.022 + phase + i * 2)
      c.lineTo(x, h)
    }
    c.lineTo(640, 360)
    c.fill()
  })
  for (let i = 0; i < 3; i++) {
    const x = 80 + i * 37 + 12 * Math.cos(0.55 * phase),
      y = 62 - i * 10 + 7 * Math.sin(i * 1.3 + phase * 0.56)
    c.lineWidth = 3
    c.strokeStyle = sun
    c.lineCap = 'round'
    c.beginPath()
    c.moveTo(x - 10, y - 4)
    c.quadraticCurveTo(x - 3, y - 3, x, y + 2)
    c.quadraticCurveTo(x + 2, y - 4, x + 9, y - 6)
    c.stroke()
  }
  if (!text) return true
  c.fillStyle = ink
  c.textAlign = 'center'
  c.textBaseline = 'middle'
  // Reflow for the card, leaving the actual caption file unchanged.
  const words = text.replaceAll('\n', ' ').split(/\s+/)
  for (let size = 42; size >= 20; size -= 2) {
    c.font = '730 ' + size + 'px DM, sans-serif'
    const lines = []
    let line = ''
    for (const word of words) {
      const next = line ? line + ' ' + word : word
      if (c.measureText(next).width > 560 && line) {
        lines.push(line)
        line = word
      } else line = next
    }
    lines.push(line)
    if (lines.length * size * 1.22 > 178 || lines.some((l) => c.measureText(l).width > 560))
      continue
    // Avoid leaving a final word on a line by itself where a balanced wrap fits.
    for (let i = lines.length - 1; i > 0; i--) {
      const previous = lines[i - 1].split(' ')
      while (previous.length > 1) {
        const proposal = previous.at(-1) + ' ' + lines[i]
        const shortened = previous.slice(0, -1).join(' ')
        const gap = (a, b) => Math.abs(c.measureText(a).width - c.measureText(b).width)
        if (
          c.measureText(proposal).width > 560 ||
          gap(shortened, proposal) >= gap(lines[i - 1], lines[i])
        )
          break
        previous.pop()
        lines[i - 1] = shortened
        lines[i] = proposal
      }
    }
    lines.forEach((l, i) => c.fillText(l, 320, 164 + (i - (lines.length - 1) / 2) * size * 1.2))
    return true
  }
  c.font = '600 20px DM, sans-serif'
  c.fillText('Shorten this caption to fit the animation.', 320, 160)
  return false
}
export async function animate(cues, theme, progress) {
  const frames = framePlan(cues)
  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const c = canvas.getContext('2d', { willReadFrequently: true })
  await document.fonts.load('730 40px DM')
  const gif = GIFEncoder()
  const palette = themes[theme].map((hex) =>
    [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16)),
  )
  const [bg, fg] = palette
  for (let i = 1; i < 24; i++)
    palette.push(bg.map((n, k) => Math.round(n + ((fg[k] - n) * i) / 24)))
  for (const [i, { at, delay }] of frames.entries()) {
    const text = cues
      .filter((r) => Math.round(r.start / 10) * 10 <= at && at < Math.round(r.end / 10) * 10)
      .map((r) => strip(r.text))
      .join('\n')
    if (!draw(c, text, at, theme))
      throw Error(
        'Too much text on screen at ' +
          (at / 1000).toFixed(2) +
          ' s. Shorten the caption or remove an overlap.',
      )
    const indexed = applyPalette(c.getImageData(0, 0, width, height).data, palette)
    gif.writeFrame(indexed, width, height, {
      palette: i === 0 ? palette : undefined,
      delay,
      repeat: 0,
    })
    if (i % 10 === 0) {
      progress(Math.round((100 * i) / frames.length))
      await new Promise((resolve) => setTimeout(resolve, 0))
    }
  }
  gif.finish()
  return gif.bytes()
}
