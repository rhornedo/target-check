const tasks = new Map()
let worker,
  serial = 0
function start() {
  const blob = new Blob([globalThis.captionWorker], { type: 'text/javascript' })
  const url = URL.createObjectURL(blob)
  worker = new Worker(url)
  URL.revokeObjectURL(url)
  worker.onmessage = ({ data: { id, reply, fatal } }) => {
    if (fatal) return stop()
    const task = tasks.get(id)
    if (!task) return
    tasks.delete(id)
    if (reply.error) task.reject(new Error(reply.error))
    else task.resolve(reply)
  }
  worker.onerror = stop
}
function stop() {
  worker?.terminate()
  worker = null
  for (const [, task] of tasks)
    task.reject(new Error('Could not run the local engine. Try reloading in a current browser.'))
  tasks.clear()
}
export function ask(q) {
  return new Promise((resolve, reject) => {
    if (!worker) start()
    const id = ++serial
    tasks.set(id, { resolve, reject })
    worker.postMessage({ id, q })
  })
}
