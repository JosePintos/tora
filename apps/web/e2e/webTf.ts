// Reads production's address rules and security headers from the text of
// infrastructure/production/web.tf, so no copy of them exists anywhere else.
//
// It understands only the forms that file uses today and throws on the rest: a
// rule that is quietly skipped would make the browser test pass for nothing.

const HEADERS_POLICY = 'aws_cloudfront_response_headers_policy'
const FUNCTION = 'aws_cloudfront_function'

// What CloudFront gives a function, as far as ours use it.
export type ViewerRequest = {
  // Without the query string.
  uri: string
  // Names in lower case.
  headers: Record<string, { value: string }>
}
export type ViewerRequestFunction = (event: {
  request: ViewerRequest
  viewer: { ip: string }
}) => ViewerRequest

export type SiteRules = {
  // Sent with every response.
  securityHeaders: Record<string, string>
  // Runs for every address except /query.
  pageAddress: ViewerRequestFunction
  // Runs for /query.
  viewerIp: ViewerRequestFunction
}

export function readSiteRules(webTf: string): SiteRules {
  // Terraform would ignore what is inside, and this reader would not.
  if (/^\s*\/\*/m.test(webTf)) throw new Error('web.tf: use # for comments, /* */ is not understood')

  checkDistribution(readResource(webTf, 'aws_cloudfront_distribution', 'main'))
  return {
    securityHeaders: readSecurityHeaders(readResource(webTf, HEADERS_POLICY, 'main')),
    pageAddress: readFunction(webTf, 'page_address'),
    viewerIp: readFunction(webTf, 'viewer_ip'),
  }
}

// --- The rules ---

function readSecurityHeaders(policy: Block): Record<string, string> {
  allowOnly(policy, { settings: ['name'], blocks: ['security_headers_config'] })
  const config = onlyBlock(policy, 'security_headers_config')

  const readers: Record<string, (block: Block) => [name: string, value: string]> = {
    content_security_policy: (block) => ['Content-Security-Policy', headerSetting(block, 'content_security_policy')],
    content_type_options: (block) => {
      allowOnly(block, { settings: ['override'] })
      return ['X-Content-Type-Options', 'nosniff']
    },
    frame_options: (block) => ['X-Frame-Options', headerSetting(block, 'frame_option')],
    referrer_policy: (block) => ['Referrer-Policy', headerSetting(block, 'referrer_policy')],
    strict_transport_security: (block) => [
      'Strict-Transport-Security',
      `max-age=${headerSetting(block, 'access_control_max_age_sec')}`,
    ],
  }
  allowOnly(config, { blocks: Object.keys(readers) })

  const headers = [...new Set(config.blocks.map((block) => block.type))].map((type) => {
    const block = onlyBlock(config, type)
    // Without it, a header from the API would win over this one.
    if (block.settings.get('override') !== 'true') throw new Error(`${block.path}: override must be true`)
    return readers[type](block)
  })
  if (headers.length === 0) throw new Error(`${config.path}: has no headers`)
  return Object.fromEntries(headers)
}

function headerSetting(block: Block, name: string): string {
  allowOnly(block, { settings: ['override', name] })
  return plainValue(block, name)
}

// A rule that exists but is not attached protects nobody. The site server is
// written for exactly this setup, so a new behaviour needs a change there too.
function checkDistribution(distribution: Block) {
  // They would answer a missing file with a page of the app.
  if (blocksOf(distribution, 'custom_error_response').length > 0) {
    throw new Error(`${distribution.path}: the site server has no custom error pages`)
  }

  const pages = onlyBlock(distribution, 'default_cache_behavior')
  expectSetting(pages, 'allowed_methods', '["GET", "HEAD"]')
  checkBehavior(pages, 'page_address')

  const query = onlyBlock(distribution, 'ordered_cache_behavior')
  const pattern = plainValue(query, 'path_pattern')
  if (pattern !== '/query') throw new Error(`${query.path}: path_pattern must be /query, not ${pattern}`)
  // The only set CloudFront offers that has POST.
  expectSetting(query, 'allowed_methods', '["GET", "HEAD", "OPTIONS", "PUT", "POST", "PATCH", "DELETE"]')
  checkBehavior(query, 'viewer_ip')
}

function checkBehavior(behavior: Block, functionName: string) {
  expectSetting(behavior, 'response_headers_policy_id', `${HEADERS_POLICY}.main.id`)
  if (blocksOf(behavior, 'lambda_function_association').length > 0) {
    throw new Error(`${behavior.path}: ${functionName} must be its only function`)
  }
  const association = onlyBlock(behavior, 'function_association')
  expectSetting(association, 'event_type', '"viewer-request"')
  expectSetting(association, 'function_arn', `${FUNCTION}.${functionName}.arn`)
}

