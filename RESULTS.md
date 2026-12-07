# Results

Output of `go run ./cmd/bench`, unedited. The machine is a laptop (Apple M5, 10 cores, 32 GiB), not the
deployment host: the memory figures carry over, the times do not. See the README for how to rerun it.

## Environment

- `uname -a`: Darwin Renauds-MacBook-Air 25.5.0 Darwin Kernel Version 25.5.0: Tue Jun  9 22:28:17 PDT 2026; root:xnu-12377.121.10~1/RELEASE_ARM64_T8142 arm64
- CPU: Apple M5 | logical CPUs: 10 | RAM bytes: 34359738368
- go1.27.4 darwin/arm64
- golang.org/x/crypto v0.60.0
- run at 2026-12-07T14:15:23Z

## One hash: time and CPU

Median wall time of 15 sequential hashes in one process (GOMAXPROCS=10). CPU is user+system time of the process divided by the hashes, minus the same process with a one-SHA-256 baseline.

| Config | Note | Wall median (ms) | Wall min-max (ms) | CPU per hash (ms) | Peak RSS after the sequential hashes (MiB) |
|---|---|---:|---:|---:|---:|
| argon2id-m47104-t1-p1 | OWASP set 1 | 18.9 | 18.5-32.3 | 20.4 | 94.8 |
| argon2id-m19456-t2-p1 | OWASP set 2 | 14.6 | 14.3-16.1 | 14.8 | 40.4 |
| argon2id-m12288-t3-p1 | OWASP set 3 | 13.5 | 13.0-24.6 | 14.6 | 25.8 |
| argon2id-m9216-t4-p1 | OWASP set 4 | 13.1 | 13.0-13.5 | 13.3 | 20.6 |
| argon2id-m7168-t5-p1 | OWASP set 5 | 12.6 | 12.6-13.4 | 12.8 | 22.7 |
| argon2id-m65536-t3-p4 | RFC 9106 SECOND | 24.5 | 24.1-27.0 | 95.2 | 194.3 |
| argon2id-m2097152-t1-p4 | RFC 9106 FIRST | 471.1 | 330.3-1110.6 | 1576.9 | 5912.0 |
| bcrypt-cost10 | x/crypto/bcrypt | 44.4 | 44.3-44.7 | 44.3 | 0.2 |
| bcrypt-cost12 | x/crypto/bcrypt | 177.5 | 177.0-178.9 | 177.5 | 0.5 |
| scrypt-N131072-r8-p1 | OWASP scrypt set 1 | 141.4 | 139.9-145.7 | 142.0 | 258.4 |
| pbkdf2-sha256-600000 | OWASP PBKDF2 (FIPS) | 51.2 | 50.9-66.3 | 51.7 | 0.1 |

## Memory and how many hashes fit in a budget

Baseline process (one SHA-256): peak RSS 5.2 MiB. A child starts k hashes at once, one round, and exits; its peak RSS is read from the OS. "Per hash" is (RSS with 8 hashes - RSS with 1 hash) / 7, so it includes Go's heap overhead and not-yet-collected garbage. "Fit" is the largest k whose measured peak RSS stays within the budget, found by starting from (budget - baseline) / per hash and stepping down until the check passes.

| Config | Algorithm memory (MiB) | Peak RSS, 1 hash (MiB) | Per hash (MiB) | Fit in 1 GiB | Fit in 2 GiB |
|---|---:|---:|---:|---:|---:|
| argon2id-m47104-t1-p1 | 46 | 46.9 | 46.2 | 22 | 44 |
| argon2id-m19456-t2-p1 | 19 | 19.8 | 19.2 | 53 | 106 |
| argon2id-m12288-t3-p1 | 12 | 12.8 | 12.1 | 83 | 168 |
| argon2id-m9216-t4-p1 | 9 | 9.8 | 9.2 | 111 | 222 |
| argon2id-m7168-t5-p1 | 7 | 7.8 | 7.1 | 143 | 286 |
| argon2id-m65536-t3-p4 | 64 | 64.9 | 64.2 | 15 | 31 |
| argon2id-m2097152-t1-p4 | 2.05e+03 | 2051.7 | 2051.7 | 0 | 0 |
| bcrypt-cost10 | 0.004 | 0.2 | 0.2 | not memory-bound | not memory-bound |
| bcrypt-cost12 | 0.004 | 0.0 | 0.2 | not memory-bound | not memory-bound |
| scrypt-N131072-r8-p1 | 128 | 129.0 | 128.3 | 7 | 15 |
| pbkdf2-sha256-600000 | 0 | -0.1 | 0.2 | not memory-bound | not memory-bound |

## Burst of simultaneous sign-ins on few cores

k hashes start at the same moment; the figure is the time until the last one finishes (median of 5 rounds). GOMAXPROCS limits the threads Go runs, so it approximates a host with that many cores. It does not reproduce a slower core.

| Config | GOMAXPROCS | k=1 (ms) | k=4 (ms) | k=8 (ms) | k=16 (ms) |
|---|---:|---:|---:|---:|---:|
| argon2id-m19456-t2-p1 | 1 | 15 | 63 | 125 | 245 |
| argon2id-m19456-t2-p1 | 2 | 15 | 37 | 70 | 142 |
| argon2id-m19456-t2-p1 | 10 | 15 | 20 | 32 | 59 |
| argon2id-m47104-t1-p1 | 1 | 20 | 80 | 158 | 315 |
| argon2id-m47104-t1-p1 | 2 | 19 | 47 | 92 | 178 |
| argon2id-m47104-t1-p1 | 10 | 20 | 26 | 39 | 73 |
| argon2id-m65536-t3-p4 | 1 | 87 | 349 | 717 | 1424 |
| argon2id-m65536-t3-p4 | 2 | 45 | 184 | 366 | 733 |
| argon2id-m65536-t3-p4 | 10 | 25 | 73 | 144 | 274 |
| bcrypt-cost10 | 1 | 46 | 182 | 362 | 713 |
| bcrypt-cost10 | 2 | 44 | 96 | 184 | 367 |
| bcrypt-cost10 | 10 | 44 | 47 | 55 | 105 |
| bcrypt-cost12 | 1 | 179 | 710 | 1423 | 2842 |
| bcrypt-cost12 | 2 | 177 | 366 | 723 | 1440 |
| bcrypt-cost12 | 10 | 177 | 186 | 218 | 382 |

