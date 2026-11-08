#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
QUALITY_DIR="$ROOT/.quality"
BIN_DIR="$QUALITY_DIR/bin"
mkdir -p "$QUALITY_DIR"
TMP_DIR="$(mktemp -d "$QUALITY_DIR/.bootstrap.XXXXXX")"
trap 'rm -rf "$TMP_DIR"' EXIT

fail() {
  printf 'quality-tools: %s\n' "$*" >&2
  exit 1
}

sha256() {
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  elif command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  else
    fail 'install shasum or sha256sum to verify tool archives'
  fi
}

case "$(uname -s):$(uname -m)" in
  Darwin:arm64|Darwin:aarch64)
    poly_asset='poly-crap-aarch64-apple-darwin.tar.xz'
    poly_sha='a5cd86522726111cd5b4cc5363bb4d42612464a69057a0dd01afb30fe923a988'
    gremlins_asset='gremlins_0.6.0_darwin_arm64.tar.gz'
    gremlins_sha='90de858ffad3eea5018e41cdf28747b7003966684b9420f4605eb10bdad0c301'
    ;;
  Darwin:x86_64|Darwin:amd64)
    poly_asset='poly-crap-x86_64-apple-darwin.tar.xz'
    poly_sha='881e816092042f79376314cb24c22e46236216385baf26d89ffa17bb74896f2c'
    gremlins_asset='gremlins_0.6.0_darwin_amd64.tar.gz'
    gremlins_sha='6b00937bb51a9ac994371b9835572320f1f26f4e3ffce7b212b8b85afa0a12ae'
    ;;
  Linux:aarch64|Linux:arm64)
    poly_asset='poly-crap-aarch64-unknown-linux-gnu.tar.xz'
    poly_sha='f11896890ac86183c318bd9f484e7c265110c1a7ecfcf6130e25920219966be2'
    gremlins_asset='gremlins_0.6.0_linux_arm64.tar.gz'
    gremlins_sha='686542674e54559afb7e86d6994d342c19a856cfd970c315748989537936664c'
    ;;
  Linux:x86_64|Linux:amd64)
    poly_asset='poly-crap-x86_64-unknown-linux-gnu.tar.xz'
    poly_sha='e4300277036acf1dac2ea7a9456a520a04f10fd21d88a1506303326d1e9ad920'
    gremlins_asset='gremlins_0.6.0_linux_amd64.tar.gz'
    gremlins_sha='b02a42e47935f891c9a411d68c07e211c7082609e79c2435b67c85ee9658c538'
    ;;
  *) fail "unsupported platform: $(uname -s) $(uname -m)" ;;
esac

install_verified() {
  local name="$1" version="$2" url="$3" expected="$4" archive="$5" extract="$6" suffix="$7"
  local target="$BIN_DIR/$name-$version" candidate actual
  mkdir -p "$extract" "$BIN_DIR"
  curl --fail --location --silent --show-error "$url" --output "$archive"
  actual="$(sha256 "$archive")"
  [[ "$actual" == "$expected" ]] || fail "$name archive checksum mismatch: expected $expected, got $actual"
  case "$suffix" in
    xz) tar -xJf "$archive" -C "$extract" ;;
    gz) tar -xzf "$archive" -C "$extract" ;;
    *) fail "unsupported archive type: $suffix" ;;
  esac
  candidate="$(find "$extract" -type f -name "$name" -print -quit)"
  [[ -n "$candidate" ]] || fail "$name executable not found in verified archive"
  chmod 0755 "$candidate"
  "$candidate" --version | grep -F "$version" >/dev/null || fail "unexpected $name version in verified archive"
  if [[ -e "$target" ]]; then
    if cmp -s "$candidate" "$target"; then
      printf '%s %s already installed and matches the verified release\n' "$name" "$version"
      return
    fi
    fail "preserving existing $target because it differs from the verified release; inspect it before replacing"
  fi
  install -m 0755 "$candidate" "$target"
  printf 'installed %s %s\n' "$name" "$version"
}

install_verified poly-crap 0.8.2 \
  "https://github.com/drew-simmons/poly-crap/releases/download/v0.8.2/$poly_asset" \
  "$poly_sha" "$TMP_DIR/$poly_asset" "$TMP_DIR/poly-crap" xz
install_verified gremlins 0.6.0 \
  "https://github.com/go-gremlins/gremlins/releases/download/v0.6.0/$gremlins_asset" \
  "$gremlins_sha" "$TMP_DIR/$gremlins_asset" "$TMP_DIR/gremlins" gz
