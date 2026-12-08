{
  description = "AREA: a software suite, inspired by IFTTT and Zapier";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    jj-vet = {
      url = "github:renman-ymd/jj-vet";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    {
      self,
      nixpkgs,
      jj-vet,
    }:
    let
      inherit (nixpkgs) lib;

      genSystems = lib.genAttrs [
        "x86_64-linux"
        "aarch64-darwin"
      ];

      get-pkgs =
        system:
        import nixpkgs {
          inherit system;
          overlays = [ jj-vet.overlays.default ];
          config = {
            allowUnfree = true;
            android_sdk.accept_license = true;
          };
        };

      forEachSystem = f: genSystems (system: f (get-pkgs system));
    in
    {
      formatter = forEachSystem (pkgs: pkgs.nixfmt-tree);

      devShells = forEachSystem (
        pkgs:
        import ./nix/shells.nix {
          inherit pkgs;
          formatter = self.formatter.${pkgs.stdenv.hostPlatform.system};
        }
      );

      checks = forEachSystem (pkgs: {
        setup =
          pkgs.runCommand "version"
            {
              nativeBuildInputs = [
                pkgs.jujutsu
                pkgs.nushell
                pkgs.jj-vet
              ];
            }
            ''
              jj --version
              printf "nu "; nu --version
              jj-vet --version
              touch $out
            '';
      });
    };

}
