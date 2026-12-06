#!/bin/zsh
# Signs bin/goobmessages.app (made by `wails3 package`) as dev.goob.messages with the Goob team's identity.
#   GOOBMESSAGES_SIGN_ID="<identity>" scripts/sign-macos.sh [path/to/GoobMessages.app]
# GOOBMESSAGES_SIGN_ID is a code-signing identity (SHA-1 or name). A stable signature keeps the keychain item that
# holds the session readable across rebuilds. No Team ID is written anywhere in the repository.
# --timestamp=none: a development signature. A release needs a Developer ID identity, a secure timestamp and
# notarisation (not set up).
set -euo pipefail
# A path given on the command line is taken from where the script was started, before changing to the repo.
APP="${1:+${1:A}}"
cd "${0:A:h}/.."
SIGN="${GOOBMESSAGES_SIGN_ID:?set GOOBMESSAGES_SIGN_ID to a code-signing identity}"
APP="${APP:-bin/goobmessages.app}"
[[ -d "$APP" ]] || { echo "no $APP: run wails3 package first" >&2; exit 1 }
out=$(codesign --force --options runtime --timestamp=none --identifier dev.goob.messages -s "$SIGN" "$APP" 2>&1) \
  || { print -u2 -- "$out"; exit 1 }
codesign --verify --strict "$APP"
echo "signed: $APP as dev.goob.messages"
