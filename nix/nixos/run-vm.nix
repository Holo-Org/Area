# `nix run .#vm`.
{
  lib,
  writeShellApplication,
  coreutils,
  vm,
}:
writeShellApplication {
  name = "area-vm";
  runtimeInputs = [ coreutils ];
  text = ''
    secrets=''${AREA_SECRETS_FILE:-''${XDG_CONFIG_HOME:-$HOME/.config}/area/secrets.env}
    state=''${XDG_STATE_HOME:-$HOME/.local/state}/area
    export NIX_DISK_IMAGE=''${NIX_DISK_IMAGE:-$state/vm.qcow2}
    mkdir -p "$(dirname "$NIX_DISK_IMAGE")"

    # A link, so that a space in the secrets' path does not reach QEMU's arguments.
    run=$(mktemp -d)
    trap 'rm -rf "$run"' EXIT
    AREA_VM_SECRETS=$run/area.env
    export AREA_VM_SECRETS
    if [ -r "$secrets" ]; then
      ln -s "$(realpath "$secrets")" "$AREA_VM_SECRETS"
      echo "AREA: the secrets come from $secrets" >&2
    else
      echo "# none" > "$AREA_VM_SECRETS"
      echo "AREA: no $secrets, so GitHub, Discord and Todoist are off" >&2
    fi
    echo "AREA: the data is in $NIX_DISK_IMAGE; delete it to start from nothing" >&2
    ${lib.getExe vm} "$@"
  '';
  meta.description = "Boot AREA in a NixOS virtual machine, on http://localhost:8080";
}
