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
