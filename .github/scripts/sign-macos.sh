#!/bin/bash
# sign-macos.sh signs a macOS binary with a Developer ID Application
# certificate, then has Apple notarize it (W92). The Release workflow runs it
# on each macOS binary before it packs the binary.
#
# usage: sign-macos.sh BINARY
#
# It reads the certificate and the account from these variables:
#
#   APPLE_CERTIFICATE_P12       the certificate and its key, as base64
#   APPLE_CERTIFICATE_PASSWORD  the password of the .p12 file
#   APPLE_SIGNING_IDENTITY      the name of the certificate, as in
#                               "Developer ID Application: NAME (TEAMID)"
#   APPLE_ID                    the Apple ID of the developer account
#   APPLE_APP_PASSWORD          an app-specific password of that Apple ID
#   APPLE_TEAM_ID               the team ID of the developer account
#
# The certificate goes in a keychain of its own, which the script deletes when
# it exits. Apple cannot staple a ticket to a bare binary, so macOS checks the
# notarization online the first time it runs the binary.

set -euo pipefail

if [ $# -ne 1 ]; then
  echo "usage: $0 BINARY" >&2
  exit 1
fi
BIN=$1
IDENTIFIER=app.usql.usql

for NAME in APPLE_CERTIFICATE_P12 APPLE_CERTIFICATE_PASSWORD APPLE_SIGNING_IDENTITY APPLE_ID APPLE_APP_PASSWORD APPLE_TEAM_ID; do
  if [ -z "${!NAME:-}" ]; then
    echo "error: $NAME is not set" >&2
    exit 1
  fi
done

WORK=$(mktemp -d)
KEYCHAIN=$WORK/signing.keychain-db
KEYCHAIN_PASSWORD=$(openssl rand -hex 24)
PROFILE=usql-notary

cleanup() {
  security delete-keychain "$KEYCHAIN" 2> /dev/null || :
  rm -rf "$WORK"
}
trap cleanup EXIT

# import the certificate into a new keychain, and let codesign use its key
# without a prompt
echo "$APPLE_CERTIFICATE_P12" | base64 --decode > "$WORK/certificate.p12"
security create-keychain -p "$KEYCHAIN_PASSWORD" "$KEYCHAIN"
security set-keychain-settings -lut 21600 "$KEYCHAIN"
security unlock-keychain -p "$KEYCHAIN_PASSWORD" "$KEYCHAIN"
security import "$WORK/certificate.p12" \
  -k "$KEYCHAIN" \
  -P "$APPLE_CERTIFICATE_PASSWORD" \
  -T /usr/bin/codesign
security set-key-partition-list \
  -S apple-tool:,apple:,codesign: \
  -s \
  -k "$KEYCHAIN_PASSWORD" \
  "$KEYCHAIN" > /dev/null
# codesign finds the identity only in a keychain on the search list
security list-keychains -d user -s "$KEYCHAIN" $(security list-keychains -d user | tr -d '"')
security find-identity -v -p codesigning "$KEYCHAIN"

# sign with the hardened runtime and a secure timestamp, which notarization
# requires
(set -x;
  codesign \
    --force \
    --options runtime \
    --timestamp \
    --identifier $IDENTIFIER \
    --keychain "$KEYCHAIN" \
    --sign "$APPLE_SIGNING_IDENTITY" \
    "$BIN"
  codesign --verify --strict --verbose=2 "$BIN"
  codesign --display --verbose=2 "$BIN"
)

# keep the account in the keychain, so that no later command line holds the
# password
xcrun notarytool store-credentials $PROFILE \
  --apple-id "$APPLE_ID" \
  --team-id "$APPLE_TEAM_ID" \
  --password "$APPLE_APP_PASSWORD" \
  --keychain "$KEYCHAIN" > /dev/null

# notarytool takes a zip, a disk image or a package, and not a bare binary
ditto -c -k --keepParent "$BIN" "$WORK/notarize.zip"
xcrun notarytool submit "$WORK/notarize.zip" \
  --keychain-profile $PROFILE \
  --keychain "$KEYCHAIN" \
  --wait \
  --timeout 1h \
  --output-format json > "$WORK/result.json" || :
cat "$WORK/result.json"
echo

# submit exits with 0 when Apple finds the binary Invalid, so read the status
ID=$(jq -r '.id // empty' "$WORK/result.json")
STATUS=$(jq -r '.status // empty' "$WORK/result.json")
if [ "$STATUS" != "Accepted" ]; then
  echo "error: notarization of $BIN ended with status '$STATUS'" >&2
  if [ -n "$ID" ]; then
    xcrun notarytool log "$ID" --keychain-profile $PROFILE --keychain "$KEYCHAIN" || :
  fi
  exit 1
fi
echo "NOTARIZED:   $BIN ($ID)"
