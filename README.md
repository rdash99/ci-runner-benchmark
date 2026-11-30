# ci-runner-benchmark

A small, self-contained Go and Rust workload for timing CI runners, run here
on GitHub-hosted runners across Linux (x64 and arm64), Windows and macOS.

## The workload

**Go leg** (`go.mod`, `internal/`, `cmd/`):

- a module with a handful of real dependencies (klauspost/compress, xxhash,
  x/sync, x/text, yaml.v3, testify, go-cmp), so module download and caching
  matter;
- about 800 tests across seven packages: compression round trips, varints, a
  Merkle tree, content-defined chunking, graph algorithms, number theory,
  a key-value store with a write-ahead log, and a YAML config loader;
- `go vet` and a build of every package;
- `cmd/cpubench`: a fixed CPU-bound run of zstd, gzip and s2 compression
  over 64 MiB, SHA-256, xxhash and CRC32C hashing, a matrix multiply and a
  prime sieve.

**Rust leg** (`rust/`): a small crate using flate2, sha2, crc32fast and
serde_json, with about 35 tests and its own CPU run. It builds with the
stable toolchain (`rust/rust-toolchain.toml`), installed through rustup.

## What gets measured

Each job writes a timestamp at every phase boundary and finishes with a
job summary and one `BENCH_RESULT {...}` JSON line in its log:

| phase | what it covers |
|---|---|
| `checkout` | first step to checked-out sources |
| `setup` | installing or selecting the Go / Rust toolchain |
| `cache_restore` | `actions/cache/restore` (skipped in cold runs) |
| `deps` | `go mod download` / `cargo fetch` |
| `build` | `go vet` + `go build` / `cargo build --release` |
| `test` | `go test -count=1` / `cargo test --release` |
| `cpu_bench` | the CPU-bound run |
| `cache_save` | `actions/cache/save` |
| **total** | first step to last |

The summary also records the CPU model, logical CPU count and memory.
Job-level queue time and wall-clock time come from the API
(`scripts/collect.py`).

Caches live in job-local directories (`.bench-cache/`), and only
`actions/cache` moves them between runs. A **cold** run skips every restore; a **warm** run restores what the
previous run of the same series saved. A series is one cold run followed by
two warm runs:

```bash
scripts/run-series.sh my-series      # cold, warm, warm on GitHub-hosted runners
scripts/collect.py <run ids...> > results.jsonl
```

## Runners

| target | runner |
|---|---|
| linux-x64 | `ubuntu-latest` |
| linux-arm64 | `ubuntu-24.04-arm` |
| windows-x64 | `windows-latest` |
| macos-arm64 | `macos-latest` |

The workflow runs on every push to `main` and on manual runs.

## Security

- The workflow has no `pull_request` or `pull_request_target` trigger.
- The workflow token is read-only (`permissions: contents: read`), and
  checkout doesn't persist credentials.
- Every action is a GitHub-owned action pinned to a commit SHA.
- In the repository settings, workflow runs from all outside collaborators
  need approval, and only GitHub-owned, SHA-pinned actions may run.

## Licence

MIT, see [LICENSE](LICENSE).
