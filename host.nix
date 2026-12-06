# PROTOTYPE host module: what every release of the host carries.
#
# The base system (area.release = null) runs PostgreSQL and the pull service
# but no application. Each entry of area.releases is the same system with one
# release of the stub application, built with extendModules so that it keeps
# the VM test's own modules (network address, test backdoor). The releases
# are exposed as system.build.releases, outside the host's own closure, so the
# host can only get them from the binary cache.
{
  config,
  lib,
  pkgs,
  extendModules,
  ...
}:
let
  release = lib.types.submodule {
    options = {
      tag = lib.mkOption { type = lib.types.str; };
      commit = lib.mkOption {
        type = lib.types.str;
        description = "The commit the application reports.";
      };
      database = lib.mkOption {
        type = lib.types.str;
        default = "area";
      };
    };
  };
  cfg = config.area;
  stub = pkgs.writers.writePython3Bin "area-stub" {
    flakeIgnore = [ "E501" ];
  } (builtins.readFile ./stub/area_stub.py);
  pull = pkgs.writeShellApplication {
    name = "area-pull";
    runtimeInputs = [
      pkgs.coreutils
      pkgs.curl
      pkgs.gnugrep
      pkgs.gnused
      pkgs.jq
      config.nix.package
      config.system.build.nixos-rebuild
      config.systemd.package
    ];
    text = builtins.readFile ./pull/area-pull.sh;
  };
  buildRelease =
    r:
    (extendModules {
      modules = [
        {
          area.release = r;
          area.releases = lib.mkForce { };
        }
      ];
    }).config.system.build.toplevel;
in
{
  options.area = {
    release = lib.mkOption {
      type = lib.types.nullOr release;
      default = null;
    };
    releases = lib.mkOption {
      type = lib.types.attrsOf release;
      default = { };
    };
    pointerUrl = lib.mkOption { type = lib.types.str; };
  };

  config = lib.mkMerge [
    {
      system.build.releases = lib.mapAttrs (_: buildRelease) cfg.releases;
      # NixOS test machines leave switch-to-configuration out by default; a
      # real host has it.
      system.switch.enable = true;

      services.postgresql = {
        enable = true;
        ensureDatabases = [ "area" ];
        ensureUsers = [
          {
            name = "area";
            ensureDBOwnership = true;
          }
        ];
      };
      users.users.area = {
        isSystemUser = true;
        group = "area";
      };
      users.groups.area = { };

      systemd.services.area-pull = {
        description = "PROTOTYPE: pull, switch to and check the desired release";
        environment.AREA_POINTER_URL = cfg.pointerUrl;
        # This unit runs nixos-rebuild switch itself: if a release changed
        # it, switch-to-configuration must not stop or restart it mid-run.
        restartIfChanged = false;
        stopIfChanged = false;
        serviceConfig = {
          Type = "oneshot";
          ExecStart = lib.getExe pull;
        };
      };
      systemd.timers.area-pull = {
        wantedBy = [ "timers.target" ];
        # A calendar timer fires whatever state the last run left the unit
        # in, failed included.
        timerConfig = {
          OnCalendar = "*:*:0/5";
          AccuracySec = "1s";
        };
      };
    }

    (lib.mkIf (cfg.release != null) {
      systemd.services.area-migrate = {
        description = "PROTOTYPE: create the workflows table";
        after = [ "postgresql-setup.service" ];
        requires = [ "postgresql-setup.service" ];
        path = [ config.services.postgresql.package ];
        serviceConfig = {
          Type = "oneshot";
          RemainAfterExit = true;
          User = "area";
        };
        script = ''
          psql -X -v ON_ERROR_STOP=1 -d area -c \
            'CREATE TABLE IF NOT EXISTS workflows (id serial PRIMARY KEY, name text NOT NULL)'
        '';
      };

      systemd.services.area-stub = {
        description = "PROTOTYPE: stub of the AREA server, release ${cfg.release.tag}";
        wantedBy = [ "multi-user.target" ];
        after = [ "area-migrate.service" ];
        requires = [ "area-migrate.service" ];
        path = [ config.services.postgresql.package ];
        environment = {
          AREA_TAG = cfg.release.tag;
          AREA_COMMIT = cfg.release.commit;
          AREA_DATABASE = cfg.release.database;
        };
        serviceConfig = {
          User = "area";
          ExecStart = lib.getExe stub;
        };
      };
    })
  ];
}
