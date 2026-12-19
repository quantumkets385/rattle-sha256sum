# Benchmark Report: `rattle-sha256sum` (-O3) vs GNU `sha256sum` vs Go vs Python

All measurements were collected on the exact same Linux x86-64 virtual machine immediately after bootstrapping `anthropics/rattle` at commit `3237c1496bb7566637d2bacf51c67d8c984d4e56`. Raw JSON output is preserved in [bench/benchmark_raw.json](bench/benchmark_raw.json).

## Hardware & Toolchain Environment

| Field | Value |
| --- | --- |
| Machine | GCP `n2-custom-12-65536` (`12` vCPU, `62 GiB` RAM, `120 GB` SSD) |
| CPU | `Intel(R) Xeon(R) CPU @ 2.80GHz` (Cascade Lake) |
| Relevant CPU Flags | `aes`, `avx2`, `avx512f`, `avx512bw`, `avx512vl`, `bmi2` |
| Hardware SHA-NI (`sha_ni`) | **Absent** (no CPU SHA-256 instruction acceleration on this host) |
| Kernel | Linux `7.0.0-1021-gcp` (Ubuntu 24.04 LTS x86-64) |
| Rattle Bootstrap | `4h 08m 34s` (Stages 0-5; Stage 4 == Stage 5 SHA-256 `f33002fb...5747e0`) |
| GNU `sha256sum` | `GNU coreutils 9.4` (dynamically linked to `libc.so.6` + OpenSSL `libcrypto.so.3` AVX2 asm) |
| Go | `go1.22.2 linux/amd64` (`crypto/sha256` uses `sha256block_amd64.s` AVX2 asm) |
| Python | `Python 3.12.3` (`hashlib` calls OpenSSL `libcrypto.so.3` AVX2 asm) |

> **Important fairness note (Scalar vs AVX2 Assembly)**: `rattle-sha256sum` is pure formally verified scalar Rattle code (zero assembly, zero SIMD intrinsics, zero `unsafe`). On this host, GNU `sha256sum`, Go `crypto/sha256`, and Python `hashlib` all dispatch to hand-written x86-64 AVX2 assembly (`libcrypto.so.3` or `sha256block_amd64.s`), while hardware `sha_ni` is absent. (Note: `go1.22.2` still includes `sha256block_amd64.s` even with `-tags=purego`, verified via `go list -tags=purego -f '{{.SFiles}}' crypto/sha256`.)

## 4-Way Same-Machine Benchmark Results

Methodology: 2 warmup runs per workload (page cache warm), then median wall time across `25` runs (empty stdin cold startup), `15` runs (`1 MiB` random file), and `7` runs (`100 MiB` random file). Peak resident memory (`VmRSS`) measured via `/usr/bin/time -f "RSS=%M"`. Every tool used a `64 KiB` streaming read buffer (GNU `sha256sum` uses its default coreutils buffer).

| Implementation | Binary (unstripped / stripped) | Peak RSS (100 MiB) | Cold Startup (0 B) | 1 MiB (median) | 100 MiB (median) | 100 MiB Throughput |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| **`rattle-sha256sum` (`-O3` verified scalar)** | `127.0 KiB` / **`113.3 KiB`** (static-PIE) | **`264 KiB`** | **`1.11 ms`** | `5.52 ms` (`181.0 MiB/s`) | `404.2 ms` | **`247.4 MiB/s`** |
| **GNU `sha256sum`** (coreutils 9.4 + OpenSSL AVX2) | `38.4 KiB` (dynamic + `libcrypto.so.3`) | `3,768 KiB` | `2.23 ms` | `5.03 ms` (`198.9 MiB/s`) | `257.1 ms` | `388.9 MiB/s` |
| **Go `crypto/sha256`** (`go1.22.2` AVX2 asm) | `1,966.7 KiB` / `1,288.1 KiB` | `1,900 KiB` | `2.04 ms` | `5.26 ms` (`189.9 MiB/s`) | `290.2 ms` | `344.6 MiB/s` |
| **Python 3.12 `hashlib`** (OpenSSL AVX2) | CPython runtime | `14,264 KiB` | `24.62 ms` | `26.87 ms` (`37.2 MiB/s`) | `280.3 ms` | `356.8 MiB/s` |

## Key Observations

1. **Memory footprint (`264 KiB` RSS)**: Because Rattle emits a static-PIE zero-libc binary without a garbage collector or dynamic OpenSSL initialization, `rattle-sha256sum` streams `100 MiB` in `264 KiB` peak RSS (`14.3x` less memory than GNU `sha256sum`, `7.2x` less than Go, and `54.0x` less than Python).
2. **Cold startup (`1.11 ms`)**: For small files and stdin checks, zero dynamic-linker overhead makes `rattle-sha256sum` `2.0x` faster to start than GNU `sha256sum` (`2.23 ms`) and `1.8x` faster than Go (`2.04 ms`), keeping `1 MiB` total wall time (`5.52 ms`) within `10%` of GNU `sha256sum` (`5.03 ms`).
3. **Binary size (`113.3 KiB` stripped static-PIE)**: Self-contained with zero shared libraries (`ldd` reports `statically linked`), `11.4x` smaller than stripped Go (`1,288.1 KiB`). GNU `sha256sum` is `38.4 KiB` on disk only because it dynamically links `libc.so.6` and `libcrypto.so.3` (multi-megabyte shared libraries).
4. **Verified `-O3` scalar optimization impact**: Eliminating the per-block 64-byte stack copy (`compress_at` direct zero-copy slice read) and unrolling 8 rounds per iteration (eliminating register shuffles across `a..h`) lifted verified `-O3` 100 MiB throughput from `~213 MiB/s` (`470 ms`) to `247.4 MiB/s` (`404.2 ms`, `+16%`), while remaining 100% `#![total]` proved with zero `unsafe`.
5. **Userland SHA-256 vector intrinsics note**: `anthropics/rattle` includes internal compiler backend ops `VectorOp::Sha256Rounds` and `VectorOp::Sha256Schedule` (`compiler/backend/codegen/baseline/src/vector/sha256.rt`), but `library/core` does not expose a public userland wrapper for them in commit `3237c14`.

## Correctness Verification Summary

- **Unit tests (`bazel test //rattle_sha256sum/sha256:sha256_test`)**: `7/7` passed (`nist_empty`, `nist_abc`, `nist_448bit_56bytes`, `nist_896bit_112bytes`, `nist_one_million_a`, `block_boundaries_55_56_63_64_65_128`, `streaming_chunked_matches_oneshot`).
- **4-way differential verification**: `0` diffs across all 5 NIST FIPS 180-4 vectors, 20 boundary sizes (`0, 1, 54, 55, 56, 57, 62, 63, 64, 65, 119, 120, 127, 128, 129, 4096, 65535, 65536, 65537, 1048576` bytes, tested on both stdin and files), CLI edge cases (`--version`, `--help`, multi-file, missing file exit `1`, unknown flag exit `2`), and `100 MiB` random data (`0b3e9262f69734e0e3da997ab5f4fa6e48a03101d35e50c4c4c89a89f1e990bb`).
- **Binary artifacts SHA-256**:
  - Unstripped (`130,072 B`): `7e40f9d2e1ffb3a6f0b4421f12254a3f6b17f093eaf1136b6b1a8bc50e431973`
  - Stripped (`116,040 B`): `febeea34819e41cd620ae8292137cafc4351e42ba0427d247b8e200802d37ed8`

Field notes & follow-up benchmarks: [@quantum_ket](https://x.com/quantum_ket).
