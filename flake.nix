{
  description = "PROTOTYPE: a failed post-deployment check rolls the host back by itself";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
      forAll = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      # On aarch64-darwin the test driver runs QEMU on the Mac and the
      # machines are aarch64-linux, built by a Linux builder (see README.md).
      checks = forAll (pkgs: {
        rollback = pkgs.testers.runNixOSTest ./test.nix;
      });

      packages.aarch64-darwin.linux-builder = nixpkgs.legacyPackages.aarch64-darwin.darwin.linux-builder;
    };
}
