import { describe, expect, it } from 'vitest'
import webTf from '../../../infrastructure/production/web.tf?raw'
import { readSiteRules } from './webTf.ts'

// Changes the real file, and fails if the text to change isn't there. Without
// that, a test could pass because it changed nothing.
function edited(from: string, to: string, source = webTf.replaceAll('\r\n', '\n')): string {
  expect(source).toContain(from)
  return source.replace(from, to)
}

const PAGE_ADDRESS = 'function_arn = aws_cloudfront_function.page_address.arn'
const VIEWER_IP = 'function_arn = aws_cloudfront_function.viewer_ip.arn'
const HEADERS = 'response_headers_policy_id = aws_cloudfront_response_headers_policy.main.id\n'

// covers: AC-3, AC-4
describe('the rules in the real web.tf', () => {
  it('has the five security headers', () => {
    const { securityHeaders } = readSiteRules(webTf)

    // The names only. A copy of the values here would be a second place to edit.
    expect(Object.keys(securityHeaders).sort()).toEqual([
      'Content-Security-Policy',
      'Referrer-Policy',
      'Strict-Transport-Security',
      'X-Content-Type-Options',
      'X-Frame-Options',
    ])
    expect(securityHeaders['Content-Security-Policy']).toMatch(/^default-src /)
    expect(securityHeaders['Strict-Transport-Security']).toMatch(/^max-age=\d+$/)
    expect(securityHeaders['X-Content-Type-Options']).toBe('nosniff')
  })

  it('has both functions', () => {
    const { pageAddress, viewerIp } = readSiteRules(webTf)
    const viewer = { ip: '192.0.2.1' }

    expect(pageAddress({ request: { uri: '/study', headers: {} }, viewer }).uri).toBe('/index.html')
    // It replaces what the visitor sent.
    const headers = { 'x-viewer-ip': { value: 'made up' } }
    expect(viewerIp({ request: { uri: '/query', headers }, viewer }).headers).toEqual({
      'x-viewer-ip': { value: '192.0.2.1' },
    })
  })

  it('reads a changed header', () => {
    const { securityHeaders } = readSiteRules(edited('"DENY"', '"SAMEORIGIN"'))
    expect(securityHeaders['X-Frame-Options']).toBe('SAMEORIGIN')
  })
})

// covers: AC-3, AC-4
describe('a rule that is not attached', () => {
  it.each([
    ['the headers policy, from pages', edited(HEADERS, ''), /default_cache_behavior: response_headers_policy_id/],
    [
      'the headers policy, from /query',
      // Hide the first one, change the second, and put the first one back.
      edited('@@', HEADERS, edited(HEADERS, '', edited(HEADERS, '@@'))),
      /ordered_cache_behavior: response_headers_policy_id/,
    ],
    ['page_address', edited(PAGE_ADDRESS, VIEWER_IP), /default_cache_behavior.*page_address/],
    ['viewer_ip', edited(VIEWER_IP, PAGE_ADDRESS), /ordered_cache_behavior.*viewer_ip/],
    ['a function on another event', edited('"viewer-request"', '"viewer-response"'), /event_type/],
    [
      'any function',
      edited(`function_association {\n      event_type   = "viewer-request"\n      ${PAGE_ADDRESS}\n    }`, ''),
      /expected one function_association, found 0/,
    ],
  ])('throws: %s', (_, source, message) => {
    expect(() => readSiteRules(source)).toThrow(message)
  })
})

// covers: AC-3, AC-4
describe('a setup that the site server does not copy', () => {
  it.each([
    ['another path pattern', edited('"/query"', '"/api/*"'), /path_pattern must be \/query/],
    [
      'an extra behaviour',
      edited('  restrictions {', '  ordered_cache_behavior {\n    path_pattern = "/files/*"\n  }\n\n  restrictions {'),
      /expected one ordered_cache_behavior, found 2/,
    ],
    [
      'a custom error page',
      edited('  restrictions {', '  custom_error_response {\n    error_code = 403\n  }\n\n  restrictions {'),
      /custom error pages/,
    ],
  ])('throws: %s', (_, source, message) => {
    expect(() => readSiteRules(source)).toThrow(message)
  })
})

// covers: AC-3
describe('something the reader does not understand', () => {
  it.each([
    [
      'an unknown header block',
      edited('    frame_options {', '    xss_protection {\n      override = true\n    }\n    frame_options {'),
      /xss_protection is not understood/,
    ],
    [
      'an unknown part of the policy',
      edited('  security_headers_config {', '  custom_headers_config {\n  }\n\n  security_headers_config {'),
      /custom_headers_config is not understood/,
    ],
    [
      'an unknown setting of a header',
      edited('access_control_max_age_sec = 31536000', 'access_control_max_age_sec = 31536000\n      preload = true'),
      /preload is not understood/,
    ],
    ['a header that does not override', edited('override = true', 'override = false'), /override must be true/],
    ['a variable', edited('"DENY"', 'var.frame_option'), /frame_option must be a plain value/],
    ['a variable inside text', edited('"DENY"', '"${var.frame_option}"'), /frame_option must be a plain value/],
    ['a block on one line', edited('content_type_options {', 'content_type_options { }'), /can't read the line/],
    ['a comment that hides a block', edited('resource "aws_cloudfront', '/*\nresource "aws_cloudfront'), /use # for/],
  ])('throws: %s', (_, source, message) => {
    expect(() => readSiteRules(source)).toThrow(message)
  })

  it.each([
    ['aws_cloudfront_function', 'page_address'],
    ['aws_cloudfront_function', 'viewer_ip'],
    ['aws_cloudfront_response_headers_policy', 'main'],
    ['aws_cloudfront_distribution', 'main'],
  ])('throws: %s.%s is missing', (type, name) => {
    const source = edited(`resource "${type}" "${name}"`, `resource "${type}" "renamed"`)
    expect(() => readSiteRules(source)).toThrow(`${type}.${name} was not found`)
  })
})
