import { useEffect, useState, useRef } from 'react'
import { X, UploadCloud, Download, Clapperboard, Check, ArrowUpRight } from 'lucide-react'
import { readTrack, languages } from './review.mjs'
export function Dialog({ title, children, close, busy, error }) {
  const ref = useRef()
  useEffect(() => {
    ref.current.showModal()
  }, [])
  return (
    <dialog
      ref={ref}
      aria-label={title}
      onCancel={(e) => {
        e.preventDefault()
        if (!busy) close()
      }}
    >
      <div className="modalTop">
        <h2>{title}</h2>
        <button className="icon" aria-label="Close" onClick={close} disabled={busy}>
          <X size={20} />
        </button>
      </div>
      {children}
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
    </dialog>
  )
}
function Track({ name, value, set, optional = false, video = false }) {
  const [over, hover] = useState(false)
  const [manual, paste] = useState(false)
  const label = video ? 'Video' : name
  return (
    <div className="track">
      <div className="spread">
        <b>
          {label} {optional && <small>Optional</small>}
        </b>
        {!video && (
          <button
            className="link"
            onClick={() => {
              set(null)
              paste(!manual)
            }}
          >
            {manual ? 'Use file' : 'Paste text'}
          </button>
        )}
      </div>
      {manual ? (
        <textarea
          aria-label={label + ' text'}
          placeholder="Paste SRT or WebVTT here"
          value={value?.text ?? ''}
          onChange={(e) => set(e.target.value ? { text: e.target.value } : null)}
        />
      ) : (
        <label
          className={'drop ' + (over ? 'over' : '')}
          onDragOver={(e) => {
            e.preventDefault()
            hover(true)
          }}
          onDragLeave={() => hover(false)}
          onDrop={(e) => {
            e.preventDefault()
            hover(false)
            set(e.dataTransfer.files[0])
          }}
        >
          {value ? (
            <Check size={17} />
          ) : video ? (
            <Clapperboard size={17} />
          ) : (
            <UploadCloud size={18} />
          )}
          <span>
            {value?.name || (video ? 'Choose a local video' : 'Drop or choose a .srt or .vtt file')}
          </span>
          <input
            type="file"
            aria-label={label}
            accept={video ? 'video/*' : '.srt,.vtt,text/vtt'}
            onChange={(e) => {
              if (e.target.files.length) set(e.target.files[0])
              e.target.value = ''
            }}
          />
        </label>
      )}
      {value && optional && (
        <button className="link" onClick={() => set(null)}>
          Remove
        </button>
      )}
    </div>
  )
}
function Language({ value, change }) {
  return (
    <label>
      Expected subtitle language
      <select value={value} onChange={(e) => change(e.target.value)}>
        <option value="">Skip language check</option>
        {Object.keys(languages).map((code) => (
          <option key={code} value={code}>
            {languages[code]}
          </option>
        ))}
      </select>
    </label>
  )
}
export function Open({ run, open, busy, changed, example }) {
  const [a, A] = useState(null),
    [b, B] = useState(null),
    [video, V] = useState(null),
    [lang, L] = useState('')
  async function raw(f) {
    return f?.text && typeof f.text === 'string' ? f.text : readTrack(f)
  }
  function load() {
    run(async () => {
      if (!a) throw Error('Choose a subtitle file or paste subtitle text first.')
      const targetRaw = await raw(a),
        sourceRaw = await raw(b)
      if (!targetRaw.trim() || (b && !sourceRaw.trim()))
        throw Error('Choose a file with at least one caption.')
      await open({ targetRaw, sourceRaw }, a.name || 'Pasted subtitles', lang, video)
    })
  }
  return (
    <>
      <p>
        Start with the subtitles you want to edit. Add a second track from the same recording to
        compare a translation.
      </p>
      <Track name="Subtitles to edit" value={a} set={A} />
      <Track name="Reference subtitles" value={b} set={B} optional />
      <Track video value={video} set={V} optional />
      <Language value={lang} change={L} />
      <p className="hint">
        Plain UTF-8 SRT or WebVTT · 2 MiB and 5,000 cues per track. No positioning, notes or custom
        styles. Everything stays on this device.
      </p>
      {changed && (
        <p className="warning">
          Opening another project replaces your work. Export any changes you want to keep first.
        </p>
      )}
      <div className="spread">
        <button className="link" disabled={busy} onClick={example}>
          Load sample film
        </button>
        <button className="primary" onClick={load} disabled={busy}>
          {busy ? 'Checking…' : 'Review subtitles'}
        </button>
      </div>
    </>
  )
}
export function Settings({ opts, apply, busy }) {
  const [o, set] = useState(opts)
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        apply(o)
      }}
    >
      <Language value={o.language} change={(language) => set({ ...o, language })} />
      <p className="hint">
        A small character model checks English, Spanish and French. It skips uncertain lines. Use
        this for review, never to certify a translation.
      </p>
      <label>
        Characters per second
        <input
          required
          type="number"
          value={o.cps || ''}
          min="5"
          max="80"
          onChange={(e) => set({ ...o, cps: +e.target.value })}
        />
      </label>
      <label>
        Characters per line
        <input
          required
          type="number"
          min="10"
          max="100"
          value={o.width || ''}
          onChange={(e) => set({ ...o, width: +e.target.value })}
        />
      </label>
      <p>
        These are adjustable reading targets. More than two lines and overlapping cues are always
        flagged. Changing the checks starts a fresh review.
      </p>
      <button className="primary" disabled={busy}>
        Apply checks
      </button>
    </form>
  )
}
export function Shift({ report, apply, busy }) {
  const [value, set] = useState(report.shift ?? 0)
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        apply(Number(value))
      }}
    >
      <p>
        {report.shift
          ? 'The two tracks appear to be offset. A timing comparison suggests moving the edited track by ' +
            report.shift +
            ' ms. Preview the result before exporting.'
          : 'Enter a constant offset for every editable cue. Negative values move subtitles earlier. Your reference stays put.'}
      </p>
      <label>
        Shift in milliseconds
        <input
          required
          type="number"
          min="-359999999"
          max="359999999"
          value={value}
          onChange={(e) => set(e.target.value)}
        />
      </label>
      <p className="hint">
        1,000 ms = 1 second. This starts a fresh review. Use Undo to revert the shift.
      </p>
      <button className="primary" disabled={busy || !+value}>
        Shift all subtitles
      </button>
    </form>
  )
}
export function Export({ download, quantity, busy, animation, progress }) {
  return (
    <>
      <p>
        {quantity
          ? quantity +
            ' item' +
            (quantity === 1 ? ' still needs' : 's still need') +
            ' review. You can export a draft at any time.'
          : 'No open flags. Check the final playback before sharing.'}
      </p>
      {animation && (
        <>
          <button className="download" disabled={busy} onClick={() => download('gif')}>
            <span>
              {progress === null ? 'Animated captions' : 'Drawing frames · ' + progress + '%'}
            </span>
            <b>.gif</b>
            <Download size={17} />
          </button>
          <p className="hint">
            A silent loop with the selected background. Up to 60 seconds and 100 captions.
          </p>
        </>
      )}
      {['srt', 'vtt', 'txt', 'csv'].map((f, i) => (
        <button key={f} className="download" disabled={busy} onClick={() => download(f)}>
          <span>{['SubRip subtitles', 'WebVTT subtitles', 'Plain text', 'Review report'][i]}</span>
          <b>.{f}</b>
          <Download size={17} />
        </button>
      ))}
      <p className="hint">
        Exports include saved edits only. SRT cues are renumbered and WebVTT IDs are removed. The
        CSV lists checks, timing and review decisions. Video stays separate.
      </p>
    </>
  )
}
export function Help() {
  return (
    <div className="guide">
      <h3>Start with ordinary text</h3>
      <p>
        Paste a script and choose a length or let the app estimate it. Use Tap along to set each
        caption change as you read or play your video. Download SRT to import subtitles into a video
        editor, or WebVTT for a web player. These are separate captions. They are not burned into a
        video.
      </p>
      <h3>Try the ferry scene</h3>
      <p>
        The English track says 15 minutes. The Spanish captions say 50. Correct the number, save it,
        then jump to the next flag. This short animation is a fictional example with intentional
        mistakes.
      </p>
      <h3>Use your own tracks</h3>
      <p>
        Open a subtitle file and optionally a reference or a video. Click a cue to seek, edit its
        text or times, and save. Keep a deliberate difference by marking it reviewed. In a missing
        slot you can type a new subtitle using the reference times.
      </p>
      <h3>What the checks can tell you</h3>
      <p>
        Aligned cues share timing, even when one was split into several. Numbers compare written
        digits, allowing comma and point substitutions. Check units, separators, written-out numbers
        and meaning yourself. The language check is optional and limited to English, Spanish and
        French.
      </p>
      <p>
        “Too fast” uses characters per second, including spaces. Line breaks and simple emphasis
        tags are excluded. Player preview uses plain text. Work stays in this tab only. For a
        shareable animation, start from a script without adding a video, choose a background, and
        export a GIF. Export before you leave.
      </p>
      <a href="https://github.com/rhornedo/target-check" target="_blank" rel="noreferrer">
        Read the methods and tests <ArrowUpRight size={14} />
      </a>
    </div>
  )
}
