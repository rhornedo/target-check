import { build } from 'esbuild'
import { execFileSync } from 'node:child_process'
import { gzipSync } from 'node:zlib'
import { readFileSync, writeFileSync, mkdirSync, copyFileSync } from 'node:fs'
import { createHash } from 'node:crypto'
const text = (file) => readFileSync(file, 'utf8')
mkdirSync('build', { recursive: true })
const root = execFileSync('go', ['env', 'GOROOT'], { encoding: 'utf8' }).trim()
execFileSync(
  'go',
  [
    'build',
    '-trimpath',
    '-buildvcs=false',
    '-ldflags=-s -w',
    '-o',
    'build/engine.wasm',
    './cmd/browser',
  ],
  { env: { ...process.env, GOOS: 'js', GOARCH: 'wasm' }, stdio: 'inherit' },
)
const module = gzipSync(readFileSync('build/engine.wasm'), { level: 9 }).toString('base64')
const runtime = text(root + '/lib/wasm/wasm_exec.js')
const worker =
  runtime + '\nconst compiled=' + JSON.stringify(module) + ';\n' + text('web/worker.js')
writeFileSync('docs/engine.js', 'globalThis.captionWorker=' + JSON.stringify(worker) + ';\n')
const demo = {
  sourceRaw: text('examples/crossing.en.srt'),
  targetRaw: text('examples/crossing.es.srt'),
}
await build({
  entryPoints: ['web/main.jsx'],
  bundle: true,
  minify: true,
  format: 'iife',
  jsx: 'automatic',
  target: 'es2022',
  outfile: 'docs/studio.js',
  define: { 'process.env.NODE_ENV': '"production"', DEMO: JSON.stringify(demo) },
  legalComments: 'inline',
})
copyFileSync(
  'node_modules/@fontsource-variable/dm-sans/files/dm-sans-latin-wght-normal.woff2',
  'docs/sans.woff2',
)
copyFileSync(
  'node_modules/@fontsource/ibm-plex-mono/files/ibm-plex-mono-latin-500-normal.woff2',
  'docs/mono.woff2',
)
const notices = [
  ['Go', root + '/LICENSE'],
  ['gifenc', 'node_modules/gifenc/LICENSE.md'],
  ['scheduler', 'node_modules/.pnpm/node_modules/scheduler/LICENSE'],
  ...[
    '@fontsource-variable/dm-sans',
    '@fontsource/ibm-plex-mono',
    'react',
    'react-dom',
    'lucide-react',
  ].map((name) => [name, 'node_modules/' + name + '/LICENSE']),
]
writeFileSync(
  'docs/licenses.txt',
  notices
    .map(
      ([name, file]) =>
        name +
        '\n' +
        text(file)
          .trim()
          .replace(/[ \t]+$/gm, ''),
    )
    .join('\n\n') + '\n',
)
copyFileSync('web/studio.css', 'docs/studio.css')
copyFileSync('web/ferry.svg', 'docs/ferry.svg')
copyFileSync('web/mark.svg', 'docs/mark.svg')
let page = text('web/index.html')
for (const file of ['engine.js', 'studio.js', 'studio.css', 'mark.svg']) {
  const id = createHash('sha256')
    .update(readFileSync('docs/' + file))
    .digest('hex')
    .slice(0, 12)
  page = page.replaceAll('"' + file + '"', '"' + file + '?v=' + id + '"')
}
writeFileSync('docs/index.html', page)
