// Exercise the published compressed WebAssembly bundle in a worker, not a mock.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { execFileSync } from 'node:child_process'
import { Worker } from 'node:worker_threads'
import { once } from 'node:events'
import test, { after } from 'node:test'
import { makeRows, reportCSV, stamp, parseTime } from './review.mjs'
import { framePlan } from './review.mjs'
import '../docs/engine.js'
const raw = (path) => readFileSync(path, 'utf8')
const worker = new Worker(
  `
 const {parentPort}=require('node:worker_threads')
 globalThis.postMessage=x=>parentPort.postMessage(x)
 globalThis.onmessage=null
 parentPort.on('message',data=>globalThis.onmessage({data}))
 ` + globalThis.captionWorker,
  { eval: true },
)
after(() => worker.terminate())
async function execute(q) {
  const next = once(worker, 'message', { signal: AbortSignal.timeout(12000) })
  worker.postMessage({ id: 1, q })
  const [{ fatal, reply }] = await next
  assert.equal(fatal, undefined)
  return reply
}
const sample = {
  action: 'open',
  targetRaw: raw('examples/crossing.es.srt'),
  sourceRaw: raw('examples/crossing.en.srt'),
  options: { language: 'es' },
}
test('native and WebAssembly reviews match for a split, an omission, a wrong number and timing issues', async () => {
  const data = await execute(sample)
  const cli = JSON.parse(
    execFileSync(
      'go',
      [
        'run',
        './cmd/targetcheck',
        '-source',
        'examples/crossing.en.srt',
        '-lang',
        'es',
        'examples/crossing.es.srt',
      ],
      { encoding: 'utf8' },
    ),
  )
  assert.deepEqual(data.report, cli.review)
  const list = makeRows(data)
  assert.equal(list.length, 13)
  assert.equal(list.filter((r) => r.notes.length).length, 5)
  assert.deepEqual(list[2].ids, [2, 3])
  assert.equal(list.find((r) => r.gap).src[0], 9)
  assert.ok(reportCSV(list, new Set([list[0].id])).includes('"numbers","reviewed"'))
  const target = data.target.slice()
  target[0] = { ...target[0], text: target[0].text.replace('50', '15') }
  target.splice(10, 0, { ...data.source[9], text: 'Este año traje a mi hija.' })
  const corrected = await execute({
    action: 'check',
    source: data.source,
    target,
    options: sample.options,
  })
  assert.deepEqual(
    corrected.report.issues.map((issue) => issue.code),
    ['language', 'overlap', 'speed', 'copy'],
  )
})
test('no files required, timed draft and subtitle exports are lossless', async () => {
  const { target, report } = await execute({
    action: 'draft',
    duration: 8000,
    targetRaw: 'A moon over the water.\nLa dernière traversée.\nNos vemos mañana.',
  })
  assert.equal(target.length, 3)
  assert.equal(target.at(-1).end, 8000)
  assert.deepEqual(report.issues, [])
  for (const format of ['srt', 'vtt']) {
    const { file } = await execute({ action: 'encode', format, target })
    assert.deepEqual((await execute({ action: 'open', targetRaw: file })).target, target)
  }
  assert.ok((await execute({ action: 'open', targetRaw: 'malformed' })).error)
  assert.ok((await execute({ action: 'draft', targetRaw: ' ' })).error)
})
test('timecodes and animation delays preserve exact boundaries in ten-millisecond units', () => {
  for (const t of [0, 123, 10999, 3605000, 359999999]) assert.equal(parseTime(stamp(t, true)), t)
  assert.throws(() => parseTime('00:00:70'))
  const frames = framePlan([
    { start: 100, end: 1256 },
    { start: 1256, end: 4244 },
    { start: 4750, end: 8510 },
  ])
  assert.equal(
    frames.reduce((s, f) => s + f.delay, 0),
    8510,
  )
  assert.deepEqual(
    [100, 1260, 4240, 4750].filter((n) => !frames.some((f) => f.at === n)),
    [],
  )
  for (let t = 2060; t <= 2070; t++) {
    const auto = framePlan([{ start: 0, end: t }])
    assert.equal(
      auto.reduce((s, f) => s + f.delay, 0),
      Math.round(t / 10) * 10,
    )
  }
  assert.throws(() => framePlan([{ start: 0, end: 60001 }]))
})
