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
# The suite theme (GoobKit contracts/theme.md) lives in the Goob App Group's folder, which the app may read and
# write only with the group's entitlement. The Team ID is read from the identity at signing time and written only
# to a temporary entitlements file.
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
cp /usr/bin/true "$TMP/probe"
codesign --force -s "$SIGN" "$TMP/probe" 2>/dev/null
TEAM=$(codesign -dv "$TMP/probe" 2>&1 | sed -n 's/^TeamIdentifier=//p')
[[ "$TEAM" =~ ^[A-Z0-9]{10}$ ]] || { echo "no Team ID in that identity's certificate" >&2; exit 1 }
cat > "$TMP/goob.entitlements" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>com.apple.security.application-groups</key><array><string>$TEAM.dev.goob</string></array>
</dict></plist>
PLIST
out=$(codesign --force --options runtime --timestamp=none --identifier dev.goob.messages --entitlements "$TMP/goob.entitlements" -s "$SIGN" "$APP" 2>&1) \
  || { print -u2 -- "$out"; exit 1 }
codesign --verify --strict "$APP"
echo "signed: $APP as dev.goob.messages"
