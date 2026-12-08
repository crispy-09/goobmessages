#!/bin/zsh
# Signs bin/goobmessages.app (made by `wails3 package`) as dev.goob.messages with the Goob team's identity.
#   GOOBMESSAGES_SIGN_ID="<identity>" scripts/sign-macos.sh [path/to/GoobMessages.app]
# GOOBMESSAGES_SIGN_ID is a code-signing identity (SHA-1 or name): the Goob team's, or a certificate of your own
# without a Team ID (GoobBar's README, "No Apple developer account? Make your own signing certificate"). A stable signature keeps the keychain item that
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
# to a temporary entitlements file. A certificate without a Team ID (one of your own) gets no App Group: the theme
# is then in ~/Library/Application Support/Goob/config/, shared with the other Goob apps signed that way.
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT
# How the identity signs, which decides the trust mode: team (a Team ID in its certificate: the App Group
# entitlement <TeamID>.dev.goob), own certificate (a certificate without a Team ID, such as one made in Keychain
# Access: the Goob apps signed with that same certificate trust each other, and no App Group, which needs a Team
# ID), or no certificate at all (refused: such a build trusts nobody; leave the identity out for ad hoc).
cp /usr/bin/true "$TMP/probe"
codesign --force -s "$SIGN" "$TMP/probe" 2>/dev/null || { echo "can't sign with that identity: not in your keychain, or not usable for code signing (security find-identity -p codesigning)" >&2; exit 1 }
TEAM=$(codesign -dv "$TMP/probe" 2>&1 | sed -n 's/^TeamIdentifier=//p')
if [[ "$TEAM" =~ ^[A-Z0-9]{10}$ ]]; then
  MODE=team
elif [[ -n "$(codesign -dvv "$TMP/probe" 2>&1 | sed -n 's/^Authority=//p')" ]]; then
  MODE=cert TEAM=""
else
  echo "that identity signs without a certificate; use a code-signing certificate (no Apple developer account? GoobBar's README, \"No Apple developer account? Make your own signing certificate\")" >&2; exit 1
fi
if [[ $MODE == team ]]; then echo "trust mode: team (trusts the Goob apps signed by the same team)"
else echo "trust mode: own certificate (trusts the Goob apps signed with this same certificate; sign them all with it)"; fi
ENT="$TMP/goob.entitlements"
if [[ $MODE == team ]]; then
  cat > "$ENT" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>com.apple.security.application-groups</key><array><string>$TEAM.dev.goob</string></array>
</dict></plist>
PLIST
else
  cat > "$ENT" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
</dict></plist>
PLIST
fi
out=$(codesign --force --options runtime --timestamp=none --identifier dev.goob.messages --entitlements "$ENT" -s "$SIGN" "$APP" 2>&1) \
  || { print -u2 -- "$out"; exit 1 }
codesign --verify --strict "$APP"
echo "signed: $APP as dev.goob.messages"
