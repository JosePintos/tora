#!/usr/bin/env bash
# Calls the migrate function and fails unless it reports a schema version.
# Needs MIGRATE_FUNCTION.
set -euo pipefail

reply=$(mktemp)
problem=$(mktemp)
trap 'rm -f "$reply" "$problem"' EXIT

for attempt in 1 2 3 4 5; do
  # One attempt per call: by default the AWS CLI also repeats a call that timed
  # out, while the first one may still be running.
  if function_error=$(AWS_MAX_ATTEMPTS=1 aws lambda invoke \
    --function-name "$MIGRATE_FUNCTION" \
    --cli-binary-format raw-in-base64-out \
    --cli-read-timeout 310 \
    --payload '{}' \
    --query FunctionError --output text \
    "$reply" 2>"$problem"); then
    # The command succeeds even when the function fails, so read the reply too.
    echo "migrate replied: $(tr -d '\r\n' <"$reply")"
    if [[ $function_error == None ]] && grep -q '"version":' "$reply"; then
      exit 0
    fi
    echo "::error::The migrations failed. The API still runs the old version."
    exit 1
  fi

  # Throttled means the function never started, so only that is safe to repeat.
  if ! grep -q TooManyRequestsException "$problem"; then
    echo "Calling migrate failed: $(tr '\r\n' '  ' <"$problem")"
    echo "::error::Could not run the migrations. The API still runs the old version."
    exit 1
  fi
  echo "AWS is throttling (attempt $attempt of 5)"
  sleep $((attempt * 5))
done

echo "::error::AWS kept throttling, so the migrations did not run. The API still runs the old version."
exit 1
