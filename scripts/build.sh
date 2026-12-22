#!/usr/bin/env bash
set -euo pipefail

APP_NAME="mthan-vps"
CTL_NAME="mthanctl"
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="${DIST_DIR:-${ROOT_DIR}/public/dist}"
BINARY_PATH="${DIST_DIR}/${APP_NAME}"
CTL_BINARY_PATH="${DIST_DIR}/${CTL_NAME}"

GOOS="${GOOS:-linux}"
GOARCH="${GOARCH:-amd64}"
CGO_ENABLED="${CGO_ENABLED:-1}"
GO_BUILD_FLAGS="${GO_BUILD_FLAGS:--buildvcs=false}"
BUILD_CLIENT="${BUILD_CLIENT:-1}"

require_command() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "missing required command: $1" >&2
    exit 1
  fi
}

build_client() {
  if [[ "${BUILD_CLIENT}" != "1" ]]; then
    echo "Skipping React client build"
    return
  fi

  require_command npm
  echo "Building React client..."
  (
    cd "${ROOT_DIR}/client"
    if [[ -f package-lock.json ]]; then
      npm ci
    else
      npm install
    fi
    npm run build
  )
}

build_binaries() {
  require_command go
  mkdir -p "${DIST_DIR}"

  echo "Running Go tests..."
  (
    cd "${ROOT_DIR}"
    go test . ./routes/... ./services/...
  )

  echo "Building ${APP_NAME} (${GOOS}/${GOARCH})..."
  (
    cd "${ROOT_DIR}"
    GOOS="${GOOS}" GOARCH="${GOARCH}" CGO_ENABLED="${CGO_ENABLED}" \
      go build ${GO_BUILD_FLAGS} -o "${BINARY_PATH}" .
  )
  chmod 0755 "${BINARY_PATH}"

  echo "Building ${CTL_NAME} (${GOOS}/${GOARCH})..."
  (
    cd "${ROOT_DIR}"
    GOOS="${GOOS}" GOARCH="${GOARCH}" CGO_ENABLED="${CGO_ENABLED}" \
      go build ${GO_BUILD_FLAGS} -tags ctl -o "${CTL_BINARY_PATH}" .
  )
  chmod 0755 "${CTL_BINARY_PATH}"
}

main() {
  local build_time version
  build_time="$(date -u +'%Y-%m-%dT%H:%M:%SZ')"
  version="$(date -u +'%Y%m%d%H%M%S')"

  mkdir -p "${DIST_DIR}"
  echo "{\"version\":\"${version}\",\"buildTime\":\"${build_time}\"}" > "${DIST_DIR}/version.json"
  echo "{\"version\":\"${version}\",\"buildTime\":\"${build_time}\"}" > "${ROOT_DIR}/client/public/version.json"
  if [[ -d "${ROOT_DIR}/client/build" ]]; then
    echo "{\"version\":\"${version}\",\"buildTime\":\"${build_time}\"}" > "${ROOT_DIR}/client/build/version.json"
  fi

  build_client
  build_binaries

  echo "Build complete: ${BINARY_PATH}"
  echo "Build complete: ${CTL_BINARY_PATH}"
}

main "$@"
