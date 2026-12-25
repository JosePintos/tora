import { describe, expect, it } from 'vitest'
import webTf from '../../../infrastructure/production/web.tf?raw'
import { readSiteRules } from './webTf.ts'

// Changes the real file, and fails if the text to change isn't there. Without
// that, a test could pass because it changed nothing.
function edited(from: string | RegExp, to: string, source = webTf.replaceAll('\r\n', '\n')): string {
  expect(source).toMatch(from)
  return source.replace(from, to)
}

const PAGE_ADDRESS = 'function_arn = aws_cloudfront_function.page_address.arn'
const VIEWER_IP = 'function_arn = aws_cloudfront_function.viewer_ip.arn'
const HEADERS = 'response_headers_policy_id = aws_cloudfront_response_headers_policy.main.id\n'
// Whatever their values are, so production can change them without a change here.
const FRAME_OPTION = /frame_option\s*=.*/
const MAX_AGE = /access_control_max_age_sec\s*=.*/

const ERROR_PAGE = '  custom_error_response {\n    error_code = 403\n  }\n\n'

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
    const { securityHeaders } = readSiteRules(edited(FRAME_OPTION, 'frame_option = "CHANGED"'))
    expect(securityHeaders['X-Frame-Options']).toBe('CHANGED')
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
    [
      'a Lambda beside the function',
      edited(
        '    function_association {',
        '    lambda_function_association {\n      event_type = "viewer-request"\n    }\n    function_association {',
      ),
      /page_address must be its only function/,
    ],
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
    [
      'other methods for pages',
      edited('["GET", "HEAD"]', '["GET", "HEAD", "OPTIONS"]'),
      /default_cache_behavior: allowed_methods must be/,
    ],
    [
      '/query without POST',
      edited(/\["GET", "HEAD", "OPTIONS", .*\]/, '["GET", "HEAD", "OPTIONS"]'),
      /ordered_cache_behavior: allowed_methods must be/,
    ],
    ['another path pattern', edited('"/query"', '"/api/*"'), /path_pattern must be \/query/],
    [
      'an extra behaviour',
      edited('  restrictions {', '  ordered_cache_behavior {\n    path_pattern = "/files/*"\n  }\n\n  restrictions {'),
      /expected one ordered_cache_behavior, found 2/,
    ],
    [
      'a custom error page',
      edited('  restrictions {', `${ERROR_PAGE}  restrictions {`),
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
      edited(MAX_AGE, '$&\n      preload = true'),
      /preload is not understood/,
    ],
    ['a header that does not override', edited('override = true', 'override = false'), /override must be true/],
    ['a variable', edited(FRAME_OPTION, 'frame_option = var.frame_option'), /frame_option must be a plain value/],
    ['a variable inside text', edited(FRAME_OPTION, 'frame_option = "${var.frame_option}"'), /frame_option must be a plain value/],
    ['a block on one line', edited('content_type_options {', 'content_type_options { }'), /can't read the line/],
    ['a comment that hides a block', edited('resource "aws_cloudfront', '/*\nresource "aws_cloudfront'), /use # for/],
  ])('throws: %s', (_, source, message) => {
    expect(() => readSiteRules(source)).toThrow(message)
  })

  // Read as one line, its closing brace would end the distribution, and the
  // error page after it would go unseen.
  it.each([
    ['a map', 'tags = {\n    Name = "x"\n  }'],
    ['a map with a comment', 'tags = { # {}\n    Name = "x"\n  }'],
    ['a call', 'tags = merge(local.tags, {\n    Name = "}"\n  })'],
    ['a list', 'aliases = [\n    "tora.example",\n  ]'],
  ])('throws: %s on several lines', (_, setting) => {
    const source = edited('  restrictions {', `  ${setting}\n\n${ERROR_PAGE}  restrictions {`)
    expect(() => readSiteRules(source)).toThrow(/(tags|aliases) must be on one line/)
  })

  it('reads past a value with brackets on one line', () => {
    const source = edited('  restrictions {', '  tags = { Name = "a { in text" } # and one here: {\n\n  restrictions {')
    expect(readSiteRules(source).securityHeaders).toEqual(readSiteRules(webTf).securityHeaders)
  })

  // Its text would run as something else than what CloudFront gets.
  it.each([
    ['a Terraform value in it', edited('var request = event.request;', 'var request = "${var.x}";'), /would replace/],
    ['a Terraform condition in it', edited('var request = event.request;', '%{ if var.x }'), /would replace/],
    ['its code in another file', edited(/code\s*= <<-JS[^]*?\n {2}JS/, 'code = file("x.js")'), /must be written in place/],
    ['no end to its code', edited('<<-JS', '<<-END'), /code has no closing END/],
  ])('throws: a function with %s', (_, source, message) => {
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
