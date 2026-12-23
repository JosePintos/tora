#!/usr/bin/env bash
# Checks the live site through CloudFront: the page loads, and a login with a
# username that doesn't exist is refused, which only happens after the API has
# asked the database. Needs SITE_URL.
set -euo pipefail

# The secret is the whole address, but curl's errors name only the host.
echo "::add-mask::${SITE_URL#https://}"

login() {
  # A new name each time, so the login limit never blocks the check.
  local username
  username="deploy-check-$(openssl rand -hex 8)"
  curl -sS --max-time 30 "$SITE_URL/query" \
    -H 'Content-Type: application/json' \
    -d "{\"query\":\"mutation { login(input: { username: \\\"$username\\\", password: \\\"wrong-password\\\" }) { token } }\"}"
}

for attempt in 1 2 3; do
  page=$(curl -fsS --max-time 30 "$SITE_URL/" 2>&1) || true
  reply=$(login 2>&1) || true

  if [[ $page != *'<div id="root">'* ]]; then
    echo "Attempt $attempt of 3: / did not return the page"
  elif [[ $reply != *'"code":"UNAUTHENTICATED"'* ]]; then
    echo "Attempt $attempt of 3: login replied: $(tr '\r\n' '  ' <<<"${reply:0:300}")"
  else
    echo "The site works: the page loads and login reaches the database"
    exit 0
  fi
  if ((attempt < 3)); then sleep 5; fi
done

echo "::error::The site check failed"
exit 1
