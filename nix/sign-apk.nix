# Every release must be signed by the same key: Android installs an update only
# when it is signed by the key of the installed app.
{
  callPackage,
  writeShellApplication,
  jdk21,
  apk,
}:
let
  android = callPackage ./android.nix { };
  apksigner = "${apk.sdk}/build-tools/${android.buildToolsVersion}/apksigner";
in
writeShellApplication {
  name = "sign-apk";
  runtimeInputs = [ jdk21 ];
  text = ''
    if [ "$#" -ne 1 ]; then
      echo "usage: sign-apk <signed apk to write>" >&2
      echo "reads AREA_APK_KEYSTORE, AREA_APK_KEYSTORE_PASSWORD and, if the keystore holds several keys, AREA_APK_KEY_ALIAS" >&2
      exit 64
    fi
    : "''${AREA_APK_KEYSTORE:?the path to the keystore}"
    : "''${AREA_APK_KEYSTORE_PASSWORD:?the keystore password}"

    alias=()
    if [ -n "''${AREA_APK_KEY_ALIAS:-}" ]; then
      alias=(--ks-key-alias "$AREA_APK_KEY_ALIAS")
    fi

    ${apksigner} sign \
      --ks "$AREA_APK_KEYSTORE" --ks-pass env:AREA_APK_KEYSTORE_PASSWORD "''${alias[@]}" \
      --out "$1" ${apk}/area-unsigned.apk
    ${apksigner} verify --print-certs "$1"
  '';
  meta.description = "Sign the AREA APK with the release key, outside the build";
}
