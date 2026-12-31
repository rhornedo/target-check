import { useRef, useState, useEffect } from 'react'
import { Play, ArrowRight, FileVideo, Upload, Check, Timer, RotateCcw } from 'lucide-react'
import { Crossing } from './scene.jsx'
import { stamp } from './review.mjs'
const story =
  'The last boat was about to leave.\nEveryone rushed to the gate, except Dad.\nHe wanted one more photo.\nNow that I have a daughter, I get it.'
export function Create({ start, busy, open, example, error }) {
  const [text, T] = useState(''),
    [seconds, S] = useState(''),
    [clip, C] = useState(null),
    [over, H] = useState(false)
  const [clock, set] = useState(0)
  useEffect(() => {
    if (matchMedia('(prefers-reduced-motion: reduce)').matches) return
    const id = setInterval(() => set((v) => (v + 70) % 44000), 70)
    return () => clearInterval(id)
  }, [])
  function accept(f) {
    if (f) {
      C(f)
      S('')
    }
  }
  return (
    <main className="wrap home">
      <section className="intro">
        <h1>
          Turn your words
          <br />
          into <em>subtitles.</em>
        </h1>
        <p>
          Paste a script. Download timed subtitles for a video or share your words as an animated
          GIF.
        </p>
        <form
          className="compose"
          onSubmit={(e) => {
            e.preventDefault()
            start(text, seconds, clip)
          }}
        >
          <div className="spread">
            <label htmlFor="script">Your text</label>
            <button
              type="button"
              className="link"
              onClick={() => {
                if (!text || confirm('Replace your text with the example?')) T(story)
              }}
            >
              Use sample text
            </button>
          </div>
          <textarea
            required
            id="script"
            value={text}
            onChange={(e) => T(e.target.value)}
            placeholder="Type or paste what you’re going to say…"
            rows="5"
          />
          <div className="settings">
            <label>
              Video length <small>optional</small>
              <div className="seconds">
                <input
                  aria-label="Video length in seconds"
                  type="number"
                  step=".001"
                  min=".001"
                  max="359999.999"
                  placeholder={clip ? 'From video' : 'Auto'}
                  value={seconds}
                  onChange={(e) => S(e.target.value)}
                />
                <span>sec</span>
              </div>
            </label>
            <span>or</span>
            {clip ? (
              <button
                type="button"
                className="clipBtn"
                title="Remove video"
                onClick={() => C(null)}
              >
                <span>{clip.name}</span> ×
              </button>
            ) : (
              <label
                className={'clipBtn ' + (over ? 'over' : '')}
                onDrop={(e) => {
                  e.preventDefault()
                  H(false)
                  accept(e.dataTransfer.files[0])
                }}
                onDragOver={(e) => {
                  e.preventDefault()
                  H(true)
                }}
                onDragLeave={() => H(false)}
              >
                <FileVideo size={18} />
                Add video
                <input
                  aria-label="Add video"
                  type="file"
                  accept="video/*"
                  onChange={(e) => accept(e.target.files[0])}
                />
              </label>
            )}
          </div>
          <button type="submit" className="primary make" disabled={busy}>
            {busy ? 'Making captions…' : 'Make captions'}
            <ArrowRight size={19} />
          </button>
          {error && (
            <p role="alert" className="error">
              {error}
            </p>
          )}
          <p className="hint">
            Timing starts as an estimate. Tap along to match your speech. Video is optional and
            audio isn’t transcribed.
          </p>
        </form>
      </section>
      <section className="example">
        <button
          className="poster"
          onClick={example}
          disabled={busy}
          aria-label="Try the subtitle review demo"
        >
          <Crossing time={clock} />
          <span className="previewTag">Try the demo · 00:44</span>
          <span className="round">
            <Play size={24} fill="currentColor" />
          </span>
          <span className="caption">
            <span>
              We had 15 minutes
              <br />
              to catch the last ferry.
            </span>
          </span>
        </button>
        <div className="after">
          <h2>Already have subtitles?</h2>
          <p>
            Fix lines that flash by too fast. Add a translation to catch missing captions and
            numbers that changed.
          </p>
          <button className="plain" onClick={open}>
            <Upload size={16} />
            Check existing subtitles
          </button>
          <button className="link" onClick={example}>
            Try the demo <ArrowRight size={16} />
          </button>
        </div>
      </section>
    </main>
  )
}
export async function clipLength(file) {
  const url = URL.createObjectURL(file)
  const v = document.createElement('video')
  try {
    return await new Promise((resolve, reject) => {
      const fail = () =>
        reject(
          Error('Can’t read the video length. Try a different video or enter a length in seconds.'),
        )
      const id = setTimeout(fail, 10000)
      v.onerror = () => {
        clearTimeout(id)
        fail()
      }
      v.onloadedmetadata = () => {
        clearTimeout(id)
        Number.isFinite(v.duration) && v.duration > 0
          ? resolve(Math.round(v.duration * 1000))
          : fail()
      }
      v.preload = 'metadata'
      v.src = url
    })
  } finally {
    URL.revokeObjectURL(url)
  }
}

