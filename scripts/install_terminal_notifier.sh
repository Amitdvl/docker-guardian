#!/bin/zsh
set -euo pipefail

dest_dir="${1:?destination directory required}"
version="${TERMINAL_NOTIFIER_VERSION:-2.0.0}"
url="https://github.com/julienXX/terminal-notifier/releases/download/v${version}/terminal-notifier.app.zip"
tmp_dir="$(mktemp -d)"
trap 'rm -rf "${tmp_dir}"' EXIT

mkdir -p "${dest_dir}"
curl -fsSL "${url}" -o "${tmp_dir}/terminal-notifier.zip"
unzip -q "${tmp_dir}/terminal-notifier.zip" -d "${tmp_dir}"
cp "${tmp_dir}/terminal-notifier.app/Contents/MacOS/terminal-notifier" "${dest_dir}/terminal-notifier"
chmod +x "${dest_dir}/terminal-notifier"
