#!/usr/bin/env bash
# A route may go unserved for 14 days after it reaches this SDK while the API rolls it out.
#   route_gate.sh <go test -json output>  passes a failed run only when every failure is such a
#                                         route on STREAM_BASE_URL.
#   route_gate.sh --census                fails once a route stays unserved on any regional edge
#                                         past those 14 days.
set -euo pipefail

grace_days=14
edges=(us-east4 us-east1 us-west1 northamerica-northeast1 southamerica-east1 europe-west2 europe-west4
  asia-south1 asia-southeast1 asia-northeast1 australia-southeast1 africa-south1)
# The edge's answer for a route its control plane does not know; the API's own errors name the controller.
signature='Request failed with error: "Not Found"'

if [ "$(git rev-parse --is-shallow-repository)" = true ]; then
  echo "route_gate.sh needs the full git history (checkout fetch-depth: 0)"
  exit 1
fi

# Prints "missing BASE METHOD PATH" for a route the API does not serve and "unknown ..." when the
# probe cannot tell. A served route rejects the credential-less probe through its own controller.
probe() {
  local base=$1 method=$2 path=$3 data=() out code
  [[ $method == GET || $method == DELETE ]] || data=(-H 'Content-Type: application/json' -d '{}')
  out=$(curl -s -m 10 --retry 2 --retry-connrefused -w '\n%{http_code}' -X "$method" "${data[@]}" \
    "$base$(sed -E 's/\{[^}]+\}/x/g' <<<"$path")?api_key=$STREAM_API_KEY" || true)
  code=${out##*$'\n'}
  case $code in
    404) jq -e '.message | test("^[A-Za-z0-9]+ failed with error") and (startswith("Request ") | not)' \
      <<<"${out%$'\n'*}" >/dev/null 2>&1 || echo "missing $base $method $path" ;;
    # Any other answer, a 5xx included, means the edge knew the route and passed it on.
    2?? | 4?? | 5??) [ "$code" != 429 ] || echo "unknown $base $method $path $code" ;;
    *) echo "unknown $base $method $path $code" ;;
  esac
}
export -f probe
export STREAM_API_KEY

probe_all() {
  local routes base
  routes=$(git grep -hoE 'MakeRequest\[[^]]*\]\([a-z.]+, ctx, "[A-Z]+", "[^"]+"' -- '*.go' ':!*_test.go' |
    sed -E 's/.*"([A-Z]+)", "([^"]+)"$/\1 \2/' | sort -u)
  for base in "$@"; do awk -v b="$base" '{ print b, $0 }' <<<"$routes"; done | xargs -P 16 -L 1 bash -c 'probe "$@"' _
}

# Date the method and path first appeared together in a generated client.
added() {
  local d
  d=$(git log --reverse --format=%cs -S"\"$1\", \"$2\"" -- '*.go' ':!*_test.go')
  d=${d%%$'\n'*}
  echo "${d:-1970-01-01}"
}
young() { (($(date -u +%s) - $(date -u -d "$1" +%s) < grace_days * 86400)); }
red_after() { date -u -d "$1 + $grace_days days" +%F; }

if [ "${1:-}" = --census ]; then
  urls=()
  for e in "${edges[@]}"; do urls+=("https://chat-edge-$e-ce1.gcp.stream-io-api.com"); done
  out=$(probe_all "${urls[@]}")
  # A probe the edge did not answer is retried by tomorrow's run, so it only warns here.
  awk '$1 == "unknown" { print "::warning title=Probe failed::" $3, $4, "on", $2, "(" $5 ")" }' <<<"$out"
  status=0
  while read -r method path; do
    regions=$(awk -v m="$method" -v p="$path" '$1 == "missing" && $3 == m && $4 == p { print $2 }' <<<"$out" |
      sed -E 's|https://chat-edge-(.*)-ce1\..*|\1|' | sort | paste -sd, -)
    d=$(added "$method" "$path")
    if young "$d"; then
      echo "::warning title=Pending rollout::$method $path on $regions (red after $(red_after "$d"))"
    else
      echo "::error title=Route not served::$method $path on $regions (added $d)"
      status=1
    fi
  done < <(awk '$1 == "missing" { print $3, $4 }' <<<"$out" | sort -u)
  exit "$status"
fi

# Judge every failed test on its own output: each failed assertion must carry the signature, and
# a panic, a race, a timeout, a build failure or a test that never finished fails the gate.
verdicts=$(jq -rs --arg sig "$signature" '
  def key: .Package + " " + (.Test // "");
  def out($k): [.[] | select(.Action == "output" and key == $k) | .Output] | add // "";
  def fatal: test("panic:|WARNING: DATA RACE|race detected|test timed out");
  (map(select(.Test and .Action == "run")) | map(key) | unique) as $ran
  | (map(select(.Test and (.Action == "pass" or .Action == "fail" or .Action == "skip"))) | map(key) | unique) as $done
  | (map(select(.Test and .Action == "fail")) | map(key) | unique) as $failed
  | ((map(select(.Action == "build-fail")) | .[] | "other \(.ImportPath) did not build"),
     (($ran - $done)[] | "other \(.) never finished"),
     ((map(select(.Action == "fail" and (.Test | not))) | map(.Package) | unique)[] as $p
       | select((any($failed[]; startswith($p + " ")) | not) or (out($p + " ") | fatal))
       | "other \($p) failed outside its tests"),
     ($failed[] as $t
       | out($t) as $o
       # Unindented lines are raw prints, which test2json may file under any running test.
       | [$o | split("\n") | map(select(test("^\\s"))) | join("\n") | splits("\n(?=\\s+[\\w.-]+_test\\.go:[0-9]+: )") | select(test("^\\s+[\\w.-]+_test\\.go:[0-9]+: "))] as $logs
       | [$logs[] | select(test("Error Trace:"))] as $asserts
       | (any($failed[]; startswith($t + "/"))) as $parent
       # Without testify blocks every t.Log/t.Error line counts, since the two look alike.
       | (if ($asserts | length) > 0 or $parent then $asserts else $logs end) as $judged
       | if ($o | fatal) or any($judged[]; test($sig) | not) or (($parent | not) and ($judged | length) == 0)
         then "other \($t)" else "route \($t)" end))
' "$1")

if [ -z "$verdicts" ] || grep -qv '^route ' <<<"$verdicts"; then
  grep -v '^route ' <<<"$verdicts" || true
  exit 1
fi

out=$(probe_all "${STREAM_BASE_URL:-https://chat.stream-io-api.com}")
if grep '^unknown ' <<<"$out"; then
  echo "probes above got no clear answer, so the gate cannot rule out an old unserved route"
  exit 1
fi
pending=0
stale=0
while read -r method path; do
  d=$(added "$method" "$path")
  if young "$d"; then
    echo "::warning title=Pending rollout::$method $path (red after $(red_after "$d"))"
    pending=1
  else
    echo "::error title=Route not served::$method $path (added $d)"
    stale=1
  fi
done < <(awk '$1 == "missing" { print $3, $4 }' <<<"$out")
if ((stale)); then exit 1; fi
if ((!pending)); then
  echo "every route answers, so these 404s are not a rollout gap"
  exit 1
fi
