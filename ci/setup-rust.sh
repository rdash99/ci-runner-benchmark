#!/usr/bin/env bash
# Makes the toolchain in rust/rust-toolchain.toml available, installing
# rustup first if the runner doesn't have it. Cargo's registry goes to a
# job-local CARGO_HOME so the cache step controls what is warm.
set -euo pipefail
if ! command -v rustup >/dev/null 2>&1; then
  echo "rustup not found: installing it"
  case "$(uname -s)" in
    MINGW* | MSYS* | CYGWIN*)
      curl -sSfL -o "$RUNNER_TEMP/rustup-init.exe" \
        https://static.rust-lang.org/rustup/dist/x86_64-pc-windows-msvc/rustup-init.exe
      "$RUNNER_TEMP/rustup-init.exe" -y --profile minimal --default-toolchain none --no-modify-path ;;
    *)
      curl -sSf https://sh.rustup.rs | sh -s -- -y --profile minimal --default-toolchain none --no-modify-path ;;
  esac
  export PATH="$HOME/.cargo/bin:$PATH"
  echo "$HOME/.cargo/bin" >> "$GITHUB_PATH"
fi
cargo_home="$GITHUB_WORKSPACE/.bench-cache/cargo"
mkdir -p "$cargo_home"
echo "CARGO_HOME=$cargo_home" >> "$GITHUB_ENV"
cd rust
rustup toolchain install stable --profile minimal --no-self-update
rustup --version
cargo --version
