#!/usr/bin/env bash
# Prints how many full days ago each Go module version was logged, up to 7.
#
#   go-module-age.sh github.com/spf13/cobra@v1.10.2 ...
#
# The Go module proxy's own date for a version is its commit date, which the
# commit's author chooses. This uses the checksum database instead: a public,
# append-only log that numbers each version as it's first seen. A version whose
# number is lower than one logged N days ago is at least N days old.
#
# Exits 0 when every version is at least 7 days old, 1 when one is younger,
# and 2 when an age can't be worked out.
set -euo pipefail

[ $# -gt 0 ] || { echo "usage: $0 <module>@<version> ..." >&2; exit 2; }

# The log number of module@version. Capital letters are sent as !lowercase.
record() {
  local escaped n
  escaped="$(printf '%s' "$1" | perl -pe 's/([A-Z])/!\l$1/g')"
  n="$(curl -fsS --max-time 20 "https://sum.golang.org/lookup/$escaped" 2>/dev/null | head -1)" || true
  [[ "$n" =~ ^[0-9]+$ ]] && echo "$n"
}

# The lowest log number among versions the module index first saw N days ago.
# The lowest of several, since looking up a version the log doesn't have yet
# adds it now, with a number that's far too high.
cutoff() {
  local since
  since="$(jq -nr --argjson d "$1" 'now - $d * 86400 - 3600 | todate')"
  curl -fsS --max-time 20 "https://index.golang.org/index?since=$since&limit=10" \
    | jq -r '.Path + "@" + .Version' \
    | while read -r m; do record "$m" || true; done | sort -n | head -1
}

declare -a cut
for d in 1 2 3 4 5 6 7; do
  cut[d]="$(cutoff "$d")" || true
  [ -n "${cut[d]}" ] || { echo "couldn't read the log from $d days ago" >&2; exit 2; }
done

status=0
for m in "$@"; do
  n="$(record "$m")" || { echo "$m: not in the checksum database" >&2; exit 2; }
  age=0
  for d in 1 2 3 4 5 6 7; do
    if [ "$n" -lt "${cut[d]}" ]; then age=$d; fi
  done
  if [ "$age" -eq 7 ]; then
    echo "$m: 7 days or more"
  else
    echo "$m: under $((age + 1)) days, so wait $((7 - age)) more"
    status=1
  fi
done
exit "$status"
