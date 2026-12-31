# The machine `nix run .#vm` boots: the module as a host would run it, and a Mailpit
# that catches the confirmation codes.
{ modulesPath, lib, ... }:
let
  ports = {
    edge = 8080;
    mail = 8025;
  };
in
{
  imports = [ "${modulesPath}/virtualisation/qemu-vm.nix" ];

  networking = {
    hostName = "area";
    firewall.allowedTCPPorts = lib.attrValues ports;
  };

  services = {
    area = {
      enable = true;
      # What reaches the machine is what QEMU forwards, from 127.0.0.1 only.
      address = "0.0.0.0";
      port = ports.edge;
      mode = "development";
      secretsFile = "-/run/credentials/@system/area.env";
    };

    mailpit.instances.default.listen = "0.0.0.0:${toString ports.mail}";

    getty = {
      autologinUser = "root";
      helpLine = lib.mkForce ''

        AREA    http://localhost:${toString ports.edge}
        Mail    http://localhost:${toString ports.mail}

        `journalctl -fu 'area-*'` follows its log, and `poweroff` stops this machine.
      '';
    };
  };

  virtualisation = {
    cores = 2;
    memorySize = 2048;
    graphics = false;
    forwardPorts = map (port: {
      from = "host";
      host = {
        inherit port;
        address = "127.0.0.1";
      };
      guest.port = port;
    }) (lib.attrValues ports);

    # QEMU hands the file over at boot, so it never enters the Nix store. SMBIOS, the
    # default on x86, quotes the path, which the shell then does not expand.
    credentials."area.env" = {
      source = "$AREA_VM_SECRETS";
      mechanism = "fw_cfg";
    };
  };

  documentation.enable = false;
  system.stateVersion = "26.11";
}
