# Unsigned, since the store is world-readable and must never hold the signing key:
# sign-apk.nix signs it outside the build.
{
  lib,
  stdenvNoCC,
  callPackage,
  importNpmLock,
  nodejs_24,
  gradle,
  jdk21,
  web,
  version,
}:
let
  root = ../web;
  package = lib.importJSON (root + "/package.json");

  android = callPackage ./android.nix { };
  sdk = "${android.sdk}/libexec/android-sdk";

  # Android installs an update only over a lower versionCode, so the code grows
  # with the version: 1.2.3 is 1020399, and 1.2.3-rc.4 is 1020304, below it.
  versionCode =
    let
      parts = builtins.match ''([0-9]+)\.([0-9]+)\.([0-9]+)(-rc\.([0-9]+))?'' version;
      at = i: lib.toInt (builtins.elemAt parts i);
      rc = builtins.elemAt parts 4;
      release = if rc == null then 99 else lib.toInt rc;
    in
    assert lib.assertMsg (parts != null) "version ${version}: the APK needs X.Y.Z or X.Y.Z-rc.N";
    assert lib.assertMsg (
      at 1 < 100 && at 2 < 100 && release < 100 && (rc == null || release < 99)
    ) "version ${version}: the APK's versionCode needs Y and Z below 100, and N below 99";
    ((at 0 * 100 + at 1) * 100 + at 2) * 100 + release;
in
stdenvNoCC.mkDerivation (finalAttrs: {
  pname = "area-apk";
  inherit version;

  src = lib.fileset.toSource {
    inherit root;
    fileset = lib.fileset.unions [
      (root + "/package.json")
      (root + "/package-lock.json")
      (root + "/capacitor.config.ts")
      (lib.fileset.difference (root + "/android") (
        lib.fileset.unions (
          map lib.fileset.maybeMissing [
            (root + "/android/.gradle")
            (root + "/android/build")
            (root + "/android/app/build")
            (root + "/android/local.properties")
            # Written by `cap sync`.
            (root + "/android/capacitor-cordova-android-plugins")
            (root + "/android/app/src/main/assets")
            (root + "/android/app/src/main/res/xml/config.xml")
            (root + "/android/deps.json")
          ]
        )
      ))
    ];
  };

  npmDeps = importNpmLock {
    inherit package;
    packageLock = lib.importJSON (root + "/package-lock.json");
  };

  nativeBuildInputs = [
    gradle
    jdk21
    nodejs_24
    importNpmLock.npmConfigHook
  ];

  mitmCache = gradle.fetchDeps {
    pkg = finalAttrs.finalPackage;
    data = ../web/android/deps.json;
  };

  # mitm-cache listens on localhost, which Darwin's sandbox otherwise refuses.
  __darwinAllowLocalNetworking = true;

  env = {
    ANDROID_HOME = sdk;
    ANDROID_SDK_ROOT = sdk;
    JAVA_HOME = jdk21.home;
  };

  gradleFlags = [
    "-Dorg.gradle.java.home=${jdk21.home}"
    # AGP would fetch its own aapt2 from Maven, which does not run under Nix.
    "-Pandroid.aapt2FromMavenOverride=${sdk}/build-tools/${android.buildToolsVersion}/aapt2"
    "-PareaVersionName=${version}"
    "-PareaVersionCode=${toString versionCode}"
  ];
  gradleBuildTask = ":app:assembleRelease";
  # deps.json holds only what the recorded tasks fetched.
  gradleUpdateTask = finalAttrs.gradleBuildTask;

  # Runs in the update script too, which skips the build phase but not this hook.
  preBuild = ''
    # AGP writes its analytics settings here.
    export ANDROID_USER_HOME="$(mktemp -d)"
    cp -r --no-preserve=mode ${web} dist
    node node_modules/@capacitor/cli/bin/capacitor sync android
    cd android
  '';

  installPhase = ''
    runHook preInstall
    install -Dm444 app/build/outputs/apk/release/app-release-unsigned.apk $out/area-unsigned.apk
    runHook postInstall
  '';

  passthru = { inherit sdk versionCode; };

  meta = {
    description = "The AREA Android app, unsigned: sign it with `nix run .#sign-apk`";
    sourceProvenance = with lib.sourceTypes; [
      fromSource
      binaryBytecode # the Maven artifacts from mitmCache
      binaryNativeCode # the Android SDK
    ];
  };
})
