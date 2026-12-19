# rattle-sha256sum

Formally verified, zero-`unsafe`, static-PIE FIPS 180-4 SHA-256 CLI (`sha256sum`-compatible) built with [Anthropic Rattle](https://github.com/anthropics/rattle) (`-O3`, `whole_program = True`, commit `3237c14`).

Field notes, reproducible build logs, and follow-up experiments are posted first on X at [@quantum_ket](https://x.com/quantum_ket).

> **Status notice**: Rattle and AnTT are experimental, unmaintained, unaudited research previews with known soundness holes, not for production use. This repository is a technical benchmark and formal-verification experiment.

## Highlights

- **Formally proved core (`crate/sha256`)**: marked `#![total]` with zero `unsafe`, zero panics, zero external dependencies, and zero libc. All 12 loop invariants and termination measures (`compress_at`, `update`, `finalize`, `digest_to_hex`) are proved in AnTT (`crate/sha256/proofs/Invariants.antt`), including the streaming invariant `buf_len < 64` across arbitrary chunk sizes and FIPS 180-4 Section 5.1.1 padding boundaries (`0 / 55 / 56 / 63 / 64 / 65 / 128` bytes).
- **Verified `-O3` static-PIE binary (`crate/`)**: marked `#![never_panics]` and compiled end-to-end through Rattle's verified whole-program `-O3` backend (`verdict`) into a `113.3 KiB` stripped (`127.0 KiB` unstripped) statically linked Linux x86-64 ELF executable.
- **Byte-for-byte verified**: 0 diff against GNU `sha256sum`, Go `crypto/sha256`, and Python `hashlib` across all 5 official NIST FIPS 180-4 test vectors (including 1,000,000 x `'a'`), 20 padding/buffer boundary sizes (`0 B` through `1 MiB`, both stdin and file paths), and a `100 MiB` random file.
- **Same-machine benchmark highlights (Intel Xeon 2.80 GHz, AVX2, no SHA-NI)**:
  - **Peak RSS on 100 MiB**: `264 KiB` (`14.3x` lower than GNU `sha256sum`'s `3,768 KiB`, `7.2x` lower than Go's `1,900 KiB`, `54.0x` lower than Python's `14,264 KiB`).
  - **Cold startup (0 B stdin)**: `1.11 ms` (`2.0x` faster than GNU `sha256sum`'s `2.23 ms`, `22.2x` faster than Python's `24.62 ms`).
  - **100 MiB throughput**: `247.4 MiB/s` in pure formally verified scalar Rattle code (no assembly, no SIMD intrinsics), reaching `63.6%` of GNU `sha256sum`'s dynamically linked OpenSSL `libcrypto.so.3` AVX2 assembly (`388.9 MiB/s`) and `71.8%` of Go's hand-written AVX2 assembly (`344.6 MiB/s`).

See [BENCHMARK.md](BENCHMARK.md) for the full 4-way benchmark table, methodology, hardware flags, and raw JSON data.

## What Is Formally Verified (and What Is Not)

### Proved by Rattle + AnTT (`bazel build //rattle_sha256sum:rattle_sha256sum`)

1. **Memory & bounds safety across the entire binary**: every slice and array access in `compress_at` (zero-copy 64-byte block reader + 8-round unrolled loop), `update`, `finalize`, `digest_to_hex`, path validation (`is_valid_path`), and streaming I/O is statically proven in bounds.
2. **Buffer invariant (`buf_len < 64`)**: `Sha256::new` establishes `buf_len == 0`, `Sha256::update` preserves `buf_len < 64` across arbitrary streaming reads, and `Sha256::finalize` uses `buf_len < 64` to prove zero out-of-bounds access when appending `0x80`, zero-padding across single-block (`<= 55 B`) vs two-block (`56..63 B`) boundaries, and writing the 64-bit big-endian bit length.
3. **Proved termination of the cryptographic core (`#![total]`)**: every loop in `sha256` carries an explicit decreasing natural-number measure in `crate/sha256/proofs/Invariants.antt`.
4. **Zero panics (`#![never_panics]`)**: neither the CLI parser, file/stdin streaming loops, nor SHA-256 core can panic on any input.
5. **Verified `-O3` lowering (`verdict`)**: Rattle's optimizing backend proves semantics preservation from MIR to the emitted x86-64 machine code.

### Explicitly Not Claimed

- **Functional equivalence to an AnTT mathematical specification of SHA-256**: cryptographic output correctness is verified via NIST FIPS 180-4 unit tests (`7/7` passing) and 4-way differential testing across 26 test payloads (`0` diffs), not via a separate AnTT functional reference spec of FIPS 180-4.
- **Constant-time / side-channel resistance**: Rattle explicitly lists timing side channels and stack/heap aborts as out of scope in its threat model.
- **Compiler trusted base**: per Rattle's README, `build/rattle` links AnTT and musl and is unverified; Rattle is an unmaintained research preview.

## Repository Layout

```text
crate/
  BUILD.bazel                  # Verified -O3 whole_program rattle_binary target
  src/main.rt                  # #![never_panics] GNU-compatible streaming CLI
  specs/Lib.antt               # Path & IO spec imports
  proofs/Invariants.antt       # Streaming loop & path-validation invariants
  proofs/Lib.antt              # Proof discharges for File::read & is_valid_path
  sha256/
    BUILD.bazel                # Verified #![total] rattle_library + NIST unit tests
    src/constants.rt           # FIPS 180-4 IV & round keys derived from first 64 primes
    src/lib.rt                 # Pure scalar 8-round unrolled SHA-256 + NIST tests
    proofs/Invariants.antt     # All 12 loop invariants & termination measures
    proofs/Lib.antt            # Auto tactic configuration
bench/
  benchmark_raw.json           # Raw multi-run timings, RSS, binary sizes, and CPU flags
  go_sha256sum.go              # Go crypto/sha256 competitor (64 KiB streaming buffer)
  py_sha256sum.py              # Python hashlib competitor (64 KiB streaming buffer)
bin/
  rattle-sha256sum-linux-x86_64
  rattle-sha256sum-linux-x86_64.stripped
```

## Usage (Linux x86-64)

```sh
./bin/rattle-sha256sum-linux-x86_64.stripped --version
echo -n "abc" | ./bin/rattle-sha256sum-linux-x86_64.stripped
./bin/rattle-sha256sum-linux-x86_64.stripped file1.bin file2.bin
```

## Building from Source

1. Bootstrap `anthropics/rattle` at commit `3237c14` on x86-64 Linux with AVX2 (`./bootstrap.sh` took `4h 08m 34s` on 12 vCPU Intel Xeon 2.80 GHz / 64 GiB RAM, producing byte-identical Stage 4 and Stage 5 `build/rattle` with SHA-256 `f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0`).
2. Copy `crate/` to `rattle/rattle_sha256sum/` inside the bootstrapped checkout.
3. Run NIST unit tests and build the verified `-O3` binary:

```sh
cd rattle/rattle
bazel test --test_output=all //rattle_sha256sum/sha256:sha256_test
bazel build //rattle_sha256sum:rattle_sha256sum
```

## Ongoing Notes

Live field notes, benchmarks, and follow-up cryptography and formal verification experiments are posted first on X at [@quantum_ket](https://x.com/quantum_ket).

## License

Apache-2.0.
