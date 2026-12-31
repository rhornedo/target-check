// Pack the small engine with its runtime so a local copy also works on file://.
async function boot() {
  const bytes = Uint8Array.from(atob(compiled), (x) => x.charCodeAt(0))
  const stream = new Blob([bytes]).stream().pipeThrough(new DecompressionStream('gzip'))
  const go = new Go()
  const { instance } = await WebAssembly.instantiate(
    await new Response(stream).arrayBuffer(),
    go.importObject,
  )
  go.run(instance).catch((error) => postMessage({ fatal: error.message }))
  if (typeof globalThis.checkCaptions !== 'function') throw new Error('Engine failed to start.')
}
const ready = boot().then(
  () => true,
  () => false,
)
onmessage = async ({ data: { id, q } }) => {
  try {
    if (!(await ready))
      throw new Error(
        'The review engine needs WebAssembly and gzip support. Please use a current browser.',
      )
    const reply = JSON.parse(globalThis.checkCaptions(JSON.stringify(q)))
    postMessage({ id, reply })
  } catch (e) {
    postMessage({ id, reply: { error: e.message } })
  }
}
