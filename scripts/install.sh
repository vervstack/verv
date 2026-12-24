#!/bin/sh
set -e

REPO="vervstack/verv"
VERV_VERSION="${VERV_VERSION:-}"
VERV_GITHUB_BASE="${VERV_GITHUB_BASE:-https://github.com/${REPO}}"
MIRROR_ENDPOINT="${VERV_MIRROR_ENDPOINT:-http://151.243.171.161:30994}"
MIRROR_BUCKET="${VERV_MIRROR_BUCKET:-verv-releases}"
MIRROR_REGION="${VERV_MIRROR_REGION:-germ}"
MIRROR_AK="${VERV_MIRROR_AK:-GK6b623f8ecc73911af2a08083}"
MIRROR_SK="${VERV_MIRROR_SK:-82dd13cf9b9138f3de49be4ed000a42630b9adaa79ec2d2bb67768720d7a7e67}"
if [ "$(id -u)" -eq 0 ]; then
    IS_ROOT=1
    INSTALL_DIR="/usr/local/bin"
else
    IS_ROOT=0
    INSTALL_DIR="${HOME}/.local/bin"
fi
BIN_NAME="verv"

uname_os=$(uname -s)
case "$uname_os" in
    Linux)
        OS="linux"
        ;;
    Darwin)
        OS="darwin"
        ;;
    *)
        echo "Error: unsupported OS '$uname_os'" >&2
        exit 1
        ;;
esac

uname_arch=$(uname -m)
case "$uname_arch" in
    x86_64 | amd64)
        ARCH="amd64"
        ;;
    arm64 | aarch64)
        ARCH="arm64"
        ;;
    *)
        echo "Error: unsupported architecture '$uname_arch'" >&2
        exit 1
        ;;
esac

ASSET="verv_${OS}_${ARCH}"
if [ -n "$VERV_VERSION" ]; then
    GH_URL="${VERV_GITHUB_BASE}/releases/download/${VERV_VERSION}/${ASSET}"
    S3_KEY="releases/${VERV_VERSION}/${ASSET}"
else
    GH_URL="${VERV_GITHUB_BASE}/releases/latest/download/${ASSET}"
    S3_KEY="releases/latest/download/${ASSET}"
fi

TMP_FILE=$(mktemp)
trap 'rm -f "$TMP_FILE"' EXIT

echo "Downloading ${GH_URL}"

gh_ok=0
if command -v curl >/dev/null 2>&1; then
    if curl -fsSL --connect-timeout 5 --max-time 120 -o "$TMP_FILE" "$GH_URL"; then
        gh_ok=1
    fi
elif command -v wget >/dev/null 2>&1; then
    if wget -q -T 15 -t 1 -O "$TMP_FILE" "$GH_URL"; then
        gh_ok=1
    fi
fi

if [ "$gh_ok" -eq 0 ] || [ ! -s "$TMP_FILE" ]; then
    echo "GitHub unavailable, falling back to S3 mirror (${MIRROR_ENDPOINT}/${MIRROR_BUCKET}/${S3_KEY})..." >&2
    if ! command -v curl >/dev/null 2>&1; then
        echo "Error: curl (>= 7.75 with --aws-sigv4) is required for the S3 mirror fallback" >&2
        exit 1
    fi
    MIRROR_URL="${MIRROR_ENDPOINT}/${MIRROR_BUCKET}/${S3_KEY}"
    if ! curl -fsSL --aws-sigv4 "aws:amz:${MIRROR_REGION}:s3" --user "${MIRROR_AK}:${MIRROR_SK}" --connect-timeout 5 --max-time 120 -o "$TMP_FILE" "$MIRROR_URL" || [ ! -s "$TMP_FILE" ]; then
        echo "Error: failed to download from S3 mirror (${MIRROR_URL})" >&2
        exit 1
    fi
fi

chmod 755 "$TMP_FILE"

mkdir -p "$INSTALL_DIR"

DEST="${INSTALL_DIR}/${BIN_NAME}"

if ! mv "$TMP_FILE" "$DEST"; then
    echo "Error: failed to install to ${DEST}" >&2
    rm -f "$TMP_FILE"
    exit 1
fi

echo "Installed ${BIN_NAME} to ${DEST}. Run '${BIN_NAME} --version' to confirm."

if [ "$IS_ROOT" -eq 1 ]; then
    echo "Next: run '${BIN_NAME} setup-server' to create the deploy user and restrict ${BIN_NAME} to the ${BIN_NAME} group."
fi

case ":${PATH}:" in
    *":${INSTALL_DIR}:"*)
        ;;
    *)
        echo "Note: ${INSTALL_DIR} is not on your PATH. Add it, e.g.:" >&2
        echo "  export PATH=\"${INSTALL_DIR}:\$PATH\"" >&2
        ;;
esac
