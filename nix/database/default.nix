{
  lib,
  writers,
  postgresql_18,
  goose,
}:
let
  path = lib.makeBinPath [
    postgresql_18
    goose
  ];
in
# Not makeWrapperArgs: Nushell names a script after its file in `--help`, and
# the wrapper renames the script to .area-db-wrapped.
writers.writeNuBin "area-db" ''
  $env.PATH = $env.PATH | prepend ("${path}" | split row (char esep))
  ${builtins.readFile ./area-db.nu}
''
