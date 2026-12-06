{
  description = "PROTOTYPE, throwaway (Holo-Org/Area#35): how does the OIDC sign-in return to the Android app?";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs =
    { self, nixpkgs }:
    let
      lib = nixpkgs.lib;
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
      pkgsFor =
        system:
        import nixpkgs {
          inherit system;
          config = {
            # The Android SDK is unfree, and its licence must be accepted explicitly.
            allowUnfree = true;
            android_sdk.accept_license = true;
          };
        };
      forAll = f: lib.genAttrs systems (system: f system (pkgsFor system));
    in
    {
      packages = forAll (
        system: pkgs:
        {
          default = self.packages.${system}.apk-debug;
          apk-debug = pkgs.callPackage ./apk.nix { buildType = "debug"; };
          apk-release = pkgs.callPackage ./apk.nix { buildType = "release"; };
          # Boots an emulator, installs the debug APK and starts it.
          emulator = pkgs.androidenv.emulateApp {
            name = "emulate-area-nix-apk";
            platformVersion = "36";
            abiVersion = if pkgs.stdenv.hostPlatform.isAarch64 then "arm64-v8a" else "x86_64";
            systemImageType = "google_apis";
            app = self.packages.${system}.apk-debug;
            package = "eu.holo.area.nixapk";
            activity = ".MainActivity";
          };
          # Signs the reproducible unsigned release APK outside the build, so
          # the key never enters the world-readable Nix store.
          sign-release = pkgs.writeShellApplication {
            name = "sign-release";
            runtimeInputs = [ pkgs.jdk21 ];
            text = ''
              : "''${KEYSTORE:?path to the signing keystore}" "''${KS_PASS:?keystore password}"
              out="''${1:-area-release.apk}"
              ${self.packages.${system}.apk-release.sdk}/build-tools/35.0.0/apksigner sign \
                --ks "$KEYSTORE" --ks-pass env:KS_PASS \
                --out "$out" ${self.packages.${system}.apk-release}/app-release-unsigned.apk
              ${self.packages.${system}.apk-release.sdk}/build-tools/35.0.0/apksigner verify --print-certs "$out"
            '';
          };
        }
        // lib.optionalAttrs (system == "aarch64-darwin") {
          # A Linux builder VM (aarch64-linux natively, x86_64-linux through
          # Rosetta) with the Nix sandbox on. See README.md.
          linux-builder = pkgs.darwin.linux-builder-vz.override {
            modules = [
              {
                virtualisation.darwin-builder.diskSize = 120 * 1024;
                virtualisation.darwin-builder.memorySize = 16 * 1024;
                virtualisation.cores = 8;
                virtualisation.vz.idleTimeout = null;
                # Rosetta runs x86_64 only. androidenv's x86_64-linux
                # build-tools also link 32-bit ncurses5, which is not in the
                # binary cache, so i686 has to build here, under qemu-user.
                boot.binfmt.emulatedSystems = [ "i686-linux" ];
                # nixpkgs' i686-linux magic matches e_machine 6 (EM_486), but
                # i686 binaries carry 3 (EM_386), so nothing matched. Use the
                # i386-linux magic instead.
                boot.binfmt.registrations.i686-linux.magicOrExtension = lib.mkForce ''\x7fELF\x01\x01\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00\x02\x00\x03\x00'';
              }
            ];
          };
        }
      );
    };
}
