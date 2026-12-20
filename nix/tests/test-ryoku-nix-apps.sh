#!/usr/bin/env bash
# `ryoku apps` on NixOS (nix/scripts/ryoku-nix-apps) against a stand-in nix:
# the report Settings reads, the progress events of its package job, and a
# cancelled job.
set -euo pipefail
script=${RYOKU_NIX_APPS:?}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/bin" "$work/cache"
export XDG_CACHE_HOME="$work/cache" RYOKU_APPS_SYSTEM=x86_64-linux RYOKU_APPS_LATEST_TIMEOUT=5
export STUB_LOG="$work/nix.log"

printf '#!%s\n' "$BASH" > "$work/bin/nix"
cat >> "$work/bin/nix" <<'EOF'
[ "$1" = --extra-experimental-features ] && shift 2
printf '%s\n' "$*" >> "$STUB_LOG"
case "$1 $2" in
    "profile list")
        cat <<'JSON'
{"elements": {
  "ryoni": {"active": true, "attrPath": "packages.x86_64-linux.ryoni",
    "originalUrl": "github:Ryoku-dev/Ryoku-on-NixOS/main",
    "storePaths": ["/nix/store/aaaa-ryoni-0.3.12"]},
  "ryomanager": {"active": true, "attrPath": "packages.x86_64-linux.ryomanager",
    "originalUrl": "github:Ryoku-dev/Ryoku-on-NixOS/main",
    "storePaths": ["/nix/store/bbbb-ryomanager-0.2.0"]},
  "ryotunes": {"active": true, "attrPath": "packages.x86_64-linux.ryotunes",
    "originalUrl": "github:someone/else/main",
    "storePaths": ["/nix/store/cccc-ryotunes-1.0.0"]},
  "helix": {"active": true, "attrPath": "packages.x86_64-linux.default",
    "originalUrl": "flake:helix", "storePaths": ["/nix/store/dddd-helix-25.7.1"]}
}}
JSON
        ;;
    "path-info --json") printf '{"%s": {"narSize": 1000}}\n' "${*: -1}" ;;
    "path-info -r") ;;
    "flake metadata")
        printf '{"locked": {"rev": "r1"}, "url": "github:Ryoku-dev/Ryoku-on-NixOS/r1"}\n' ;;
    "eval --json") printf '{"ryoni": "0.3.12", "ryomanager": "0.6.1"}\n' ;;
    "profile remove") printf 'removing %s\nremoved 1 packages\n' "${*: -1}" ;;
    "profile upgrade")
        [ -n "${STUB_SLOW:-}" ] && { printf 'upgrading\n'; exec sleep 30; }
        printf 'upgrading %s\n' "${*: -1}" ;;
    *) exit 1 ;;
esac
EOF
chmod +x "$work/bin/nix"
export PATH="$work/bin:$PATH"
run() { bash -euo pipefail "$script" "$@"; }

report=$(run list --json)
check() { jq -e "$1" <<<"$report" >/dev/null || { printf 'FAIL: %s\n%s\n' "$1" "$report"; exit 1; }; }
check '.schema == 1 and (.apps | map(.id)) == ["ryotunes","ryoport","ryoni","ryomanager","ryostore"]'
check '.apps[2] | .installed and .version == "0.3.12" and .update == false and .size_bytes == 1000 and .removable'
check '.apps[3] | .installed and .version == "0.2.0" and .latest == "0.6.1" and .update'
check '.apps[2].desktop_id == "ryoku-ryoni.desktop"'
# Ryotunes from another flake is not Ryoku's: RyoStore replaces it at login.
check '.apps[0].installed == false and .apps[1].installed == false'
check '.apps[4] | .builtin and .installed and (.removable | not)'

[ "$(run list | grep Ryomanager)" = "Ryomanager  0.2.0, update to 0.6.1" ]

events=$(run remove ryoni --events)
jq -s -e 'map(.event) == ["plan","step","log","log","step","done"]' <<<"$events" >/dev/null
jq -s -e '.[0].steps[0] == {"manager":"nix","name":"ryoni","version":"0.3.12"}' <<<"$events" >/dev/null
jq -s -e '.[-1] == {"event":"done","ok":true,"exit":0,"error":""}' <<<"$events" >/dev/null
grep -qx 'profile remove ryoni' "$STUB_LOG"

run update ryomanager --events | jq -s -e '.[-1].ok' >/dev/null
grep -qx 'profile upgrade ryomanager' "$STUB_LOG"

for bad in "update ryostore" "remove ryoport" "remove nope"; do
    # shellcheck disable=SC2086 # split into verb and app
    if out=$(run $bad --events 2>/dev/null); then
        printf 'FAIL: %s succeeded\n' "$bad"; exit 1
    fi
    jq -e '.event == "done" and .ok == false' <<<"$out" >/dev/null
done
if run frob 2>/dev/null; then printf 'FAIL: usage\n'; exit 1; fi

# Settings stops a job run as the user with SIGTERM.
STUB_SLOW=1 bash -euo pipefail "$script" update ryoni --events > "$work/cancel.out" &
job=$!
for _ in $(seq 50); do grep -q '"upgrading"' "$work/cancel.out" 2>/dev/null && break; sleep 0.1; done
kill -TERM "$job"
if wait "$job"; then printf 'FAIL: cancelled job succeeded\n'; exit 1; fi
jq -s -e '.[-1] == {"event":"done","ok":false,"exit":130,"error":"cancelled"}' "$work/cancel.out" >/dev/null

printf 'ryoku apps on Nix: PASS\n'
