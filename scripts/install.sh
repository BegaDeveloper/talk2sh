#!/usr/bin/env sh
set -eu

REPO="${REPO:-BegaDeveloper/talk2sh}"
VERSION="${VERSION:-latest}"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"

detect_platform() {
  os="$(uname -s | tr '[:upper:]' '[:lower:]')"
  arch="$(uname -m)"
  case "${arch}" in
    x86_64) arch="amd64" ;;
    arm64|aarch64) arch="arm64" ;;
    *) echo "unsupported architecture: ${arch}" >&2; exit 1 ;;
  esac
  echo "${os}_${arch}"
}

download_url() {
  platform="$(detect_platform)"
  if [ "${VERSION}" = "latest" ]; then
    tag="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | sed -n 's/.*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p' | head -n1)"
  else
    tag="${VERSION}"
  fi
  if [ -z "${tag}" ]; then
    echo "unable to resolve release tag" >&2
    exit 1
  fi
  echo "https://github.com/${REPO}/releases/download/${tag}/talk2sh_${tag#v}_${platform}.tar.gz"
}

tmp_dir="$(mktemp -d)"
cleanup() { rm -rf "${tmp_dir}"; }
trap cleanup EXIT INT TERM

url="$(download_url)"
echo "Downloading ${url}"
curl -fsSL "${url}" -o "${tmp_dir}/talk2sh.tar.gz"
tar -xzf "${tmp_dir}/talk2sh.tar.gz" -C "${tmp_dir}"

chmod +x "${tmp_dir}/talk2sh"
echo "Installing to ${INSTALL_DIR}"
mkdir -p "${INSTALL_DIR}"
cp "${tmp_dir}/talk2sh" "${INSTALL_DIR}/talk2sh"

echo "Installed: ${INSTALL_DIR}/talk2sh"
