# AREA as systemd services: PostgreSQL, the migrations, the server, the hook runner
# and the edge.
#
# PostgreSQL listens on its Unix socket only, and knows who connects by the system
# user of the process: `area-migrate` may only be the role that owns the schema, and
# `area` the one that has data rights only.
{ packagesFor }:
{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.services.area;

  inherit (packagesFor pkgs.stdenv.hostPlatform.system) server web;

  database = "area";
  socket = "/run/postgresql";

  edge = pkgs.callPackage ../edge.nix {
    inherit web;
    inherit (cfg) trustedProxy;
    listen = "${cfg.address}:${toString cfg.port}";
    api = "127.0.0.1:${toString cfg.apiPort}";
    # A service's standard output is a socket, which nginx cannot open by its path.
    accessLog = "syslog:server=unix:/dev/log,tag=area_edge,nohostname";
  };

  hardening = {
    CapabilityBoundingSet = "";
    LockPersonality = true;
    MemoryDenyWriteExecute = true;
    NoNewPrivileges = true;
    PrivateDevices = true;
    PrivateTmp = true;
    PrivateUsers = true;
    ProtectClock = true;
    ProtectControlGroups = true;
    ProtectHome = true;
    ProtectHostname = true;
    ProtectKernelLogs = true;
    ProtectKernelModules = true;
    ProtectKernelTunables = true;
    ProtectProc = "invisible";
    ProtectSystem = "strict";
    RestrictAddressFamilies = [
      "AF_INET"
      "AF_INET6"
      "AF_UNIX"
    ];
    RestrictNamespaces = true;
    RestrictRealtime = true;
    RestrictSUIDSGID = true;
    SystemCallArchitectures = "native";
    SystemCallFilter = [
      "@system-service"
      "~@privileged"
    ];
    UMask = "0077";
  };

  # The database's address is exported by the script, so that an empty
  # AREA_DATABASE_URL in the secrets file does not replace it.
  program =
    {
      description,
      exec,
      environment ? { },
    }:
    {
      inherit description;
      environment = cfg.environment // environment;
      wantedBy = [ "multi-user.target" ];
      wants = [ "network-online.target" ];
      requires = [ "area-migrate.service" ];
      after = [
        "area-migrate.service"
        "network-online.target"
      ];
      script = ''
        export AREA_DATABASE_URL='postgres:///${database}?host=${socket}&user=area_app'
        exec ${exec}
      '';
      serviceConfig = hardening // {
        User = "area";
        Group = "area";
        EnvironmentFile = lib.optional (cfg.secretsFile != null) cfg.secretsFile;
        Restart = "on-failure";
        RestartSec = 5;
      };
    };
in
{
  imports = [ ./backup.nix ];

  options.services.area = {
    enable = lib.mkEnableOption "AREA, with its database and its web client";

    address = lib.mkOption {
      type = lib.types.str;
      default = "127.0.0.1";
      description = "The address the web client and the API are served on, over plain HTTP.";
    };

    port = lib.mkOption {
      type = lib.types.port;
      default = 8080;
      description = "The port the web client and the API are served on.";
    };

    apiPort = lib.mkOption {
      type = lib.types.port;
      default = 8081;
      description = "The port the server listens on, on 127.0.0.1, behind the edge.";
    };

    trustedProxy = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      example = "127.0.0.1";
      description = ''
        The address of a reverse proxy in front of the edge, whose
        `X-Forwarded-For` header is believed. Without it, every client behind that
        proxy shares one address, and with it the limits on sign-in attempts.
      '';
    };

    mode = lib.mkOption {
      type = lib.types.enum [
        "production"
        "development"
      ];
      default = "production";
      description = ''
        `development` shows the detail of unexpected errors to clients, and sends
        mail to port 1025 of this machine unless a relay is configured.
      '';
    };

    environment = lib.mkOption {
      type = lib.types.attrsOf lib.types.str;
      default = { };
      example = {
        AREA_SMTP_HOST = "smtp.example.com";
      };
      description = ''
        Environment variables for the server and the hook runner. They end up in the
        world-readable Nix store: a secret goes in `secretsFile`.
      '';
    };

    secretsFile = lib.mkOption {
      type = lib.types.nullOr lib.types.str;
      default = null;
      example = "/var/lib/secrets/area.env";
      description = ''
        A file outside the Nix store with the variables that `.env.example` names, one
        `NAME=value` a line. systemd reads it as root when a service starts. With a
        `-` before its path, the services start without it when it is missing.
      '';
    };
  };

  config = lib.mkIf cfg.enable {
    users = {
      users = lib.genAttrs [ "area" "area-migrate" ] (name: {
        isSystemUser = true;
        group = name;
      });
      groups = lib.genAttrs [ "area" "area-migrate" ] (_: { });
    };

    services.postgresql = {
      enable = true;
      package = pkgs.postgresql_18;
      settings.listen_addresses = lib.mkForce "";
      ensureUsers = [
        { name = "area_owner"; }
        { name = "area_app"; }
      ];
      authentication = ''
        local ${database} area_owner,area_app peer map=area
      '';
      identMap = ''
        area area-migrate area_owner
        area area area_app
      '';
    };

    systemd.services = {
      area-database = {
        description = "Create the AREA database";
        requires = [ "postgresql.target" ];
        after = [ "postgresql.target" ];
        path = [ config.services.postgresql.package ];
        script = ''
          if [ -z "$(psql --no-psqlrc -tAc "SELECT 1 FROM pg_database WHERE datname = '${database}'")" ]; then
            createdb --owner area_owner --template template0 --encoding UTF8 --locale C ${database}
          fi
        '';
        serviceConfig = {
          Type = "oneshot";
          RemainAfterExit = true;
          User = "postgres";
        };
      };

      area-migrate = {
        description = "Apply the migrations of the AREA database";
        requires = [ "area-database.service" ];
        after = [ "area-database.service" ];
        serviceConfig = hardening // {
          Type = "oneshot";
          RemainAfterExit = true;
          User = "area-migrate";
          Group = "area-migrate";
          ExecStart = lib.concatStringsSep " " [
            (lib.getExe pkgs.goose)
            "-dir ${../../server/db/migrations}"
            "-env none -no-color"
            ''postgres "host=${socket} user=area_owner dbname=${database}" up''
          ];
        };
      };

      area-server = program {
        description = "The AREA server";
        exec = "${server}/bin/area-server";
        environment = {
          AREA_ADDR = "127.0.0.1:${toString cfg.apiPort}";
          AREA_MODE = cfg.mode;
          AREA_TRUSTED_PROXIES = "1";
        };
      };

      area-hooks = program {
        description = "The AREA hook runner";
        exec = "${server}/bin/area-hooks";
      };

      area-edge = {
        description = "The AREA web client, and the API behind it";
        wantedBy = [ "multi-user.target" ];
        after = [ "network.target" ];
        serviceConfig =
          hardening
          // {
            DynamicUser = true;
            RuntimeDirectory = "area-edge";
            ExecStart = "${lib.getExe pkgs.nginx} -e stderr -p %t/area-edge/ -c ${edge}";
            Restart = "on-failure";
            RestartSec = 5;
          }
          // lib.optionalAttrs (cfg.port < 1024) {
            AmbientCapabilities = "CAP_NET_BIND_SERVICE";
            CapabilityBoundingSet = "CAP_NET_BIND_SERVICE";
            PrivateUsers = false;
          };
      };
    };
  };
}
