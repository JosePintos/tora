# --- Web files ---

resource "aws_s3_bucket" "web" {
  bucket_prefix = "tora-web-"
}

resource "aws_s3_bucket_public_access_block" "web" {
  bucket = aws_s3_bucket.web.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

data "aws_iam_policy_document" "web" {
  statement {
    actions   = ["s3:GetObject"]
    resources = ["${aws_s3_bucket.web.arn}/*"]

    principals {
      type        = "Service"
      identifiers = ["cloudfront.amazonaws.com"]
    }

    # Any AWS customer's distribution is the same service, so name ours.
    condition {
      test     = "StringEquals"
      variable = "aws:SourceArn"
      values   = [aws_cloudfront_distribution.main.arn]
    }
  }
}

resource "aws_s3_bucket_policy" "web" {
  bucket = aws_s3_bucket.web.id
  policy = data.aws_iam_policy_document.web.json
}

# --- CloudFront ---

resource "aws_cloudfront_origin_access_control" "web" {
  name                              = "${local.name}-web"
  origin_access_control_origin_type = "s3"
  signing_behavior                  = "always"
  signing_protocol                  = "sigv4"
}

# Each file's own Cache-Control header decides: a year for assets/, whose names
# contain a hash, and never for index.html. The AWS managed policy would keep
# index.html for at least a second.
resource "aws_cloudfront_cache_policy" "web" {
  name        = "${local.name}-web"
  min_ttl     = 0
  default_ttl = 0
  max_ttl     = 31536000

  parameters_in_cache_key_and_forwarded_to_origin {
    enable_accept_encoding_brotli = true
    enable_accept_encoding_gzip   = true

    cookies_config {
      cookie_behavior = "none"
    }
    headers_config {
      header_behavior = "none"
    }
    query_strings_config {
      query_string_behavior = "none"
    }
  }
}

data "aws_cloudfront_cache_policy" "disabled" {
  name = "Managed-CachingDisabled"
}

# Forwards everything the browser sent, the bearer token included, except Host:
# API Gateway needs its own host name there.
data "aws_cloudfront_origin_request_policy" "all_viewer_except_host" {
  name = "Managed-AllViewerExceptHostHeader"
}

# Login attempts are counted per IP address. This overwrites whatever the visitor
# put in the header, so they can't choose the address they are counted under.
resource "aws_cloudfront_function" "viewer_ip" {
  name    = "${local.name}-viewer-ip"
  comment = "Sets X-Viewer-IP to the visitor's real address"
  runtime = "cloudfront-js-2.0"
  publish = true
  code    = <<-JS
    function handler(event) {
      var request = event.request;
      request.headers['x-viewer-ip'] = { value: event.viewer.ip };
      return request;
    }
  JS
}

# The web app's pages exist only in the browser, so the bucket has no file at
# /decks or /decks/123. This serves the app there, and the app picks the page.
#
# Real files have a dot in their name and pass through, so a missing one still
# fails instead of returning HTML. Everything under /decks/ is a page, which
# covers a deck link copied with a full stop: no built file may live there.
resource "aws_cloudfront_function" "page_address" {
  name    = "${local.name}-page-address"
  comment = "Serves index.html for the web app's page addresses"
  runtime = "cloudfront-js-2.0"
  publish = true
  code    = <<-JS
    function handler(event) {
      var request = event.request;
      var lastPart = request.uri.slice(request.uri.lastIndexOf('/') + 1);
      if (request.uri.startsWith('/decks/') || !lastPart.includes('.')) {
        request.uri = '/index.html';
      }
      return request;
    }
  JS
}

resource "aws_cloudfront_response_headers_policy" "main" {
  name = local.name

  security_headers_config {
    # The sign in token lives in localStorage, so an injected script could steal
    # it. This allows scripts from our own origin only.
    content_security_policy {
      content_security_policy = "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'"
      override                = true
    }
    content_type_options {
      override = true
    }
    frame_options {
      frame_option = "DENY"
      override     = true
    }
    referrer_policy {
      referrer_policy = "no-referrer"
      override        = true
    }
    strict_transport_security {
      access_control_max_age_sec = 31536000
      override                   = true
    }
  }
}

# No custom error pages: they apply to every path and would hide /query errors.
# The page_address function handles page addresses instead.
resource "aws_cloudfront_distribution" "main" {
  enabled             = true
  comment             = local.name
  default_root_object = "index.html"
  http_version        = "http2and3"
  is_ipv6_enabled     = true
  price_class         = "PriceClass_100"

  origin {
    origin_id                = "web"
    domain_name              = aws_s3_bucket.web.bucket_regional_domain_name
    origin_access_control_id = aws_cloudfront_origin_access_control.web.id
  }

  origin {
    origin_id   = "api"
    domain_name = trimprefix(aws_apigatewayv2_api.main.api_endpoint, "https://")

    # Replaces any value the visitor sent. The API refuses requests without it.
    custom_header {
      name  = "X-Origin-Secret"
      value = local.secrets["origin-secret"]
    }

    custom_origin_config {
      http_port              = 80
      https_port             = 443
      origin_protocol_policy = "https-only"
      origin_ssl_protocols   = ["TLSv1.2"]
    }
  }

  default_cache_behavior {
    target_origin_id           = "web"
    allowed_methods            = ["GET", "HEAD"]
    cached_methods             = ["GET", "HEAD"]
    cache_policy_id            = aws_cloudfront_cache_policy.web.id
    response_headers_policy_id = aws_cloudfront_response_headers_policy.main.id
    viewer_protocol_policy     = "redirect-to-https"
    compress                   = true

    function_association {
      event_type   = "viewer-request"
      function_arn = aws_cloudfront_function.page_address.arn
    }
  }

  ordered_cache_behavior {
    path_pattern     = "/query"
    target_origin_id = "api"
    # CloudFront only offers fixed sets, and this is the one with POST. API
    # Gateway accepts nothing else.
    allowed_methods            = ["GET", "HEAD", "OPTIONS", "PUT", "POST", "PATCH", "DELETE"]
    cached_methods             = ["GET", "HEAD"]
    cache_policy_id            = data.aws_cloudfront_cache_policy.disabled.id
    origin_request_policy_id   = data.aws_cloudfront_origin_request_policy.all_viewer_except_host.id
    response_headers_policy_id = aws_cloudfront_response_headers_policy.main.id
    # No redirect: by then a password would already have travelled in the clear.
    viewer_protocol_policy = "https-only"
    compress               = true

    function_association {
      event_type   = "viewer-request"
      function_arn = aws_cloudfront_function.viewer_ip.arn
    }
  }

  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  viewer_certificate {
    cloudfront_default_certificate = true
  }
}
