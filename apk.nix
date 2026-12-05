# PROTOTYPE, throwaway (Holo-Org/Area#16): the Capacitor app in ./app, built
# into an APK by Gradle against the Android SDK from androidenv.
{
  lib,
  stdenv,
  androidenv,
  fetchNpmDeps,
  gradle,
  jdk21,
  nodejs_22,
  npmHooks,
  # assembleDebug is installable as is; assembleRelease is unsigned.
  buildType ? "debug",
}:

let
  # AGP 8.13 asks for build-tools 35.0.0 by default. Any other version and it
  # tries to download it into the read-only SDK.
  buildToolsVersion = "35.0.0";
  android = androidenv.composeAndroidPackages {
    platformVersions = [ "36" ];
    buildToolsVersions = [ buildToolsVersion ];
    includeEmulator = false;
    includeNDK = false;
    includeCmake = false;
    includeSystemImages = false;
  };
  sdk = "${android.androidsdk}/libexec/android-sdk";
  task = "assemble${lib.toUpper (lib.substring 0 1 buildType)}${lib.substring 1 (-1) buildType}";
in
stdenv.mkDerivation (finalAttrs: {
  pname = "area-nix-apk-prototype-${buildType}";
  version = "0.0.0";

  src = lib.fileset.toSource {
    root = ./app;
    fileset = lib.fileset.unions [
      ./app/package.json
      ./app/package-lock.json
      ./app/capacitor.config.json
      ./app/www
      (lib.fileset.difference ./app/android (
        lib.fileset.unions [
          (lib.fileset.maybeMissing ./app/android/.gradle)
          (lib.fileset.maybeMissing ./app/android/build)
          (lib.fileset.maybeMissing ./app/android/app/build)
          (lib.fileset.maybeMissing ./app/android/local.properties)
        ]
      ))
    ];
  };

  npmDeps = fetchNpmDeps {
    inherit (finalAttrs) src;
    name = "${finalAttrs.pname}-npm-deps";
    hash = "sha256-E95976CjRg+MkH7g8JWg7ResBaPe7sjqMwnMdCRJidE=";
  };

  nativeBuildInputs = [
    gradle
    jdk21
    nodejs_22
    npmHooks.npmConfigHook
  ];

  mitmCache = gradle.fetchDeps {
    pkg = finalAttrs.finalPackage;
    data = ./deps.json;
  };

  # mitm-cache listens on localhost; Darwin's sandbox needs this to allow it.
  __darwinAllowLocalNetworking = true;

  env = {
    ANDROID_HOME = sdk;
    ANDROID_SDK_ROOT = sdk;
    JAVA_HOME = jdk21.home;
  };

  gradleFlags = [
    "-Dorg.gradle.java.home=${jdk21.home}"
    # AGP otherwise fetches aapt2 from Maven, a binary that does not run under
    # Nix; the SDK's aapt2 is patched by androidenv.
    "-Pandroid.aapt2FromMavenOverride=${sdk}/build-tools/${buildToolsVersion}/aapt2"
  ];
  gradleBuildTask = ":app:${task}";
  # deps.json only holds what the recorded tasks fetched, and both packages
  # share it, so record both build types.
  gradleUpdateTask = ":app:assembleDebug :app:assembleRelease";

  preBuild = ''
    # AGP writes analytics settings and the debug keystore under ANDROID_USER_HOME.
    export ANDROID_USER_HOME="$(mktemp -d)"
    node node_modules/@capacitor/cli/bin/capacitor sync android
    cd android
  '';

  installPhase = ''
    runHook preInstall
    install -Dm444 -t $out app/build/outputs/apk/${buildType}/*.apk
    runHook postInstall
  '';

  passthru = { inherit android sdk; };

  meta = {
    description = "PROTOTYPE: Capacitor APK built through Nix";
    sourceProvenance = with lib.sourceTypes; [
      fromSource
      binaryBytecode # mitm cache
      binaryNativeCode # Android SDK
    ];
  };
})
