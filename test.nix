# PROTOTYPE NixOS VM test for "Does a failed post-deployment check bring back
# the previous NixOS generation without human action?"
#
# Two machines:
#   cache  serves a signed binary cache and the desired-release pointer over
#          HTTP, standing in for the S3 bucket and the GitHub Release.
#   host   cannot build (max-jobs = 0), trusts only the test key, and runs
#          the pull service on a 5-second timer.
#
# The test script only plays CI: it publishes closures and moves the pointer.
# Every switch, check and rollback is the pull service's own doing.
{ lib, ... }:
let
  commit = n: lib.concatStrings (lib.replicate 40 (toString n));
  releases = {
    # Good release.
    v1 = {
      tag = "v1";
      commit = commit 1;
    };
    # Broken: built from a stale checkout, so it reports v1's commit.
    v2 = {
      tag = "v2";
      commit = commit 1;
    };
    # Broken: the version field is right, but the database name is wrong, so
    # the read-only query fails.
    v3 = {
      tag = "v3";
      commit = commit 3;
      database = "area_typo";
    };
    # Good release, used for the side check on nix-store --realise.
    v4 = {
      tag = "v4";
      commit = commit 4;
    };
  };
  # What CI would write into the GitHub Release: the expected commit.
  expected = {
    v1 = commit 1;
    v2 = commit 2;
    v3 = commit 3;
    v4 = commit 4;
  };
