{
  lib,
  buildNpmPackage,
  importNpmLock,
  nodejs_24,
  version,
}:
let
  root = ../web;
  package = lib.importJSON (root + "/package.json");
in
buildNpmPackage {
  pname = "area-web";
  inherit version;

  src = lib.fileset.toSource {
    root = ../.;
    fileset = lib.fileset.unions [
      ../server/schema.graphql
      # A test checks that Android's backups leave the session out.
      ../web/android/app/src/main/AndroidManifest.xml
      ../web/android/app/src/main/res/xml
      (lib.fileset.difference root (
        lib.fileset.unions (
          map lib.fileset.maybeMissing [
            (root + "/node_modules")
            (root + "/dist")
            (root + "/coverage")
            (root + "/android")
          ]
        )
      ))
    ];
  };
  sourceRoot = "source/web";

  nodejs = nodejs_24;
  npmDeps = importNpmLock {
    inherit package;
    packageLock = lib.importJSON (root + "/package-lock.json");
  };
  npmConfigHook = importNpmLock.npmConfigHook;

  doCheck = true;
  checkPhase = ''
    runHook preCheck
    npm test
    runHook postCheck
  '';

  installPhase = ''
    runHook preInstall
    cp -r dist $out
    runHook postInstall
  '';

  meta.description = "The AREA web client, built: the files the edge serves";
}
