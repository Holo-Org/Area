{ pkgs, formatter }:
let
  inherit (pkgs)
    lib
    mkShellNoCC
    jj-vet
    gitleaks
    ;

  toolchains = import ./toolchains.nix { inherit pkgs; };

  mkShell =
    areas:
    mkShellNoCC {
      packages = [
        jj-vet
        gitleaks
        formatter
      ]
      ++ lib.concatMap (area: area.packages) areas;

      env = lib.mergeAttrsList (map (area: area.env or { }) areas);

      shellHook =
        jj-vet.shellHook
        + ''
          if ! jj-vet doctor --strict > /dev/null 2>&1; then
            echo "jj-vet: setup is incomplete, run \`jj-vet doctor\` for details" >&2
          fi
        ''
        + lib.concatMapStrings (area: area.shellHook or "") areas;
    };
in
{
  default = mkShell (lib.attrValues toolchains);

  server = mkShell [
    toolchains.server
    toolchains.database
  ];

  web = mkShell [ toolchains.web ];

  android = mkShell [
    toolchains.android
    toolchains.web
  ];

  database = mkShell [ toolchains.database ];

  checks = mkShell [
    toolchains.server
    toolchains.database
    toolchains.web
    toolchains.lint
  ];
}
