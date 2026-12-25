import { spawn, type ChildProcess } from 'node:child_process'
import { once } from 'node:events'
import { copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { createServer, request, type IncomingHttpHeaders, type Server } from 'node:http'
import type { AddressInfo } from 'node:net'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { readSiteRules } from './webTf.ts'

// Runs the real site server from a copy of the folders it reads, with a small
// dist of its own. So this needs no build, and can't touch the real one. The
// API is a fake that records what reaches it.
const WEB = resolve(import.meta.dirname, '..')
const WEB_TF = resolve(WEB, '../../infrastructure/production/web.tf')
const ORIGIN_SECRET = 'the secret of this run'

const { securityHeaders } = readSiteRules(readFileSync(WEB_TF, 'utf8'))
// As Node gives the headers of a reply.
const expectedHeaders = Object.fromEntries(
  Object.entries(securityHeaders).map(([name, value]) => [name.toLowerCase(), value]),
)

type Received = { method?: string; url?: string; headers: IncomingHttpHeaders; body: string }
type Reply = { status?: number; headers: IncomingHttpHeaders; body: string }

let root: string
let api: Server
let site: ChildProcess
let sitePort: number
let received: Received[] = []

beforeAll(async () => {
  root = copyOfTheSite()
  writeFileSync(join(root, 'apps/web/dist/index.html'), '<h1>The app</h1>')
  writeFileSync(join(root, 'apps/web/dist/assets/app.js'), 'run()')
  // Next to dist, where nothing may be served from.
  writeFileSync(join(root, 'apps/web/secret.js'), 'outside')

  api = createServer(async (req, res) => {
    let body = ''
    for await (const chunk of req) body += chunk
    received.push({ method: req.method, url: req.url, headers: req.headers, body })
    // A weaker header than ours, and a status that must reach the browser.
    res.writeHead(422, { 'Content-Type': 'application/json', 'X-Frame-Options': 'SAMEORIGIN', 'X-From-Api': 'yes' })
    res.end('{"data":null}')
  })
  const apiPort = await listen(api)

  sitePort = await freePort()
  site = startSite(root, sitePort, apiPort)
  await ready(site)
})

afterAll(async () => {
  await stop(site)
  api?.close()
  if (root) rmSync(root, { recursive: true, force: true })
})

beforeEach(() => {
  received = []
})

// covers: AC-4
describe('files', () => {
  it('serves a built file with its type', async () => {
    expect(await send('GET', '/assets/app.js')).toMatchObject({
      status: 200,
      headers: { 'content-type': 'text/javascript' },
      body: 'run()',
    })
  })

  it('serves the app at a page address, whatever the query string', async () => {
    expect(await send('GET', '/study?from=a.b')).toMatchObject({
      status: 200,
      headers: { 'content-type': 'text/html' },
      body: '<h1>The app</h1>',
    })
  })

  it('answers HEAD without the file', async () => {
    expect(await send('HEAD', '/assets/app.js')).toMatchObject({
      status: 200,
      headers: { 'content-length': '5' },
      body: '',
    })
  })

  it.each([
    ['a missing file', 'GET', '/assets/missing.js'],
    ['a file outside dist', 'GET', '/../secret.js'],
    ['a file outside dist, encoded', 'GET', '/%2e%2e/secret.js'],
    ['a name in other letters', 'GET', '/assets/APP.js'],
    ['another method', 'POST', '/assets/app.js'],
    ['an address that only starts with /query', 'POST', '/query/'],
  ])('refuses %s, and never answers with the app', async (_, method, path) => {
    expect(await send(method, path)).toMatchObject({ status: 403, body: '' })
    expect(received).toEqual([])
  })
})

// covers: AC-3
describe('security headers', () => {
  it.each([
    ['a page', 'GET', '/study'],
    ['a file', 'GET', '/assets/app.js'],
    ['a missing file', 'GET', '/assets/missing.js'],
    ['another method', 'DELETE', '/'],
    // The fake API sends an X-Frame-Options of its own.
    ['a reply of the API', 'POST', '/query'],
  ])('come with %s', async (_, method, path) => {
    const { headers } = await send(method, path)
    expect(headers).toMatchObject(expectedHeaders)
  })
})

// covers: AC-5
describe('/query', () => {
  it('forwards the request with the origin secret and the visitor address', async () => {
    const body = '{"query":"{ health }"}'
    await send('POST', '/query?a=1', { authorization: 'Bearer abc', 'content-type': 'application/json' }, body)

    expect(received).toHaveLength(1)
    expect(received[0]).toMatchObject({
      method: 'POST',
      url: '/query?a=1',
      headers: {
        authorization: 'Bearer abc',
        'content-type': 'application/json',
        'x-origin-secret': ORIGIN_SECRET,
        'x-viewer-ip': '127.0.0.1',
      },
      body,
    })
  })

  // Otherwise a visitor could pass as CloudFront, or choose the address that
  // login attempts are counted under.
  it('replaces the secret and the address that the visitor sent', async () => {
    await send('POST', '/query', { 'x-origin-secret': 'made up', 'x-viewer-ip': '203.0.113.9' })

    expect(received[0].headers).toMatchObject({ 'x-origin-secret': ORIGIN_SECRET, 'x-viewer-ip': '127.0.0.1' })
  })

  it('does not forward the Host of the site', async () => {
    await send('POST', '/query', { host: 'tora.example' })

    const { port } = api.address() as AddressInfo
    expect(received[0].headers.host).toBe(`127.0.0.1:${port}`)
  })

  it('passes the reply of the API through', async () => {
    expect(await send('POST', '/query')).toMatchObject({
      status: 422,
      headers: { 'content-type': 'application/json', 'x-from-api': 'yes' },
      body: '{"data":null}',
    })
  })

  it('never shows the origin secret to the browser', async () => {
    const replies = [await send('POST', '/query'), await send('GET', '/study'), await send('GET', '/missing.js')]
    expect(JSON.stringify(replies)).not.toContain(ORIGIN_SECRET)
  })

  it('answers 502 with the security headers when the API is down', async () => {
    const port = await freePort()
    // Nothing listens on the second port.
    const alone = startSite(root, port, await freePort())
    try {
      await ready(alone)
      const reply = await send('POST', '/query', {}, '', port)
      expect(reply.status).toBe(502)
      expect(reply.headers).toMatchObject(expectedHeaders)
    } finally {
      await stop(alone)
    }
  })
})

// A server that starts anyway would answer 403, which Playwright takes as ready.
describe('starting', () => {
  // covers: AC-9
  it('stops when the app was not built', async () => {
    const empty = copyOfTheSite()
    try {
      const { code, output } = await exit(startSite(empty, await freePort(), 1))
      expect(code).not.toBe(0)
      expect(output).toContain('dist/index.html is missing. Run pnpm build first')
    } finally {
      rmSync(empty, { recursive: true, force: true })
    }
  })

  // covers: AC-3
  it('stops when web.tf has a header setting it does not understand', async () => {
    const changed = copyOfTheSite()
    try {
      writeFileSync(join(changed, 'apps/web/dist/index.html'), '')
      const webTf = readFileSync(WEB_TF, 'utf8')
      // Whatever its value is, so production can change it without a change here.
      const frameOption = /frame_option\s*=.*/
      expect(webTf).toMatch(frameOption)
      writeFileSync(
        join(changed, 'infrastructure/production/web.tf'),
        webTf.replace(frameOption, 'frame_option = var.x'),
      )

      const { code, output } = await exit(startSite(changed, await freePort(), 1))
      expect(code).not.toBe(0)
      expect(output).toContain('frame_option must be a plain value')
    } finally {
      rmSync(changed, { recursive: true, force: true })
    }
  })
})

// The same folders as in the repository, because site.ts finds web.tf and dist
// from its own place.
function copyOfTheSite(): string {
  const copy = mkdtempSync(join(tmpdir(), 'tora-site-'))
  mkdirSync(join(copy, 'apps/web/e2e'), { recursive: true })
  mkdirSync(join(copy, 'apps/web/dist/assets'), { recursive: true })
  mkdirSync(join(copy, 'infrastructure/production'), { recursive: true })
  for (const file of ['package.json', 'e2e/site.ts', 'e2e/webTf.ts']) {
    copyFileSync(join(WEB, file), join(copy, 'apps/web', file))
  }
  copyFileSync(WEB_TF, join(copy, 'infrastructure/production/web.tf'))
  return copy
}

function startSite(folder: string, port: number, apiPort: number): ChildProcess {
  return spawn(process.execPath, ['e2e/site.ts'], {
    cwd: join(folder, 'apps/web'),
    env: {
      ...process.env,
      SITE_PORT: String(port),
      API_URL: `http://127.0.0.1:${apiPort}`,
      ORIGIN_SECRET,
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  })
}

function ready(server: ChildProcess): Promise<void> {
  return new Promise((done, fail) => {
    let output = ''
    server.stderr!.on('data', (text) => (output += text))
    server.stdout!.on('data', (text) => {
      if (String(text).includes('Serving dist on')) done()
    })
    server.on('exit', () => fail(new Error(`The site server stopped: ${output}`)))
  })
}

async function exit(server: ChildProcess): Promise<{ code: number | null; output: string }> {
  let output = ''
  server.stderr!.on('data', (text) => (output += text))
  // 'close' comes after all of the output, 'exit' may not.
  const [code] = (await once(server, 'close')) as [number | null]
  return { code, output }
}

async function stop(server?: ChildProcess) {
  if (!server || server.exitCode !== null) return
  const closed = once(server, 'close')
  server.kill()
  await closed
}

async function listen(server: Server): Promise<number> {
  server.listen(0, '127.0.0.1')
  await once(server, 'listening')
  return (server.address() as AddressInfo).port
}

async function freePort(): Promise<number> {
  const server = createServer()
  const port = await listen(server)
  server.close()
  await once(server, 'close')
  return port
}

// Not fetch: it would tidy up `/../` and refuse to send another Host.
function send(
  method: string,
  path: string,
  headers: Record<string, string> = {},
  body = '',
  port = sitePort,
): Promise<Reply> {
  return new Promise((done, fail) => {
    const req = request({ host: '127.0.0.1', port, method, path, headers, agent: false }, async (res) => {
      let text = ''
      for await (const chunk of res) text += chunk
      done({ status: res.statusCode, headers: res.headers, body: text })
    })
    req.on('error', fail)
    req.end(body)
  })
}
