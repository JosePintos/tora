// Gives the browser test a new database, with only the sample dictionary, and a
// fresh build of the API.
//
// Playwright starts its servers before any setup code of its own, so this runs
// first, in the `e2e` script.
import { spawnSync } from 'node:child_process'
import { mkdirSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const API = fileURLToPath(new URL('../../api', import.meta.url))

go('run', './cmd/browserdb')

// Not `go run` for the server: stopping that on Windows can leave it running.
mkdirSync(`${API}/tmp`, { recursive: true })
go('build', '-o', process.platform === 'win32' ? 'tmp/browser-api.exe' : 'tmp/browser-api', './cmd/server')

function go(...args: string[]) {
  const { status, error } = spawnSync('go', args, { cwd: API, stdio: 'inherit' })
  if (error) console.error(`Can't run Go: ${error.message}`)
  if (status !== 0) process.exit(1)
}
