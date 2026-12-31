// The boat follows playback time, including seeks and pauses.
export function Crossing({ time }) {
  const t = time / 1000
  const x = 160 + 365 * Math.min(t / 44, 1)
  return (
    <svg className="boat" aria-hidden="true" viewBox="0 0 960 540">
      <g transform={'translate(' + x + ' ' + (327 + 1.9 * Math.sin(t * 1.9)) + ')'}>
        <path d="M-141 21L297 8l-81 15-42 7-269 1 67-6Z" fill="#91d9c9" />
        <path d="M14 12L323 14l-38 11H28Z" fill="#09374b" />
        <path d="M15-29h316l-18 26-45 22H48L25 5Z" fill="#122a41" />
        <path d="M0-31h338l-6 9H12Zm28 28h291l-9 9H35Z" fill="#ef4b33" />
        <path fill="#fff0c6" d="M26-73h261l10 43H26zm34-41h177l31 41H44z" />
        <path d="M40-78h241v8H23v-8Zm13-42h190v8H53Z" fill="#c94831" />
        <path d="M95-120v-34h24v34zm59 0v-54h5v54zm-11-31v-5h28v5z" fill="#183145" />
        <path d="M90-154h34v9H90Zm64-20-35 9 35 6Z" fill="#f55332" />
        <path d="M211-119v-17h8v17Z" fill="#15324a" />
        <g fill="#23455b">
          {Array.from({ length: 12 }, (_, i) => (
            <rect key={i} x={35 + 21 * i} y="-63" width="15" height="20" rx="2" />
          ))}
          {Array.from({ length: 7 }, (_, i) => (
            <rect key={i} x={71 + 24 * i} y="-105" width="17" height="19" rx="2" />
          ))}
        </g>
        <path d="M222-104h13l14 18h-27Z" fill="#164255" />
        <path
          d="M3-33v-15h22m274 16v-17h32v16m-17-1v-15"
          stroke="#163047"
          strokeWidth="3"
          fill="none"
        />
        {[62, 254].map((n) => (
          <circle key={n} cx={n} cy="-24" r="11" fill="none" stroke="#e86537" strokeWidth="6" />
        ))}
        <g fill="#ffecc7">
          {Array.from({ length: 9 }, (_, i) => (
            <path
              key={i}
              transform={'translate(' + -((t * 61 + i * 44) % 220) + ' ' + (12 + (i % 4) * 6) + ')'}
              d="M0 1q14-3 51 0L16 3Z"
              opacity={0.3 + (i % 3) * 0.27}
            />
          ))}
        </g>
      </g>
    </svg>
  )
}
