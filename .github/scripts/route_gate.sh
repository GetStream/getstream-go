#!/usr/bin/env bash
# Passes a failed integration run only when every failure is a route the API does not serve yet
# and that route reached this SDK less than 14 days ago. Anything else stays a failure.
# Usage: route_gate.sh <go test -json output>
set -euo pipefail

results=$1
grace_days=14
base=${STREAM_BASE_URL:-https://chat.stream-io-api.com}
# The edge's generic 404, and the SDK's message for the shard router's plain-text 404.
signature='Request failed with error: "Not Found"|unexpected server response code 404'

if [ "$(git rev-parse --is-shallow-repository)" = true ]; then
  echo "route gate needs the full git history (checkout fetch-depth: 0)"
  exit 1
fi

verdicts=$(jq -rs --arg sig "$signature" '
  (map(select(.Action == "fail" and .Test)) | map(.Package + " " + .Test) | unique) as $failed
  | ((map(select(.Action == "fail" and (.Test | not))) | map(.Package) | unique)
     - ($failed | map(split(" ")[0]))) as $bare
  | ($bare[] | "other \(.) failed outside any test"),
    ($failed[] as $t
     | select(any($failed[]; startswith($t + "/")) | not)
     | ([.[] | select(.Action == "output" and (.Package + " " + .Test) == $t) | .Output] | add // "") as $out
     | "\(if ($out | test($sig)) then "route" else "other" end) \($t)")
' "$results")

if [ -z "$verdicts" ] || grep -qv '^route ' <<<"$verdicts"; then
  grep -v '^route ' <<<"$verdicts" || true
  exit 1
fi

# Prints the route back when the API does not serve it. A served route answers through its
# own controller ("QueryFeedBans failed with error ..."), even without credentials.
probe() {
  local method=$1 path=$2 data=() out
  [[ $method == GET || $method == DELETE ]] || data=(-H 'Content-Type: application/json' -d '{}')
  out=$(curl -s -m 10 -w '\n%{http_code}' -X "$method" "${data[@]}" \
    "$base$(sed -E 's/\{[^}]+\}/x/g' <<<"$path")?api_key=$STREAM_API_KEY" || true)
  [ "${out##*$'\n'}" = 404 ] || return 0
  jq -e '.message | test("^[A-Za-z0-9]+ failed with error") and (startswith("Request ") | not)' \
    <<<"${out%$'\n'*}" >/dev/null 2>&1 || echo "$method $path"
}
export -f probe
export base STREAM_API_KEY
missing=$(git grep -hoE 'MakeRequest\[[^]]*\]\([a-z.]+, ctx, "[A-Z]+", "[^"]+"' -- '*.go' ':!*_test.go' |
  sed -E 's/.*"([A-Z]+)", "([^"]+)"$/\1 \2/' | sort -u | xargs -P 16 -L 1 bash -c 'probe "$@"' _)

now=$(date -u +%s)
pending=()
stale=()
while read -r method path; do
  [ -n "$method" ] || continue
  added=$(git log --reverse --format=%cs -S"\"$path\"" -- '*.go' ':!*_test.go')
  added=${added%%$'\n'*}
  added=${added:-1970-01-01}
  if (( (now - $(date -u -d "$added" +%s)) / 86400 < grace_days )); then
    pending+=("$method $path (added $added, fails after $(date -u -d "$added + $grace_days days" +%F))")
  else
    stale+=("$method $path (added $added)")
  fi
done <<<"$missing"

for r in "${stale[@]}"; do echo "::error title=Route not served::$r"; done
for r in "${pending[@]}"; do echo "::warning title=Pending rollout::$r"; done
if (( ${#stale[@]} )); then exit 1; fi
if (( ${#pending[@]} == 0 )); then
  echo "every route answers, so these 404s are not a rollout gap"
  exit 1
fi
