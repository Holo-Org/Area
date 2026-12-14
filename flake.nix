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

      version = import ./nix/version.nix;
    in
    {
      formatter = forEachSystem (pkgs: pkgs.nixfmt-tree);

      packages = forEachSystem (
        pkgs:
        let
          server = pkgs.callPackage ./nix/server.nix { inherit version; };
          web = pkgs.callPackage ./nix/web.nix { inherit version; };
          apk = pkgs.callPackage ./nix/apk.nix { inherit version web; };
          area-db = pkgs.callPackage ./nix/database { };
          area = pkgs.callPackage ./nix/area.nix { inherit area-db server web; };
        in
        {
          inherit
            server
            web
            apk
            area
            area-db
            ;
          default = area;
        }
      );

      devShells = forEachSystem (
        pkgs:
        import ./nix/shells.nix {
          inherit pkgs;
          formatter = self.formatter.${pkgs.stdenv.hostPlatform.system};
        }
      );

      apps = forEachSystem (pkgs: {
        database = {
          type = "app";
          program = lib.getExe (pkgs.callPackage ./nix/database { });
          meta.description = "Start PostgreSQL 18 for this workspace and apply the migrations";
        };

        sign-apk = {
          type = "app";
          program = lib.getExe (
            pkgs.callPackage ./nix/sign-apk.nix {
              inherit (self.packages.${pkgs.stdenv.hostPlatform.system}) apk;
            }
          );
          meta.description = "Sign the AREA APK with the release key, outside the build";
        };
      });

      checks = forEachSystem (
        pkgs:
        let
          packages = self.packages.${pkgs.stdenv.hostPlatform.system};
        in
        jj-vet.lib.checks {
          inherit pkgs;
          src = jj-vet.lib.source ./.;
          stage = "flake";
          toolchain = self.devShells.${pkgs.stdenv.hostPlatform.system}.database;
        }
        // {
          inherit (packages) server web apk;

          schema = pkgs.callPackage ./nix/schema-check.nix { inherit (packages) server; };

          edge = pkgs.callPackage ./nix/edge-check.nix {
            inherit (packages) area-db server web;
          };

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
        }
      );
    };

}
