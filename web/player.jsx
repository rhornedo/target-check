import { draw } from './card.mjs'
import { forwardRef, useRef, useState, useImperativeHandle, useEffect } from 'react'
import { Play, Pause, SkipBack, SkipForward, Volume2, VolumeX, Repeat2 } from 'lucide-react'
import { Crossing } from './scene.jsx'
import { stamp, strip } from './review.mjs'
export const Player = forwardRef(function Player(
  { sample, media, rows, active, duration, choose, connect, done, theme },
  ref,
) {
  const [ms, set] = useState(0),
    [playing, play] = useState(false),
    [muted, mute] = useState(false),
    [length, setLength] = useState(0),
    [failure, fail] = useState('')
  const video = useRef(),
    loop = useRef(null)
  const total = length || duration
  function seek(t) {
    const v = Math.min(Math.max(t, 0), total)
    if (video.current) video.current.currentTime = v / 1000
    set(v)
  }
  function pause() {
    video.current?.pause()
    play(false)
    loop.current = null
  }
  function start() {
    if (video.current)
      video.current.play().catch(() => {
        fail('This video could not play. Try another file or remove the video.')
        pause()
      })
    else play(true)
  }
  function toggle() {
    if (playing) return pause()
    if (ms >= total) seek(0)
    start()
  }
  function replay() {
    if (!active) return
    loop.current = Math.min(total, active.end)
    seek(active.start)
    start()
  }
  useImperativeHandle(ref, () => ({ toggle, pause, seek, replay }))
  useEffect(() => {
    if (!playing) return
    let handle,
      last = performance.now()
    const tick = (now) => {
      if (now - last > 33) {
        if (video.current) set(Math.round(video.current.currentTime * 1000))
        else set((t) => Math.min(total, t + Math.round(now - last)))
        last = now
      }
      handle = requestAnimationFrame(tick)
    }
    handle = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(handle)
  }, [playing, total])
  useEffect(() => {
    if (playing && ms >= (loop.current ?? total)) {
      const stop = loop.current
      pause()
      if (stop) seek(Math.max(0, stop - 1))
    }
  }, [ms, playing, total])
  const cue = rows
    .filter((r) => !r.gap && r.start <= ms && ms < r.end)
    .map((r) => strip(r.text))
    .join('\n')
  const card = useRef()
  useEffect(() => {
    if (card.current) draw(card.current.getContext('2d'), cue, ms, theme)
  }, [cue, ms, theme])
  const at = (i) => choose(rows[Math.max(0, Math.min(rows.length - 1, rows.indexOf(active) + i))])
  const bins = Array(180).fill(0)
  for (const r of rows) {
    const i = Math.max(0, Math.min(179, Math.floor((r.start / total) * 180)))
    bins[i] = Math.max(bins[i], r.notes.length && !done.has(r.id) ? 2 : 1)
  }
  return (
    <div className="player">
      <div className={'screen ' + (sample ? 'sample' : '')}>
        {sample ? (
          <Crossing time={ms} />
        ) : media ? (
          <video
            ref={video}
            src={media}
            muted={muted}
            playsInline
            onLoadedMetadata={(e) => {
              const seconds = e.currentTarget.duration
              if (Number.isFinite(seconds)) setLength(Math.round(1000 * seconds))
            }}
            onError={() => fail('Unsupported video. Try another format.')}
            onPlay={() => play(true)}
            onPause={() => play(false)}
            onEnded={pause}
          />
        ) : (
          <canvas
            className="motion"
            ref={card}
            width="640"
            height="360"
            aria-label={cue || 'Animation preview'}
          />
        )}
        {sample && <span className="previewTag">Sample film · silent</span>}
        {media && (
          <button className="swap" onClick={connect}>
            Change video
          </button>
        )}
        {cue && (sample || media) && (
          <div className="caption">
            <span>{cue}</span>
          </div>
        )}
      </div>
      <div className="transport">
        <div className="scrub" style={{ '--progress': Math.min(100, (ms * 100) / total) + '%' }}>
          <div className="ticks">
            {bins.map((n, i) => (
              <i key={i} className={'tick t' + n} />
            ))}
          </div>
          <input
            aria-label="Playback position"
            type="range"
            min="0"
            max={total}
            step="1"
            value={Math.min(ms, total)}
            onChange={(e) => {
              loop.current = null
              seek(+e.target.value)
            }}
          />
        </div>
        <div className="bar">
          <button
            title="Previous cue"
            aria-label="Previous cue"
            onClick={() => at(-1)}
            disabled={active === rows[0]}
          >
            <SkipBack size={16} />
          </button>
          <button aria-label={playing ? 'Pause' : 'Play'} className="play" onClick={toggle}>
            {playing ? (
              <Pause size={16} fill="currentColor" />
            ) : (
              <Play size={16} fill="currentColor" />
            )}
          </button>
          <button
            title="Next cue"
            aria-label="Next cue"
            onClick={() => at(1)}
            disabled={active === rows.at(-1)}
          >
            <SkipForward size={16} />
          </button>
          <span className="time">
            {stamp(ms)} <span>/ {stamp(total)}</span>
          </span>
          {media && (
            <button title={muted ? 'Unmute video' : 'Mute video'} onClick={() => mute(!muted)}>
              {muted ? <VolumeX size={17} /> : <Volume2 size={17} />}
            </button>
          )}
          <button
            className="replay"
            onClick={replay}
            disabled={active.start >= total}
            title="Play the selected cue"
          >
            <Repeat2 size={17} />
            Play cue
          </button>
        </div>
        {failure && <p role="alert">{failure}</p>}
        {length > 0 && duration > length && <small>The last cue ends after the video.</small>}
      </div>
    </div>
  )
})
