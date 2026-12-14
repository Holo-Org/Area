# The contract tests alone, for a status of their own: the running server
# describes schema.graphql, and generating again from it changes nothing and
# leaves no stub.
{ lib, server }:
let
  tests = [
    "TestRunningServerMatchesSchemaFile"
    "TestSchemaFileMismatchIsDetected"
    "TestGeneratedCodeIsCurrent"
  ];
in
server.overrideAttrs {
  pname = "area-schema-check";

  checkPhase = ''
    runHook preCheck
    go test -count=1 -v -run '^(${lib.concatStringsSep "|" tests})$' . | tee contract.log
    for test in ${lib.escapeShellArgs tests}; do
      grep -q -- "--- PASS: $test " contract.log || { echo "$test did not run" >&2; exit 1; }
    done
    runHook postCheck
  '';

  installPhase = ''
    touch $out
  '';
}