export function Tap({ media, target, apply, busy }) {
  const video = useRef(),
    begin = useRef(0),
    action = useRef()
  const [at, A] = useState([]),
    [current, M] = useState(0),
    [err, E] = useState('')
  const idx = at.length - 1,
    finished = idx === target.length
  const now = () =>
    media
      ? Math.round(video.current.currentTime * 1000)
      : Math.round(performance.now() - begin.current)
  useEffect(() => {
    if ((!media && !at.length) || finished) return
    const id = setInterval(() => M(now()), 50)
    return () => clearInterval(id)
  }, [at.length, media])
  useEffect(() => {
    const key = (e) => {
      if (e.code === 'Space' && !e.repeat && e.target.tagName !== 'VIDEO') {
        e.preventDefault()
        action.current?.click()
      }
    }
    window.addEventListener('keydown', key)
    return () => window.removeEventListener('keydown', key)
  })
  function tap() {
    E('')
    if (!at.length && !media) begin.current = performance.now()
    const ms = now()
    if (at.length && ms - at.at(-1) < 100) {
      E('Wait until the next line starts, or move the video ahead.')
      return
    }
    if (media && idx === target.length - 1) video.current.pause()
    A([...at, ms])
    M(ms)
  }
  function reset() {
    A([])
    M(0)
    E('')
    if (media) {
      video.current.pause()
      video.current.currentTime = 0
    }
  }
  return (
    <div className="tap">
      <p>
        {media
          ? 'Play the video, then tap when the first line begins. You can pause or scrub to find the right moment.'
          : 'Start timing as you read the first line aloud. Tap or press Space each time you reach the next caption.'}
      </p>
      {media && <video src={media} controls playsInline ref={video} />}
      <div className="reading">
        <div className="spread">
          <span>
            Caption {Math.min(target.length, Math.max(1, idx + 1))} / {target.length}
          </span>
          <span className="mono">{stamp(current, true)}</span>
        </div>
        <p>{target[Math.min(target.length - 1, Math.max(0, idx))].text}</p>
        {target[Math.max(0, idx) + 1] && <small>Next · {target[Math.max(0, idx) + 1].text}</small>}
      </div>
      {err && (
        <p role="alert" className="error">
          {err}
        </p>
      )}
      {finished ? (
        <button
          className="primary make"
          disabled={busy}
          onClick={() => apply(target.map((c, i) => ({ ...c, start: at[i], end: at[i + 1] })))}
        >
          <Check size={17} />
          Use these timings
        </button>
      ) : (
        <button ref={action} className="primary make" onClick={tap}>
          <Timer size={18} />
          {idx < 0
            ? 'Start first caption'
            : idx === target.length - 1
              ? 'End last caption'
              : 'Next caption'}
        </button>
      )}
      <button className="link" onClick={reset}>
        <RotateCcw size={14} />
        Start over
      </button>
      <p className="hint">
        This resets review decisions and gives each caption a continuous time slot. Check the new
        timings before you export.
      </p>
    </div>
  )
}
