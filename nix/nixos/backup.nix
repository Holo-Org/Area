# Dumps of the AREA database on a schedule, and `area-restore`, which puts one back.
{
  config,
  lib,
  pkgs,
  ...
}:
let
  cfg = config.services.area;
  inherit (cfg.backup) directory keep schedule;
  postgresql = config.services.postgresql.package;

  restore = pkgs.writeShellApplication {
    name = "area-restore";
    runtimeInputs = [
      config.systemd.package
      pkgs.util-linux
      postgresql
    ];
    text = ''
      if [ $# -ne 1 ]; then
        echo "usage: area-restore <backup>, one of these, the newest last:" >&2
        ls -1 ${directory}/*.dump >&2
        exit 2
      fi
      dump=$1
      sql() { runuser -u postgres -- psql --no-psqlrc -tA --set ON_ERROR_STOP=1 --dbname postgres --command "$1"; }
      exists() { [ -n "$(sql "SELECT 1 FROM pg_database WHERE datname = '$1'")" ]; }

      runuser -u postgres -- pg_restore --list < "$dump" > /dev/null
      trap 'systemctl start area-server area-hooks' EXIT
      systemctl stop area-server area-hooks

      if exists area; then
        sql "DROP DATABASE IF EXISTS area_before_restore WITH (FORCE)"
        sql "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'area'" > /dev/null
        sql "ALTER DATABASE area RENAME TO area_before_restore"
      fi
      # --create rather than a database made here: it also brings back the rights
      # that the migrations set on the database itself.
      if ! runuser -u postgres -- pg_restore --create --exit-on-error --dbname postgres < "$dump"; then
        sql "DROP DATABASE IF EXISTS area WITH (FORCE)"
        if exists area_before_restore; then
          sql "ALTER DATABASE area_before_restore RENAME TO area"
        fi
        echo "area-restore: $dump could not be restored, and nothing changed" >&2
        exit 1
      fi
      # The backup may be older than the migrations of this version.
      systemctl restart area-migrate

      echo "Restored $dump."
      if exists area_before_restore; then
        echo "What it replaced is kept until the next restore, as the database area_before_restore."
      fi
    '';
  };
in
{
  options.services.area.backup = {
    schedule = lib.mkOption {
      type = lib.types.str;
      default = "hourly";
      example = "*:0/15";
      description = ''
        When to back the database up, as a systemd calendar event. The time between
        two backups is the most that a restore can lose.
      '';
    };

    keep = lib.mkOption {
      type = lib.types.ints.positive;
      default = 48;
      description = "How many backups to keep. The oldest ones beyond that are deleted.";
    };

    directory = lib.mkOption {
      type = lib.types.str;
      default = "/var/backup/area";
      description = "Where the backups are kept, readable by `postgres` only.";
    };
  };

  config = lib.mkIf cfg.enable {
    environment.systemPackages = [ restore ];

    systemd = {
      tmpfiles.settings.area.${directory}.d = {
        user = "postgres";
        group = "postgres";
        mode = "0700";
      };

      timers.area-backup.timerConfig.Persistent = true;

      services.area-backup = {
        description = "Back up the AREA database";
        requires = [ "area-migrate.service" ];
        after = [ "area-migrate.service" ];
        startAt = schedule;
        path = [ postgresql ];
        # Written under another name first, so that an interrupted dump is never taken
        # for a backup.
        script = ''
          pg_dump --format custom --file partial area
          mv partial "area-$(date --utc +%Y%m%dT%H%M%SZ).dump"
          ls -1 area-*.dump | head -n -${toString keep} | xargs -r rm
        '';
        serviceConfig = {
          Type = "oneshot";
          User = "postgres";
          WorkingDirectory = directory;
          UMask = "0077";
          NoNewPrivileges = true;
          PrivateDevices = true;
          PrivateTmp = true;
          ProtectHome = true;
          ProtectSystem = "strict";
          ReadWritePaths = [ directory ];
          RestrictAddressFamilies = [ "AF_UNIX" ];
        };
      };
    };
  };
}