in
{
  name = "area-release-rollback";

  # Otherwise every store path the test script names (the releases) is copied
  # into every machine's store image, and the host would already have them.
  includeTestScriptReferences = false;

  nodes.cache =
    { nodes, ... }:
    {
      nix.enable = true;
      nix.settings.experimental-features = [ "nix-command" ];
      # An image rather than the VM host's store: on a Mac that store holds
      # case-hacked file names, and nix copy would then sign wrong hashes.
      virtualisation.useNixStoreImage = true;
      virtualisation.writableStore = true;
      virtualisation.diskSize = 8192;
      virtualisation.additionalPaths = lib.attrValues nodes.host.system.build.releases;
      environment.etc."area-test-cache.sec".source = ./keys/test-cache.sec;
      systemd.tmpfiles.rules = [ "d /var/www/cache 0755 root root -" ];
      services.nginx = {
        enable = true;
        virtualHosts.cache = {
          default = true;
          root = "/var/www/cache";
        };
      };
      networking.firewall.allowedTCPPorts = [ 80 ];
    };

  nodes.host = {
    imports = [ ./host.nix ];
    nix.enable = true;
    nix.settings = {
      max-jobs = 0;
      substituters = lib.mkForce [ "http://cache" ];
      trusted-public-keys = lib.mkForce [ (lib.fileContents ./keys/test-cache.pub) ];
      require-sigs = true;
    };
    area.pointerUrl = "http://cache/desired-release";
    area.releases = releases;
    # Its own store, not the VM host's: the releases must come from the
    # cache, or the fetch would prove nothing.
    virtualisation.useNixStoreImage = true;
    virtualisation.writableStore = true;
    virtualisation.writableStoreUseTmpfs = false;
    # The VM boots its kernel directly. On x86_64 NixOS defaults to GRUB,
    # and grub-install refuses to run in the test VM, failing every switch.
    boot.loader.grub.enable = false;
    virtualisation.memorySize = 2048;
    virtualisation.diskSize = 4096;
  };

  testScript =
    { nodes, ... }:
    let
      paths = nodes.host.system.build.releases;
      pyDict = attrs: "{" + lib.concatMapStringsSep ", " (n: ''"${n}": "${attrs.${n}}"'') (lib.attrNames attrs) + "}";
    in
    ''
      PATHS = ${pyDict (lib.mapAttrs (_: toString) paths)}
      EXPECTED = ${pyDict expected}
      NAMES = {path: tag for tag, path in PATHS.items()}

      def results():
          out = host.succeed("journalctl -u area-pull -o cat | grep '^RESULT' || true")
          return out.splitlines()

      def current():
          return host.succeed("readlink -f /run/current-system").strip()

      def show(label):
          cur = current()
          print(f"\n===== STATE after {label} =====")
          print(f"running: {NAMES.get(cur, 'base (not a release)')}  {cur}")
          links = host.succeed(
              "for l in /nix/var/nix/profiles/system-*-link; do"
              " [ -e \"$l\" ] && echo \"$l $(readlink -f \"$l\")\"; done; true"
          )
          profile = host.succeed("readlink /nix/var/nix/profiles/system || true").strip()
          for line in links.splitlines():
              link, target = line.split()
              mark = "  <- profile" if link.endswith(profile) and profile else ""
              print(f"  {link.split('/')[-1]}: {NAMES.get(target, target)}{mark}")
          print("area-stub:", host.execute("systemctl is-active area-stub")[1].strip())
          print("failed releases:", [NAMES.get(p, p) for p in host.succeed("cat /var/lib/area-pull/failed 2>/dev/null || true").split()])
          print("=====\n")

      def publish(tag):
          """Play CI: point the desired release at a tag, wait for one run."""
          before = len(results())
          cache.succeed(
              f"printf 'tag={tag}\\ncommit={EXPECTED[tag]}\\nstore_path={PATHS[tag]}\\n'"
              " > /var/www/cache/desired-release.tmp"
              " && mv /var/www/cache/desired-release.tmp /var/www/cache/desired-release"
          )
          host.wait_until_succeeds(
              f"test $(journalctl -u area-pull -o cat | grep -c '^RESULT') -gt {before}",
              timeout=240,
          )
          last = results()[-1]
          print(f"pull service: {last}")
          show(f"publishing {tag}")
          return last

      def runs_without_change(seconds=15):
          """The timer keeps firing; nothing must be redeployed."""
          before, cur = len(results()), current()
          host.sleep(seconds)
          assert len(results()) == before, f"the host redeployed: {results()[before:]}"
          assert current() == cur, "the running system changed"

      start_all()
      cache.wait_for_unit("nginx.service")
      host.wait_for_unit("multi-user.target")
      host.wait_for_unit("area-pull.timer")

      with subtest("the host cannot build and has none of the releases"):
          host.succeed("grep -x 'max-jobs = 0' /etc/nix/nix.conf")
          for tag, path in PATHS.items():
              host.fail(f"nix-store --check-validity {path}")
          show("boot")

      with subtest("CI publishes the signed closures"):
          cache.succeed(
              "nix copy --to 'file:///var/www/cache?secret-key=/etc/area-test-cache.sec&compression=zstd' "
              + " ".join(PATHS.values())
          )
          cache.succeed("test -f /var/www/cache/nix-cache-info")

      with subtest("v1 (good) is deployed by the host itself"):
          assert publish("v1") == "RESULT tag=v1 outcome=deployed"
          assert current() == PATHS["v1"]

      with subtest("v2 (wrong commit) fails its check and the host goes back to v1"):
          assert publish("v2") == "RESULT tag=v2 outcome=rolled-back"
          assert current() == PATHS["v1"], "not back on v1"
          host.succeed("journalctl -u area-pull -o cat | grep 'CHECK commit mismatch'")
          runs_without_change()

      with subtest("v3 (database) with --rollback: where does the host land?"):
          assert publish("v3") == "RESULT tag=v3 outcome=rolled-back"
          host.succeed("journalctl -u area-pull -o cat | grep 'CHECK database query failed'")
          landed = current()
          print(f"OBSERVATION: after v3 failed, --rollback landed on {NAMES.get(landed, landed)}")
          # Prediction: the previous generation number is v2's, which failed.
          assert landed == PATHS["v2"], "prediction wrong: --rollback did not land on v2"

      with subtest("recover: v1 again"):
          assert publish("v1") == "RESULT tag=v1 outcome=deployed"

      with subtest("rollback to the recorded store path instead"):
          host.succeed("echo store-path > /var/lib/area-pull/rollback-mode")
          host.succeed("truncate -s 0 /var/lib/area-pull/failed")
          assert publish("v2") == "RESULT tag=v2 outcome=rolled-back"
          assert current() == PATHS["v1"]
          assert publish("v3") == "RESULT tag=v3 outcome=rolled-back"
          assert current() == PATHS["v1"], "store-path rollback did not land on v1"
          host.succeed("curl -fsS --data '{\"query\":\"{ workflowCount }\"}' http://127.0.0.1:8080/graphql | grep workflowCount")
          runs_without_change()

      with subtest("side check: does nixos-rebuild switch --store-path fetch a missing path?"):
          host.fail(f"nix-store --check-validity {PATHS['v4']}")
          host.succeed("touch /var/lib/area-pull/skip-realise")
          outcome = publish("v4")
          print(f"OBSERVATION: without nix-store --realise: {outcome}")
          print(host.succeed("journalctl -u area-pull -o cat | tail -n 25"))
          host.succeed("rm /var/lib/area-pull/skip-realise")
          if outcome != "RESULT tag=v4 outcome=deployed":
              host.succeed(f"sed -i '\\|{PATHS['v4']}|d' /var/lib/area-pull/failed")
              assert publish("v4") == "RESULT tag=v4 outcome=deployed"
          assert current() == PATHS["v4"]
    '';
}
