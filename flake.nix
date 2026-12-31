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

      # What a NixOS system runs. The virtual machine is aarch64-linux on a Mac, so
      # this covers more systems than `packages` does.
      servicesFor =
        system:
        let
          pkgs = get-pkgs system;
        in
        {
          server = pkgs.callPackage ./nix/server.nix { inherit version; };
          web = pkgs.callPackage ./nix/web.nix { inherit version; };
        };

      vmFor =
        pkgs:
        (lib.nixosSystem {
          modules = [
            self.nixosModules.default
            ./nix/nixos/vm.nix
            {
              nixpkgs.hostPlatform = lib.replaceString "darwin" "linux" pkgs.stdenv.hostPlatform.system;
              virtualisation.host.pkgs = pkgs;
            }
          ];
        }).config.system.build.vm;
    in
    {
      formatter = forEachSystem (pkgs: pkgs.nixfmt-tree);

      nixosModules.default = lib.modules.importApply ./nix/nixos/module.nix {
        packagesFor = servicesFor;
      };

      packages = forEachSystem (
        pkgs:
        let
          inherit (servicesFor pkgs.stdenv.hostPlatform.system) server web;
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

        vm = {
          type = "app";
          program = lib.getExe (pkgs.callPackage ./nix/nixos/run-vm.nix { vm = vmFor pkgs; });
          meta.description = "Boot AREA in a NixOS virtual machine";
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
        // lib.optionalAttrs pkgs.stdenv.hostPlatform.isLinux {
          nixos = pkgs.testers.runNixOSTest {
            imports = [ ./nix/nixos/test.nix ];
            node.specialArgs.area = self.nixosModules.default;
          };
        }
      );
    };

}
