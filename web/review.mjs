export const kinds = {
  numbers: 'Numbers',
  missing: 'Missing',
  extra: 'Unmatched',
  copy: 'Same text',
  overlap: 'Overlap',
  language: 'Language',
  lines: 'Line count',
  width: 'Long line',
  speed: 'Too fast',
}
export const languages = { en: 'English', es: 'Spanish', fr: 'French' }
export const pad = (n) => String(n).padStart(2, '0')
export function stamp(ms, full = false) {
  const h = Math.floor(ms / 3600000)
  return (
    (full || h ? pad(h) + ':' : '') +
    pad(Math.floor(ms / 60000) % 60) +
    ':' +
    pad(Math.floor(ms / 1000) % 60) +
    (full ? '.' + String(Math.floor(ms) % 1000).padStart(3, '0') : '')
  )
}
export function parseTime(value) {
  const m = /^(?:(\d{1,2}):)?([0-5]\d):([0-5]\d)(?:[.,](\d{1,3}))?$/.exec(value.trim())
  if (!m) throw Error('Enter times like 00:01:23.400.')
  return (+m[1] || 0) * 3600000 + +m[2] * 60000 + +m[3] * 1000 + Number((m[4] || '').padEnd(3, '0'))
}
export const strip = (s) =>
  s
    .replace(/<\/?[biu]>/g, '')
    .replace(
      /&(amp|lt|gt|nbsp|quot|apos);/g,
      (_, key) => ({ amp: '&', lt: '<', gt: '>', nbsp: ' ', quot: '"', apos: "'" })[key],
    )
export function makeRows({ target, source, report }) {
  const refs = new Map(),
    tracks = new Map()
  const rows = []
  for (const { source: src, target: ids } of report.links) {
    for (const i of ids.length ? ids : [-1]) {
      const gap = i < 0,
        base = gap ? source[src[0]] : target[i]
      const row = {
        ...base,
        text: gap ? '' : base.text,
        key: gap ? 's' + src[0] : 't' + i,
        i,
        src,
        ids,
        gap,
        notes: [],
        ref: src.map((j) => source[j].text).join(' / '),
      }
      rows.push(row)
      if (gap) refs.set(src[0], row)
      else tracks.set(i, row)
    }
  }
  for (const note of report.issues) {
    if (note.target?.length) {
      for (const i of note.target) tracks.get(i).notes.push(note)
    } else refs.get(note.source[0]).notes.push(note)
  }
  for (const row of rows) {
    row.id = JSON.stringify([
      row.start,
      row.end,
      row.src,
      row.gap,
      row.text,
      row.notes.map((n) => n.message),
    ])
  }
  return rows.sort((a, b) => a.start - b.start)
}
export function reportCSV(rows, done) {
  const data = [['target_cue', 'reference_cues', 'start', 'end', 'check', 'status', 'detail']]
  for (const row of rows) {
    for (const note of row.notes)
      data.push([
        row.gap ? '' : row.i + 1,
        row.src.map((j) => j + 1).join(' '),
        stamp(row.start, true),
        stamp(row.end, true),
        note.code,
        done.has(row.id) ? 'reviewed' : 'open',
        note.message,
      ])
  }
  return (
    data
      .map((line) => line.map((field) => '"' + String(field).replaceAll('"', '""') + '"').join(','))
      .join('\r\n') + '\r\n'
  )
}
export function save(data, file) {
  const link = document.createElement('a')
  link.href = URL.createObjectURL(
    new Blob([data], { type: file.endsWith('.gif') ? 'image/gif' : 'text/plain;charset=utf-8' }),
  )
  link.download = file
  link.click()
  setTimeout(() => URL.revokeObjectURL(link.href), 5000)
}
export async function readTrack(f) {
  if (!f) return ''
  if (f.size > 2097152) throw Error(f.name + ' exceeds 2 MiB. Split it into shorter tracks.')
  if (!f.size) throw Error(f.name + ' is empty.')
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(await f.arrayBuffer())
  } catch {
    throw Error('Save ' + f.name + ' as UTF-8 and try again.')
  }
}

export function framePlan(cues) {
  const last = Math.max(...cues.map((c) => c.end))
  const end = Math.round(last / 10)
  if (last > 60000 || cues.length > 100)
    throw Error(
      'Use up to 60 seconds and 100 captions for a GIF. Longer tracks can still export as subtitles.',
    )
  const edges = new Set([0, end])
  for (const c of cues) {
    edges.add(Math.round(c.start / 10))
    edges.add(Math.round(c.end / 10))
  }
  const times = [...edges].sort((a, b) => a - b)
  const frames = []
  for (let i = 1; i < times.length; i++) {
    const start = times[i - 1],
      len = times[i] - start
    if (len < 2) throw Error('For GIF playback, separate caption boundaries by at least 20 ms.')
    const parts = Math.max(1, Math.round(len / 16))
    for (let j = 0; j < parts; j++) {
      const left = Math.round((len * j) / parts),
        right = Math.round((len * (j + 1)) / parts)
      frames.push({ at: 10 * (start + left), delay: 10 * (right - left) })
    }
  }
  if (cues.some((c) => c.end - c.start < 20)) throw Error('GIF captions need at least 20 ms each.')
  return frames
}
