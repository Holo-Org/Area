# PROTOTYPE: a failed post-deployment check rolls the host back by itself

Throwaway code for the wayfinder ticket
[Does a failed post-deployment check bring back the previous NixOS generation without human action?](https://github.com/Holo-Org/Area/issues/42).
It is not the deployment service. The verdict and the evidence are in the
ticket's resolution comment; this file only says what is here and how to run
it again.

- `test.nix`: the NixOS VM test. Two machines: `cache` serves a binary cache
  signed with a test key and a `desired-release` pointer over HTTP (standing
  in for the S3 bucket and the GitHub Release); `host` has `max-jobs = 0`,
  trusts only the test key, and runs the pull service. The test script only
  plays CI: it publishes the closures and moves the pointer.
- `host.nix`: what every release of the host carries (PostgreSQL, the pull
  service and its 5-second timer), plus the releases themselves, built with
  `extendModules` and exposed as `system.build.releases` so that they stay
  out of the host's own closure.
- `pull/area-pull.sh`: the pull service. Read the pointer, `nix-store
  --realise`, `nixos-rebuild switch --store-path`, run the check, switch back
  on failure, and remember the failed store path so it is not retried.
- `stub/area_stub.py`: a Python stub of the server. It answers
  `{ version { tag commit storePath } }` and `{ workflowCount }` (one
  `SELECT count(*)` in a read-only transaction). It is not a GraphQL server.
- `keys/`: a binary-cache key pair generated for this test only. It signs
  nothing else and is not the team key.
- `ci/area-release-rollback.yml`: copy of the throwaway workflow that ran the
  test on GitHub's x86_64 runner with KVM, on `Holo-Org/playground`, branch
  `area/release-rollback-prototype`.
- `evidence/`: the passing runs, trimmed to the subtests, the pull service's
  own lines and the state the test prints after each step, on the Mac
  (`aarch64-darwin.txt`) and on the GitHub runner (`x86_64-linux.txt`).
- `flake.lock`: nixpkgs-unstable at `0239e8531fa85b5e6c75eb4bac462c20a9aae230`.

## The releases the test publishes

| Release | What is wrong | Check fails on |
| --- | --- | --- |
| v1 | nothing | |
| v2 | built from a stale checkout: reports v1's commit | the commit |
| v3 | wrong database name | the read-only query |
| v4 | nothing; used for the `--realise` side check | |

The test runs the pull service in two rollback modes, chosen by a file the
test writes: `generation` (`nixos-rebuild switch --rollback --no-reexec`, the
research's sketch) and `store-path` (`nixos-rebuild switch --store-path` with
the system recorded before the switch).

Two settings exist only because this is a test VM: `system.switch.enable`
(test machines leave `switch-to-configuration` out by default) and
`boot.loader.grub.enable = false` (the VM boots its kernel directly, and
`grub-install` refuses to run in it).

## Run

On x86_64-linux or aarch64-linux with KVM:

```sh
nix build -L .#checks.x86_64-linux.rollback
```

The test prints a `STATE after …` block after each step: the running
release, the system profile's generations, the stub's state and the releases
marked as failed. `nix log` on the result shows it again.

On a Mac (aarch64-darwin), the test driver runs QEMU on the Mac and the
machines are aarch64-linux, so a Linux builder is needed. Without a
configured one, start nixpkgs' `darwin.linux-builder` for the run only:

```sh
nix build .#linux-builder -o builder
mkdir -p keys-builder && ssh-keygen -q -t ed25519 -N '' -f keys-builder/builder_ed25519
KEYS=$PWD/keys-builder builder/bin/create-builder   # or run-builder, see below
```

`create-builder` first runs `add-keys`, which installs the key into
`/etc/nix` with `sudo`; the prototype skipped that and called the
`run-builder` script that `create-builder` calls, with the same `KEYS`. Then
pass the builder for one command:

```sh
echo "ssh-ng://builder@127.0.0.1?port=31022 aarch64-linux $PWD/keys-builder/builder_ed25519 1 1 kvm,nixos-test,big-parallel,benchmark - $(ssh-keyscan -p 31022 127.0.0.1 2>/dev/null | grep ed25519 | cut -d' ' -f2- | base64)" > machines
nix build -L .#checks.aarch64-darwin.rollback --builders @$PWD/machines --option builders-use-substitutes true
```

Lix 2.95 does not accept `host:port` in an `ssh-ng://` URL; `?port=` works.
