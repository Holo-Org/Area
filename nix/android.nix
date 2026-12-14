{ androidenv }:
let
  buildToolsVersion = "35.0.0";
in
{
  inherit buildToolsVersion;

  sdk =
    (androidenv.composeAndroidPackages {
      platformVersions = [ "36" ];
      buildToolsVersions = [ buildToolsVersion ];
      includeCmake = false;
    }).androidsdk;
}
