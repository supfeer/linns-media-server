#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
APP_NAME="Linn's media server.app"
BUNDLE_ID="dev.linns-media-server"
LOCAL_NETWORK_USAGE="Linn's media server uses the local network so DLNA TVs and media players can discover and stream your libraries."

INSTALL=false
ALLOW_ADHOC=false
IDENTITY="${LINN_CODESIGN_IDENTITY:-}"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --install)
      INSTALL=true
      shift
      ;;
    --allow-adhoc)
      ALLOW_ADHOC=true
      shift
      ;;
    --identity)
      if [[ $# -lt 2 ]]; then
        echo "Missing value for --identity" >&2
        exit 1
      fi
      IDENTITY="$2"
      shift 2
      ;;
    *)
      echo "Unknown option: $1" >&2
      exit 1
      ;;
  esac
done

cd "$REPO_ROOT"

FYNE_BIN=""
if command -v fyne >/dev/null 2>&1; then
  FYNE_BIN="$(command -v fyne)"
else
  GOPATH_BIN="$(go env GOPATH)/bin/fyne"
  if [[ -x "$GOPATH_BIN" ]]; then
    FYNE_BIN="$GOPATH_BIN"
  else
    echo "Installing fyne CLI v1.7.2..."
    go install fyne.io/tools/cmd/fyne@v1.7.2
    if [[ -x "$GOPATH_BIN" ]]; then
      FYNE_BIN="$GOPATH_BIN"
    elif command -v fyne >/dev/null 2>&1; then
      FYNE_BIN="$(command -v fyne)"
    fi
  fi
fi

if [[ -z "$FYNE_BIN" || ! -x "$FYNE_BIN" ]]; then
  echo "fyne CLI not found after installation" >&2
  exit 1
fi

rm -rf "$REPO_ROOT/$APP_NAME"
"$FYNE_BIN" package -os darwin -release

PLIST_PATH="$REPO_ROOT/$APP_NAME/Contents/Info.plist"
plutil -replace NSLocalNetworkUsageDescription -string "$LOCAL_NETWORK_USAGE" "$PLIST_PATH"
plutil -extract NSLocalNetworkUsageDescription raw "$PLIST_PATH" >/dev/null
plutil -replace LSUIElement -bool true "$PLIST_PATH"
if [[ "$(plutil -extract LSUIElement raw "$PLIST_PATH")" != "true" ]]; then
  echo "Failed to set LSUIElement=true in Info.plist" >&2
  exit 1
fi

if [[ -z "$IDENTITY" ]]; then
  IDENTITIES="$(security find-identity -v -p codesigning 2>/dev/null || true)"
  IDENTITY="$(printf '%s\n' "$IDENTITIES" | awk '/Developer ID Application:/ { print $2; exit }')"
  if [[ -z "$IDENTITY" ]]; then
    IDENTITY="$(printf '%s\n' "$IDENTITIES" | awk '/Apple Development:/ { print $2; exit }')"
  fi
fi

if [[ -n "$IDENTITY" ]]; then
  echo "Signing $APP_NAME with identity $IDENTITY..."
  codesign --force --deep --timestamp=none --sign "$IDENTITY" "$REPO_ROOT/$APP_NAME"
elif [[ "$ALLOW_ADHOC" == true ]]; then
  echo "Signing $APP_NAME ad-hoc (--allow-adhoc)..."
  codesign --force --deep --identifier "$BUNDLE_ID" --sign - "$REPO_ROOT/$APP_NAME"
else
  echo "No Developer ID Application or Apple Development signing identity found; pass --identity or --allow-adhoc" >&2
  exit 1
fi

codesign --verify --deep --strict --verbose=2 "$REPO_ROOT/$APP_NAME"

if [[ "$INSTALL" == true ]]; then
  DEST_DIR="$HOME/Applications"
  DEST_APP="$DEST_DIR/$APP_NAME"
  mkdir -p "$DEST_DIR"
  rm -rf "$DEST_APP"
  ditto "$REPO_ROOT/$APP_NAME" "$DEST_APP"
  rm -rf "$REPO_ROOT/$APP_NAME"
  /System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister -f "$DEST_APP"
  codesign --verify --deep --strict "$DEST_APP"
  echo "Installed signed app to $DEST_APP"
fi
