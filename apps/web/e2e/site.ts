// Serves the built app the way CloudFront does in production, for the browser
// test. The headers and address rules come from web.tf (see webTf.ts).
//
// Playwright starts it with SITE_PORT, API_URL and ORIGIN_SECRET.
import { readdirSync, readFileSync } from 'node:fs'
import { createServer, request as httpRequest, type IncomingMessage, type ServerResponse } from 'node:http'
import { extname, join, relative, sep } from 'node:path'
import { fileURLToPath } from 'node:url'
import { readSiteRules, type ViewerRequestFunction } from './webTf.ts'

const DIST = fileURLToPath(new URL('../dist', import.meta.url))
const WEB_TF = fileURLToPath(new URL('../../../infrastructure/production/web.tf', import.meta.url))

// The browser refuses scripts and styles with a wrong type, because of `nosniff`.
const CONTENT_TYPES: Record<string, string> = {
  '.css': 'text/css',
  '.html': 'text/html',
  '.js': 'text/javascript',
  '.svg': 'image/svg+xml',
  '.woff': 'font/woff',
  '.woff2': 'font/woff2',
}

const port = Number(setting('SITE_PORT'))
const apiUrl = setting('API_URL')
const originSecret = setting('ORIGIN_SECRET')
const rules = readSiteRules(readFileSync(WEB_TF, 'utf8'))
const files = listFiles()

const server = createServer((req, res) => {
  const [uri, query] = splitAddress(req.url ?? '/')
  if (uri === '/query') forward(req, res, uri, query)
  else serveFile(req, res, uri)
})
// Longer than any pause in the test, so the browser never reuses a connection
// at the moment this side closes it.
server.keepAliveTimeout = 120_000
server.listen(port, '127.0.0.1', () => console.log(`Serving dist on http://127.0.0.1:${port}`))

function setting(name: string): string {
  const value = process.env[name]
  if (!value) throw new Error(`${name} must be set. Run the test with: pnpm --filter web e2e`)
  return value
}

// The address of each built file. Looking addresses up here, and not on the
// disk, means nothing outside dist can be served. Names are also case
// sensitive, as in the bucket, on Windows too.
function listFiles(): Map<string, { path: string; contentType: string }> {
  const found = new Map<string, { path: string; contentType: string }>()
  for (const entry of readdirSync(DIST, { recursive: true, withFileTypes: true })) {
    if (!entry.isFile()) continue
    const path = join(entry.parentPath, entry.name)
    const contentType = CONTENT_TYPES[extname(entry.name)]
    if (!contentType) throw new Error(`Add the content type of ${entry.name} to e2e/site.ts`)
    found.set(`/${relative(DIST, path).split(sep).join('/')}`, { path, contentType })
  }
  if (!found.has('/index.html')) throw new Error('dist/index.html is missing. Run pnpm build first')
  return found
}

// CloudFront gives its functions the address without the query string.
function splitAddress(url: string): [uri: string, query: string] {
  const at = url.indexOf('?')
  return at === -1 ? [url, ''] : [url.slice(0, at), url.slice(at)]
}

function runFunction(run: ViewerRequestFunction, req: IncomingMessage, uri: string) {
  const headers = Object.fromEntries(
    Object.entries(req.headers).map(([name, value]) => [name, { value: String(value) }]),
  )
  return run({ request: { uri, headers }, viewer: { ip: req.socket.remoteAddress ?? '' } })
}

function serveFile(req: IncomingMessage, res: ServerResponse, uri: string) {
  // webTf.ts checks that production allows the same two.
  if (req.method !== 'GET' && req.method !== 'HEAD') return refuse(res, 403)
  // Never the app's page instead: that would hide a missing file.
  const file = files.get(runFunction(rules.pageAddress, req, uri).uri)
  if (!file) return refuse(res, 403)

  const body = readFileSync(file.path)
  res.setHeader('Content-Type', file.contentType)
  res.setHeader('Content-Length', body.length)
  start(res, 200)
  res.end(body)
}

function forward(req: IncomingMessage, res: ServerResponse, uri: string, query: string) {
  const viewerRequest = runFunction(rules.viewerIp, req, uri)
  const headers = Object.fromEntries(Object.entries(viewerRequest.headers).map(([name, { value }]) => [name, value]))
  delete headers.host
  // About the connection with the browser, not the one with the API.
  delete headers.connection
  headers['x-origin-secret'] = originSecret

  const toApi = httpRequest(
    new URL(viewerRequest.uri + query, apiUrl),
    // A new connection each time: a kept one can be closed by the API just as it's used.
    { method: req.method, headers, agent: false },
    (reply) => {
      for (const [name, value] of Object.entries(reply.headers)) {
        if (value !== undefined && name !== 'connection') res.setHeader(name, value)
      }
      start(res, reply.statusCode ?? 502)
      reply.on('error', () => res.destroy())
      reply.pipe(res)
    },
  )
  toApi.on('error', (err) => {
    if (res.headersSent) return void res.destroy()
    console.error(`The API can't be reached: ${err.message}`)
    refuse(res, 502)
  })
  req.pipe(toApi)
}

function refuse(res: ServerResponse, status: number) {
  start(res, status)
  res.end()
}

// Every response starts here, so none goes out without the security headers.
// They are set last, which replaces any with the same name.
function start(res: ServerResponse, status: number) {
  for (const [name, value] of Object.entries(rules.securityHeaders)) res.setHeader(name, value)
  res.writeHead(status)
}
