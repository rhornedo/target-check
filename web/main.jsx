import { themes, animate } from './card.mjs'
import { Create, Tap, clipLength } from './create.jsx'
import { useState, useRef, useEffect, useMemo } from 'react'
import { createRoot } from 'react-dom/client'
import {
  ArrowRight,
  Upload,
  Timer,
  Download,
  Undo2,
  Redo2,
  SlidersHorizontal,
  Search,
  Clock3,
  CircleHelp,
  Check,
  LockKeyhole,
  Flag,
  Trash2,
  RotateCcw,
} from 'lucide-react'
import { ask } from './client.mjs'
import { stamp, parseTime, makeRows, save, reportCSV, kinds, strip, languages } from './review.mjs'
import { Player } from './player.jsx'
import { Dialog, Help, Shift, Settings, Export, Open } from './dialogs.jsx'
const defaults = { language: '', cps: 20, width: 42 }
const menu = {
  tap: 'Tap along',
  open: 'Check existing subtitles',
  settings: 'Review settings',
  shift: 'Shift timing',
  export: 'Export',
  help: 'How it works',
}
const keyFor = (r) => (r.gap ? 'Gap' : '#' + String(r.i + 1).padStart(2, '0'))
function initial(r) {
  return { start: stamp(r.start, true), end: stamp(r.end, true), text: r.text }
}
function flagLabel(row, done) {
  if (!row.notes.length) return null
  if (done.has(row.id))
    return (
      <span className="chip ok">
        <Check size={12} />
        Reviewed
      </span>
    )
  const code = row.notes[0].code
  return (
    <span className={'chip ' + code}>
      {kinds[code]}
      {row.notes.length > 1 ? ' +' + (row.notes.length - 1) : ''}
    </span>
  )
}
function Queue({ list, done, active, choose, quantity, filter, setFilter }) {
  const [search, Q] = useState(''),
    [page, P] = useState(0)
  const selected = useRef(null)
  const items = useMemo(
    () =>
      list.filter(
        (row) =>
          (!filter || (row.notes.length && !done.has(row.id))) &&
          (row.text + ' ' + row.ref + ' ' + keyFor(row))
            .toLowerCase()
            .includes(search.trim().toLowerCase()),
      ),
    [list, done, filter, search],
  )
  const size = 60,
    pages = Math.ceil(items.length / size)
  useEffect(() => {
    const i = items.indexOf(active)
    P(i < 0 ? 0 : Math.floor(i / size))
  }, [active, items])
  useEffect(() => {
    const el = selected.current
    if (!el) return
    const box = el.parentElement,
      y = el.getBoundingClientRect().top - box.getBoundingClientRect().top
    if (y < 0 || y + el.offsetHeight > box.clientHeight) box.scrollTop += y - box.clientHeight / 3
  }, [active, page, items])
  return (
    <section className="queue card">
      <div className="qtop">
        <h2>Subtitles</h2>
        <div className="tabs">
          {['All', 'To review'].map((label, i) => (
            <button
              key={i}
              aria-pressed={filter === !!i}
              onClick={() => {
                setFilter(!!i)
                Q('')
              }}
            >
              {label} <b>{i ? quantity : list.length}</b>
            </button>
          ))}
        </div>
      </div>
      <div className="search">
        <Search size={17} />
        <input
          type="search"
          placeholder="Search both tracks"
          aria-label="Search both tracks"
          value={search}
          onChange={(e) => Q(e.target.value)}
        />
      </div>
      <div className="scrollRows">
        {items.slice(page * size, page * size + size).map((r) => (
          <button
            ref={active === r ? selected : null}
            className="cue"
            aria-current={r === active}
            key={r.key}
            onClick={() => choose(r)}
          >
            <span className="line">
              <span className="counter">{keyFor(r)}</span>
              <span className="mono">
                {stamp(r.start)} – {stamp(r.end)}
              </span>
              {flagLabel(r, done)}
            </span>
            <span className={'excerpt ' + (r.gap ? 'gap' : '')}>
              {r.gap ? 'Missing · ' + strip(r.ref) : strip(r.text).replaceAll('\n', ' ')}
            </span>
          </button>
        ))}
        {!items.length && (
          <div className="empty">
            {search ? 'Nothing matches your search.' : 'No open flags.'}
            <button
              className="link"
              onClick={() => {
                Q('')
                setFilter(false)
              }}
            >
              See all cues
            </button>
          </div>
        )}
      </div>
      {pages > 1 && (
        <div className="spread pages">
          <button disabled={!page} onClick={() => P(page - 1)}>
            Previous
          </button>
          {page + 1} / {pages}
          <button disabled={page + 1 >= pages} onClick={() => P(page + 1)}>
            Next
          </button>
        </div>
      )}
    </section>
  )
}
function App() {
  const [theme, style] = useState('Tide'),
    [progress, notify] = useState(null)
  const [data, D] = useState(null),
    [media, M] = useState(''),
    [version, V] = useState(0),
    [key, K] = useState(''),
    [modal, show] = useState(''),
    [edit, E] = useState(null),
    [error, fail] = useState(''),
    [message, say] = useState(''),
    [busy, B] = useState(false),
    [filter, F] = useState(false)
  const [undo, U] = useState([]),
    [redo, R] = useState([])
  const player = useRef(),
    newVideo = useRef(),
    editor = useRef()
  const list = useMemo(() => (data ? makeRows(data) : []), [data?.report])
  const active = list.find((r) => r.key === key) ?? list[0]
  const remaining = list.filter((r) => r.notes.length && !data.done.has(r.id))
  const dirty = !!edit && !!active && JSON.stringify(edit) !== JSON.stringify(initial(active))
  const unsaved = dirty || undo.length > 0
  useEffect(() => {
    if (!unsaved) return
    const leave = (e) => {
      e.preventDefault()
      e.returnValue = true
    }
    window.addEventListener('beforeunload', leave)
    return () => window.removeEventListener('beforeunload', leave)
  }, [unsaved])
  useEffect(
    () => () => {
      if (media) URL.revokeObjectURL(media)
    },
    [media],
  )
  useEffect(() => {
    if (!message) return
    const id = setTimeout(() => say(''), 2800)
    return () => clearTimeout(id)
  }, [message])
  useEffect(() => {
    if (active) {
      player.current?.pause()
      player.current?.seek(active.start)
    }
  }, [key, version, data?.report, media])
  function run(f) {
    if (busy) return
    B(true)
    fail('')
    return Promise.resolve()
      .then(f)
      .catch((err) => fail(err.message))
      .finally(() => B(false))
  }
  async function open(files, title, language, file, sample = false) {
    const options = {
      ...defaults,
      language,
      ...(files.action === 'draft' ? { cps: 16, width: 36 } : {}),
    }
    const { target, source = [], report } = await ask({ action: 'open', ...files, options })
    player.current?.pause()
    D({
      title,
      source,
      target,
      report,
      options,
      sample,
      draft: files.action === 'draft',
      done: new Set(),
    })
    V((n) => n + 1)
    M(file ? URL.createObjectURL(file) : '')
    F(false)
    U([])
    R([])
    show('')
    E(null)
    K('t0')
    window.scrollTo(0, 0)
  }
  function example() {
    run(() => open(DEMO, 'The last crossing', 'es', null, true))
  }
  useEffect(() => {
    if (location.hash === '#demo') example()
  }, [])
  function generate(text, seconds, clip) {
    run(async () => {
      const duration = seconds
        ? Math.round(Number(seconds) * 1000)
        : clip
          ? await clipLength(clip)
          : 0
      await open(
        { action: 'draft', targetRaw: text, duration },
        clip?.name || 'My captions',
        '',
        clip,
      )
    })
  }
  function home() {
    if (!data || busy) return
    if (
      (unsaved || data.draft) &&
      !confirm('Start over? Export your work first if you want to keep it.')
    )
      return
    history.replaceState(null, '', location.pathname)
    player.current?.pause()
    M('')
    D(null)
    K('')
    E(null)
    fail('')
    U([])
    R([])
    F(false)
    window.scrollTo(0, 0)
  }
  const allow = () => !dirty || window.confirm('Discard the unsaved edit to this cue?')
  function choose(r, scroll = false) {
    if (!r || busy) return
    if (r.key !== key) {
      if (!allow()) return
      E(null)
      K(r.key)
      fail('')
    }
    player.current?.pause()
    player.current?.seek(r.start)
    if (scroll && innerWidth < 850) editor.current?.scrollIntoView({ block: 'nearest' })
  }
  function next() {
    const dest =
      remaining.find((r) => r.start > active.start) ?? remaining.find((r) => r !== active)
    if (dest) choose(dest)
  }
  const frame = () => ({ data, key })
  function restore(other, from, to, back) {
    if (!other.length || !allow()) return
    const state = other.at(-1)
    from(other.slice(0, -1))
    to((old) => [...old, frame()])
    D(state.data)
    K(state.key)
    E(null)
    F(false)
    fail('')
    say(back ? 'Change undone' : 'Change restored')
  }
  function setData(replacement, newKey, info) {
    U((old) => [...old.slice(-19), frame()])
    R([])
    D(replacement)
    K(newKey)
    E(null)
    show('')
    say(info)
  }
  async function recalc(target, options, newKey, info, clear = false) {
    const { report } = await ask({ action: 'check', target, source: data.source, options })
    const replacement = {
      ...data,
      target,
      options,
      report,
      done: clear ? new Set() : new Set(data.done),
    }
    const rows = makeRows(replacement)
    const keys = new Set(rows.map((r) => r.id))
    replacement.done = new Set([...replacement.done].filter((id) => keys.has(id)))
    setData(replacement, rows.find((r) => r.key === newKey)?.key ?? rows[0].key, info)
    F(false)
  }
  function saveCue() {
    run(async () => {
      const c = { start: parseTime(edit.start), end: parseTime(edit.end), text: edit.text.trim() }
      const idx = active.gap ? data.target.findIndex((r) => r.start > c.start) : active.i
      const pos = idx === -1 ? data.target.length : idx
      const target = data.target.slice()
      target.splice(pos, active.gap ? 0 : 1, c)
      await recalc(target, data.options, 't' + pos, active.gap ? 'Subtitle added' : 'Changes saved')
    })
  }
  function remove() {
    if (!confirm('Remove this subtitle from the edited track? You can undo this.')) return
    const target = data.target.filter((_, i) => i !== active.i)
    run(() =>
      recalc(target, data.options, 't' + Math.min(active.i, target.length - 1), 'Subtitle removed'),
    )
  }
  function mark() {
    const done = new Set(data.done)
    const was = done.has(active.id)
    if (was) done.delete(active.id)
    else done.add(active.id)
    const other =
      remaining.find((r) => r.start > active.start) ?? remaining.find((r) => r !== active)
    setData(
      { ...data, done },
      was || !other ? key : other.key,
      was ? 'Reopened for review' : 'Marked reviewed',
    )
  }
  function menuOpen(m) {
    if (busy) return
    if (dirty && m !== 'help') {
      fail('Save or cancel your cue edit before continuing.')
      return
    }
    player.current?.pause()
    fail('')
    show(m)
  }
  function download(f) {
    run(async () => {
      const file =
        data.title.replace(/\.(vtt|srt)$/i, '').replace(/[/\\?#:]/g, '_') + '-review.' + f
      if (f === 'gif') {
        try {
          notify(0)
          const gif = await animate(data.target, theme, notify)
          save(gif, file)
          show('')
          say('Animation ready')
        } finally {
          notify(null)
        }
        return
      }
      const contents =
        f === 'txt'
          ? data.target.map((r) => strip(r.text).replaceAll('\n', ' ')).join('\n')
          : f === 'csv'
            ? reportCSV(list, data.done)
            : (await ask({ action: 'encode', format: f, target: data.target })).file
      save(contents, file)
      show('')
      say('Download prepared')
    })
  }
  useEffect(() => {
    function keydown(e) {
      if (
        busy ||
        modal ||
        !data ||
        e.target.closest('input,textarea,select,button,[contenteditable]')
      )
        return
      if (e.code === 'Space') {
        e.preventDefault()
        player.current.toggle()
      }
      if (e.key.toLowerCase() === 'n' && !e.metaKey && !e.ctrlKey && !e.altKey) next()
    }
    window.addEventListener('keydown', keydown)
    return () => window.removeEventListener('keydown', keydown)
  })
  const header = (
    <header>
      <div className="wrap top">
        <button className="logo" aria-label="Target Check home" onClick={home}>
          <img src="mark.svg" height="33" width="33" alt="" />
          Target Check
        </button>
        <span className="sep" /> <span className="descriptor">Caption studio</span>
        <nav>
          <button className="guideBtn" onClick={() => menuOpen('help')} aria-label="How it works">
            <CircleHelp size={17} />
            <span>How it works</span>
          </button>
          {data && (
            <button className="plain" onClick={() => menuOpen('open')}>
              <Upload size={16} />
              Open files
            </button>
          )}
          {data ? (
            <button className="primary" onClick={() => menuOpen('export')}>
              <Download size={16} />
              Export
            </button>
          ) : (
            <button className="plain" onClick={() => menuOpen('open')}>
              <Upload size={16} />
              Open subtitles
            </button>
          )}
        </nav>
      </div>
    </header>
  )
  const footer = (
    <footer>
      <span>
        <LockKeyhole size={14} /> Your files stay on this device. Export before leaving.
      </span>
      <div>
        <a href="https://github.com/rhornedo/target-check" target="_blank" rel="noreferrer">
          Code and tests
        </a>
        <a href="licenses.txt" target="_blank" rel="noreferrer">
          Licences
        </a>
      </div>
    </footer>
  )
  if (!data)
    return (
      <>
        {header}
        <Create
          open={() => menuOpen('open')}
          start={generate}
          example={example}
          busy={busy}
          error={modal ? '' : error}
        />
        <div className="wrap">{footer}</div>
        {modal && (
          <Dialog
            title={menu[modal]}
            close={() => {
              show('')
              fail('')
            }}
            busy={busy}
            error={error}
          >
            {modal === 'help' ? (
              <Help />
            ) : (
              <Open run={run} open={open} example={example} changed={false} busy={busy} />
            )}
          </Dialog>
        )}
      </>
    )
  const { options, report, sample, done } = data
  const draft = edit ?? initial(active)
  const set = (k, v) => {
    E({ ...draft, [k]: v })
    fail('')
  }
  const attach = () => {
    player.current.pause()
    newVideo.current.click()
  }
  const changed = undo.length > 0 || data.draft
  const duration = Math.max(
    sample ? 44000 : 0,
    ...list.map((r) => r.end),
    ...data.source.map((r) => r.end),
  )
  const count = list.filter((r) => r.notes.length).length
  const pending = remaining.length
  const selected = done.has(active.id)
  const tm = (() => {
    try {
      return parseTime(draft.end) - parseTime(draft.start)
    } catch {
      return 0
    }
  })()
  const letters = [...strip(draft.text).replaceAll('\n', '')].length
  return (
    <>
      {header}
      <main className="wrap">
        <div className="project">
          <div className="projectName">
            <button className="link" onClick={home}>
              ← New
            </button>
            <h1>{data.title}</h1>
            {sample && <span className="pill">Sample</span>}
          </div>
          <div className="tools">
            <button
              className="icon"
              aria-label="Undo"
              title="Undo"
              disabled={!undo.length || busy}
              onClick={() => restore(undo, U, R, true)}
            >
              <Undo2 size={18} />
            </button>
            <button
              className="icon"
              aria-label="Redo"
              title="Redo"
              disabled={!redo.length || busy}
              onClick={() => restore(redo, R, U, false)}
            >
              <Redo2 size={18} />
            </button>
            <span className="sep" />
            <button className="tapButton" onClick={() => menuOpen('tap')}>
              <Timer size={16} />
              Tap along
            </button>
            <button onClick={() => menuOpen('shift')}>
              <Clock3 size={16} />
              Shift timing
            </button>
            <button onClick={() => menuOpen('settings')}>
              <SlidersHorizontal size={16} />
              Checks
            </button>
          </div>
        </div>
        {report.shift && (
          <div className="suggest">
            <Clock3 size={17} />
            Possible constant offset. Try shifting your subtitles by {report.shift} ms.
            <button className="link" onClick={() => menuOpen('shift')}>
              Review shift
            </button>
          </div>
        )}
        {data.draft && !undo.length && (
          <div className="suggest">
            These times are estimates. Play the preview or use Tap along to match your voice.
          </div>
        )}
        <div className="workspace">
          <div className="left">
            <Player
              key={version + '-' + media}
              ref={player}
              sample={sample}
              media={media}
              active={active}
              choose={choose}
              rows={list}
              duration={duration}
              connect={attach}
              done={done}
              theme={theme}
            />
            {!media && !sample && (
              <div className="styles">
                <div role="group" aria-label="Animation style">
                  {Object.keys(themes).map((name) => (
                    <button key={name} onClick={() => style(name)} aria-pressed={name === theme}>
                      <i style={{ background: themes[name][0] }} />
                      {name}
                    </button>
                  ))}
                </div>
                <button className="link" onClick={attach}>
                  Add video
                </button>
              </div>
            )}
            <input
              hidden
              ref={newVideo}
              type="file"
              accept="video/*"
              aria-label="Attach video"
              onChange={(e) => {
                const f = e.target.files[0]
                if (f) {
                  M(URL.createObjectURL(f))
                  e.target.value = ''
                }
              }}
            />
            {media && (
              <button className="link remove" onClick={() => M('')}>
                Detach local video
              </button>
            )}
            <section className="card editor" ref={editor}>
              <div className="spread">
                <h2>{active.gap ? 'Add missing cue' : 'Cue ' + keyFor(active)}</h2>
                <button
                  className="next"
                  disabled={!remaining.some((r) => r !== active) || busy}
                  onClick={next}
                >
                  Next flag <ArrowRight size={16} />
                </button>
              </div>
              {active.notes.length > 0 && (
                <div className={'notice ' + (selected ? 'accepted' : '')}>
                  {selected ? <Check size={17} /> : <Flag size={16} />}
                  <div>
                    {active.notes.map((n) => (
                      <div key={n.code}>
                        <b>{kinds[n.code]} · </b>
                        {n.message}
                      </div>
                    ))}
                  </div>
                </div>
              )}
              {data.source.length > 0 && (
                <div className="reference">
                  <span className="overline">
                    Reference {active.src.map((x) => '#' + (x + 1)).join(', ')}
                  </span>
                  <p>{active.ref ? strip(active.ref) : 'No reference at this time.'}</p>
                  {active.ids.length > 1 && (
                    <p className="minor">
                      Shared by subtitles {active.ids.map((i) => '#' + (i + 1)).join(', ')}.
                    </p>
                  )}
                </div>
              )}
              <div className="spread">
                <label className="overline" htmlFor="words">
                  {languages[options.language] ?? 'Subtitle'}
                </label>
                <span
                  className={'stat ' + (tm > 0 && letters * 1000 > tm * options.cps ? 'red' : '')}
                >
                  {tm > 0 ? ((letters * 1000) / tm).toFixed(1) + ' chars/s' : 'Check timing'}
                </span>
              </div>
              <textarea
                id="words"
                rows="2"
                aria-label="Subtitle text"
                value={draft.text}
                placeholder="Type the missing subtitle"
                disabled={busy}
                onChange={(e) => set('text', e.target.value)}
                onKeyDown={(e) => {
                  if ((e.metaKey || e.ctrlKey) && e.key === 'Enter' && dirty) saveCue()
                }}
              />
              <div className="times">
                {['start', 'end'].map((k) => (
                  <label key={k}>
                    {k === 'start' ? 'Start' : 'End'}
                    <input
                      value={draft[k]}
                      disabled={busy}
                      spellCheck="false"
                      onChange={(e) => set(k, e.target.value)}
                    />
                  </label>
                ))}
                {!active.gap && (
                  <button
                    className="icon"
                    onClick={remove}
                    title="Delete cue"
                    aria-label="Delete cue"
                    disabled={data.target.length < 2 || busy}
                  >
                    <Trash2 size={16} />
                  </button>
                )}
              </div>
              {error && !modal && (
                <p className="error" role="alert">
                  {error}
                </p>
              )}
              <div className="actions">
                {dirty ? (
                  <button
                    onClick={() => {
                      E(null)
                      fail('')
                    }}
                    disabled={busy}
                  >
                    Cancel
                  </button>
                ) : active.notes.length > 0 ? (
                  <button onClick={mark} disabled={busy}>
                    {selected ? <RotateCcw size={15} /> : <Check size={16} />}
                    {selected ? 'Reopen flag' : 'Mark reviewed'}
                  </button>
                ) : (
                  <span className="clear">
                    <Check size={16} />
                    No flags
                  </span>
                )}
                <button className="primary" onClick={saveCue} disabled={!dirty || busy}>
                  {active.gap ? 'Add cue' : 'Save edit'}
                </button>
              </div>
            </section>
          </div>
          <div className="right">
            <Queue
              list={list}
              done={done}
              active={active}
              choose={(r) => choose(r, true)}
              quantity={pending}
              filter={filter}
              setFilter={F}
            />
            <div className="status">
              <span>
                <i />
                {data.target.length} cues {data.source.length ? '· Reference loaded' : ''}
              </span>
              <span>
                {pending} to review{count - pending ? ' · ' + (count - pending) + ' reviewed' : ''}
              </span>
            </div>
          </div>
        </div>
        {footer}
      </main>
      {modal && (
        <Dialog
          title={menu[modal]}
          close={() => {
            show('')
            fail('')
          }}
          busy={busy}
          error={error}
        >
          {modal === 'tap' && (
            <Tap
              media={media}
              target={data.target}
              busy={busy}
              apply={(target) => run(() => recalc(target, options, 't0', 'New timing saved', true))}
            />
          )}
          {modal === 'help' && <Help />}
          {modal === 'open' && (
            <Open run={run} open={open} example={example} changed={changed} busy={busy} />
          )}
          {modal === 'export' && (
            <Export
              download={download}
              quantity={pending}
              busy={busy}
              animation={!media && !sample}
              progress={progress}
            />
          )}
          {modal === 'settings' && (
            <Settings
              opts={options}
              busy={busy}
              apply={(o) => run(() => recalc(data.target, o, key, 'Checks updated', true))}
            />
          )}
          {modal === 'shift' && (
            <Shift
              report={report}
              busy={busy}
              apply={(ms) =>
                run(() =>
                  recalc(
                    data.target.map((r) => ({ ...r, start: r.start + ms, end: r.end + ms })),
                    options,
                    key,
                    'Timing shifted',
                    true,
                  ),
                )
              }
            />
          )}
        </Dialog>
      )}
      {message && !modal && (
        <div className="toast" role="status">
          {message}
        </div>
      )}
    </>
  )
}
createRoot(document.getElementById('root')).render(<App />)
