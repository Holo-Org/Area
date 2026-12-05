# PROTOTYPE: an Android APK built through Nix

Throwaway code for the wayfinder ticket
[Does the Android APK build through Nix from a clean checkout?](https://github.com/Holo-Org/Area/issues/16).
It is not the mobile client. The verdict and the evidence are in the ticket's
resolution comment; this file only says how to run it again.

- `app/`: a bare Capacitor 8.6.3 app (`npx cap init` + `npx cap add android`,
  one static page). `app/android/` is the generated Gradle project, AGP 8.13.0.
- `apk.nix`: Gradle against the SDK from `androidenv.composeAndroidPackages`
  (platform 36, build-tools 35.0.0). npm dependencies come from
  `fetchNpmDeps`, Gradle dependencies from nixpkgs' MITM cache
  (`gradle.fetchDeps`, recorded in `deps.json`).
- `flake.nix`: `apk-debug`, `apk-release` (unsigned), `sign-release`, `emulator`
  (`androidenv.emulateApp`), and on `aarch64-darwin` a `linux-builder` VM.
- `flake.lock`: nixpkgs-unstable at `7687e73ff4391c39d61e37f5628756e47bfb0cdf`.

## Build

```sh
nix build .#apk-debug      # result/app-debug.apk
nix build .#apk-release    # result/app-release-unsigned.apk
```

The debug APK is signed with a debug key AGP generates afresh in every build,
so it is not reproducible and will not install over an earlier build. The
release APK is reproducible and unsigned. Sign it outside the build, so the key
never enters the Nix store:

```sh
KEYSTORE=path/to/release.jks KS_PASS=… nix run .#sign-release -- area-release.apk
```

## Run on an emulator

```sh
nix build .#emulator && ./result/bin/run-test-emulator
```

## Refresh `deps.json` after a Gradle dependency change

```sh
nix build .#apk-debug.mitmCache.updateScript && ./result
```

It must run from this directory: the script writes `./deps.json`.

## The Linux builder

On a Mac, `nix build .#linux-builder` gives a NixOS VM on Apple's
Virtualization framework, with the Nix sandbox on, `aarch64-linux` natively and
`x86_64-linux` through Rosetta. This prototype ran it without installing it as
a remote builder: a key generated with `ssh-keygen` into a `keys/` folder, then
`KEYS=$PWD/keys <run-builder>` (the script `create-builder` calls after
`add-keys`), then `ssh -p 31022 builder@127.0.0.1`.

Two things the VM needs that a real x86_64 Linux machine does not:

- On `x86_64-linux`, androidenv's build-tools also link 32-bit `ncurses5`
  (`pkgsi686Linux`), which is not in the binary cache. Rosetta runs only
  x86_64, so the VM emulates i686 with qemu-user, and the i686-linux binfmt
  magic has to be overridden (see `flake.nix`).
- Changing the VM's own configuration needs a Linux builder to build it: the
  running VM built the new image's `aarch64-linux` derivations, copied back
  with `nix copy`.

`aarch64-linux` does not build an APK: androidenv's Linux build-tools are
x86_64 binaries (`aapt2` included), so AGP cannot start `aapt2`.

CI ran in a throwaway workflow on `Holo-Org/playground`, branch
`area/nix-apk-prototype`; `ci/area-nix-apk.yml` is a copy of it. The emulator
screenshots are `emulator-darwin-arm64-api36.png` (this Mac) and
`emulator-linux-x86_64-api36.png` (the GitHub runner, with KVM).
