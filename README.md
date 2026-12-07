# PROTOTYPE: the host refuses a closure the cache's key did not sign, and never builds

Throwaway code for the case
[Do we keep Nix instead of Docker Compose to build, run and deploy?](https://github.com/Holo-Org/Area/issues/56),
security scenario "the host refuses a release closure that the binary cache's
key did not sign, and never builds anything itself". The VM prototype in
the files of `prototype/release-rollback`, which this branch is based on, configure exactly that (`require-sigs = true`, one trusted
key, `max-jobs = 0`) but never shows a refusal. This one does. It is not the
deployment service. The verdict is in the case's resolution comment; this file
only says what is here and how to run it again.

- `run.sh`: plays CI, then plays the host, and writes `evidence/*.txt`. It
  needs only `nix` (Lix 2.95.4 was used) and writes only into a scratch
  directory (`WORK`, a fresh `mktemp -d` by default). It uses neither the
  system store, nor `/etc/nix`, nor the system daemon, and exits non-zero if a
  case does not behave as expected.
- `evidence/`: the run on the Mac (aarch64-darwin, macOS 26.5.2, Lix 2.95.4),
  paths under the scratch directory shown as `<work>`. `summary.txt` lists
  every case with `[ok]`. Only two harmless warnings are dropped from the
  output (GC roots, channel search path).

## What CI does

Three distinct derivations (a shell script writing one line), built in a
store of their own, then copied into a binary cache, `file://<work>/cache`:

| Path | Published | In the cache |
| --- | --- | --- |
| `area-release-a` | signed with key A (the team key) | `Sig: area-test-A-1:...` |
| `area-release-unsigned` | without a key | no `Sig` line |
| `area-release-b` | signed with key B (someone else's key) | `Sig: area-test-B-1:...` |

A fourth derivation, `area-release-unbuilt`, is never published: the host
would have to build it. The derivations are input-addressed on purpose, as a
NixOS system closure is; content-addressed paths need no signature at all
(`require-sigs` is documented as applying to "any non-content-addressed
path").

## What the host does

Settings, passed explicitly on every command and read from nothing else
(`NIX_CONF_DIR` points at a configuration that only enables `nix-command`):
`require-sigs = true`, `trusted-public-keys = <key A>`,
`substituters = <the cache>`, `max-jobs = 0`. The host pulls by store path,
`nix-store --realise <path>`, as `area-pull.sh` does. Each case gets a fresh
chroot store (`local?root=<work>/hosts/N`), so one case cannot hand a path to
the next.

| Case | Setting changed | Result |
| --- | --- | --- |
| R0 `a` | none | fetched |
| R1 unsigned | none | refused: `not signed by any of the keys in 'trusted-public-keys'` |
| R2 `b` | none | refused, same message |
| R3 unsigned, with A's `Sig` line pasted into its narinfo | none | refused, same message |
| R4 unsigned, `nix copy` | none | refused: `lacks a signature by a trusted key` |
| R5 `unbuilt` (not in the cache) | none | refused: `unable to start any build` |
| R6 `a`'s derivation | none | output fetched, nothing built |
| C1 unsigned | `require-sigs = false` | fetched |
| C2 `b` | trusted keys = A and B | fetched |
| C3, C4 `a` | trusted keys = B only, then none | refused |
| C5 `a` | no substituter | not fetched |
| C6 unsigned, `nix copy` | `--no-check-sigs` | accepted |
| C7 `unbuilt` | `max-jobs = 1` (chroot store) | build attempted, the platform refuses it |
| C8, C9 `unbuilt` | `max-jobs = 0`, then `1` (a store that can build) | refused, then built |

The refusal of a signature is a warning, not the error: `nix-store --realise`
prints `warning: ignoring substitute for ... as it's not signed by any of the
keys in 'trusted-public-keys'` and then fails with `error: build of '...'
failed`, because the path has no other source. A script that greps the final
error will not find the word "signature". With the derivation known to the
host (R1c) the same warning is followed by `unable to start any build`: the
signature check stops the fetch, and `max-jobs = 0` is what stops the host
from building the unsigned release itself. Both settings are needed.

## Trusted users

A daemon serves a host store, with the same settings in its `nix.conf`
(`nix daemon` needs the experimental feature `daemon-trust-override` to be
forced either way). One connection is forced untrusted, the other uses the
default trust with the calling user in `trusted-users`.

| Case | Untrusted | Trusted |
| --- | --- | --- |
| unsigned, `--realise` | refused | refused (the daemon's settings apply) |
| client sends `--option require-sigs false` | ignored, with a warning | no effect on a substitution (cause not investigated) |
| client sends `--option trusted-public-keys "A B"` | | `b` is fetched |
| `nix copy --no-check-sigs` of unsigned | refused | accepted |

So the check holds against a compromised cache for any caller. A trusted user
can widen the trusted keys and push unsigned paths in. Root can anyway. On the
real host, the account that runs the pull service should not be in
`trusted-users`, and `trusted-users` should hold nothing but `root`.

## Things that are particular to this run

- **No chroot build on Darwin.** `local?root=...` stores cannot build here
  (`building using a diverted store is not supported on this platform`), so CI
  builds in a plain store with a non-default store directory
  (`<work>/nixstore`), and the host is a chroot store that uses the same
  logical store directory. The store directory is part of every path's hash,
  hence the paths differ from a `/nix/store` run; the cache says so in its
  `nix-cache-info` (`StoreDir:`), and the host sets `store=` to match.
- **The `max-jobs` control** therefore comes in two parts: in the chroot host,
  `max-jobs = 1` turns the message from `unable to start any build` into the
  platform error, which shows the build was attempted. In a store that can
  build (C8, C9) the same derivation is refused with `max-jobs = 0` and built
  with `max-jobs = 1`.
- **Not tested**: a real NixOS host. The module options (`nix.settings.*`),
  `nixos-rebuild switch --store-path` and the pull service were not run; the
  VM test of `prototype/release-rollback` is where a refusal subtest would go. `builders`
  is empty by default, so `max-jobs = 0` also means no remote builds; setting
  `builders` would reopen that door.
- A trusted client's `--option require-sigs false` having no effect on a
  substitution was observed, not explained.

## Run

```sh
./run.sh                    # a few seconds; scratch directory under $TMPDIR
WORK=/some/dir ./run.sh     # or a directory of your choice
```

Delete the scratch directory afterwards; it holds the throwaway keys, the
cache and the stores. (The daemon socket path was 119 characters long in the
run kept here, above the usual 104-byte limit of a unix socket path on
macOS, and it worked.)
