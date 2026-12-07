Scratch project for [`password-hashing.md`](password-hashing.md),
which answers [How are local account passwords hashed, and how is sign-in limited?](https://github.com/Holo-Org/Area/issues/74).
Throwaway: it answers a question, and the server will not import it.

| Folder | What it is |
| --- | --- |
| `cmd/bench/` | Measures the time, CPU time and peak memory of one hash for Argon2id (the five OWASP sets and the two RFC 9106 sets), bcrypt (cost 10 and 12), scrypt and PBKDF2, and how many hashes fit in 1 GiB and 2 GiB |
| `passwordhash/` | About 190 lines and their tests: PHC string encoding, constant-time verify, rehash flag, optional HMAC pepper, and the password length and blocklist rules |

[`RESULTS.md`](RESULTS.md) holds the output of the last run, with the machine it ran on.

## Rerun

Go 1.26 or later is needed (`golang.org/x/crypto` v0.60.0 requires it). Without Go installed:

```
nix shell nixpkgs#go -c go test ./...                  # the passwordhash tests, a few seconds
nix shell nixpkgs#go -c go run ./cmd/bench > RESULTS.md  # about 4 minutes, uses up to 2 GiB of RAM
```

Run it on the machine whose numbers you want: the host, not a laptop. The program prints `uname -a`,
the CPU and the Go and `x/crypto` versions at the top of its output. `-reps N` changes the number of
sequential hashes per timing (default 15).

## How the measurements work

- **Peak memory** is `ru_maxrss` of a child process (the benchmark starts itself again), minus the same
  figure for a child that computes one SHA-256. It is the operating system's number, not Go's
  accounting, so it includes the Go runtime's overhead and garbage not yet collected. macOS reports the
  figure in bytes and Linux in KiB; the program converts.
- **How many fit** starts k hashes at the same moment in one child and checks the child's peak memory
  against the budget. It starts from `(budget - baseline) / per-hash` and lowers k until the check passes.
- **Few cores** uses `GOMAXPROCS`. That limits the threads Go runs, so it approximates a host with fewer
  cores. It does not reproduce a slower core, a smaller cache or a noisy neighbour.