// It runs as plain JavaScript, not in CloudFront's own runtime.
function readFunction(webTf: string, name: string): ViewerRequestFunction {
  const block = readResource(webTf, FUNCTION, name)
  const code = block.heredocs.get('code')
  if (code === undefined) throw new Error(`${block.path}: code must be written in place, as <<-JS`)
  if (/[$%]\{/.test(code)) throw new Error(`${block.path}: Terraform would replace the \${} or %{} in its code`)
  return new Function(`${code}\nreturn handler`)() as ViewerRequestFunction
}

// --- Checks on a block ---

function blocksOf(parent: Block, type: string): Block[] {
  return parent.blocks.filter((block) => block.type === type)
}

function onlyBlock(parent: Block, type: string): Block {
  const found = blocksOf(parent, type)
  if (found.length !== 1) throw new Error(`${parent.path}: expected one ${type}, found ${found.length}`)
  return found[0]
}

function allowOnly(block: Block, allowed: { settings?: string[]; blocks?: string[] }) {
  const unknown = [
    ...[...block.settings.keys(), ...block.heredocs.keys()].filter((name) => !allowed.settings?.includes(name)),
    ...block.blocks.map((child) => child.type).filter((type) => !allowed.blocks?.includes(type)),
  ]
  if (unknown.length > 0) {
    throw new Error(`${block.path}: ${unknown.join(', ')} is not understood. Add it to apps/web/e2e/webTf.ts`)
  }
}

function expectSetting(block: Block, name: string, expected: string) {
  const actual = block.settings.get(name)
  if (actual !== expected) throw new Error(`${block.path}: ${name} must be ${expected}, not ${actual ?? 'missing'}`)
}

// A string or a whole number written in place. Anything else has a value that
// only Terraform knows.
function plainValue(block: Block, name: string): string {
  const raw = block.settings.get(name)
  const text = /^"([^"\\]*)"$/.exec(raw ?? '')?.[1]
  if (text !== undefined && !/[$%]\{/.test(text)) return text
  if (raw !== undefined && /^\d+$/.test(raw)) return raw
  throw new Error(`${block.path}: ${name} must be a plain value, not ${raw ?? 'missing'}`)
}

// --- Terraform's syntax ---

type Block = {
  type: string
  // Where it is, for error messages.
  path: string
  // Each value as written, quotes included.
  settings: Map<string, string>
  heredocs: Map<string, string>
  blocks: Block[]
}

function readResource(webTf: string, type: string, name: string): Block {
  const lines = webTf.split(/\r?\n/)
  const start = lines.indexOf(`resource "${type}" "${name}" {`)
  if (start === -1) throw new Error(`web.tf: resource ${type}.${name} was not found`)
  return readBlock(lines, start + 1, type, `web.tf, ${type}.${name}`).block
}

// Reads from the line after the opening brace, one setting or brace per line, as
// `terraform fmt` leaves them.
function readBlock(lines: string[], start: number, type: string, path: string): { block: Block; end: number } {
  const block: Block = { type, path, settings: new Map(), heredocs: new Map(), blocks: [] }

  for (let i = start; i < lines.length; i++) {
    const line = lines[i].trim()
    if (line === '' || line.startsWith('#') || line.startsWith('//')) continue
    if (line === '}') return { block, end: i }

    const child = /^(\w+) \{$/.exec(line)?.[1]
    if (child) {
      const read = readBlock(lines, i + 1, child, `${path}, ${child}`)
      block.blocks.push(read.block)
      i = read.end
      continue
    }

    const [, name, value] = /^(\w+)\s*=\s*(.+)$/.exec(line) ?? []
    if (!name) throw new Error(`${path}: can't read the line: ${line}`)

    const marker = /^<<-?(\w+)$/.exec(value)?.[1]
    if (marker) {
      const end = lines.findIndex((text, index) => index > i && text.trim() === marker)
      if (end === -1) throw new Error(`${path}: ${name} has no closing ${marker}`)
      block.heredocs.set(name, lines.slice(i + 1, end).join('\n'))
      i = end
      continue
    }
    // Its closing brace, on a later line, would look like the end of this block.
    if (!closesItsBrackets(value)) throw new Error(`${path}: ${name} must be on one line`)
    block.settings.set(name, value)
  }
  throw new Error(`${path}: has no closing brace`)
}

function closesItsBrackets(value: string): boolean {
  // Brackets inside text or a comment don't count.
  const code = value.replace(/"(?:[^"\\]|\\.)*"/g, '').replace(/(#|\/\/).*$/, '')
  return (code.match(/[{[(]/g) ?? []).length === (code.match(/[}\])]/g) ?? []).length
}
