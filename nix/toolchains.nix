{ pkgs }:
let
  inherit (pkgs)
    go
    sqlc
    goose
    postgresql_18
    mailpit
    nodejs
    jdk21
    gradle
    golangci-lint
    nixfmt
    importNpmLock
    nodejs_24
    ;

  android = pkgs.callPackage ./android.nix { };
  androidHome = "${android.sdk}/libexec/android-sdk";

  area-db = pkgs.callPackage ./database { };
in
{
  server.packages = [
    go
    sqlc
  ];

  database = {
    packages = [
      postgresql_18
      goose
      mailpit
      area-db
    ];

    shellHook = ''
      while IFS='=' read -r name value || [ -n "$name" ]; do
        export "$name=$value"
      done < <(area-db env)
    '';
  };

  web.packages = [ nodejs ];

  # The linters of jj-vet.toml. The web ones read node_modules from the store,
  # so that no check needs the network.
  lint = {
    packages = [
      golangci-lint
      nixfmt
    ];

    env.AREA_WEB_NODE_MODULES = "${
      importNpmLock.buildNodeModules {
        npmRoot = ../web;
        nodejs = nodejs_24;
      }
    }/node_modules";
  };

  android = {
    packages = [
      jdk21
      gradle
      android.sdk
    ];

    env = {
      ANDROID_HOME = androidHome;
      GRADLE_OPTS = "-Dorg.gradle.project.android.aapt2FromMavenOverride=${androidHome}/build-tools/${android.buildToolsVersion}/aapt2";
    };
  };
}
