# The virtual machine of `nix run .#vm`, used as somebody would.
{
  name = "area";

  nodes.machine =
    {
      area,
      lib,
      pkgs,
      ...
    }:
    {
      imports = [
        area
        ./vm.nix
      ];
      virtualisation.credentials."area.env".source = lib.mkForce "${pkgs.writeText "area.env" ''
        AREA_DATABASE_URL=
        AREA_DISCORD_BOT_TOKEN=not-a-token
      ''}";
    };

  testScript = ''
    import json
    import re
    import shlex

    session = None

    def ask(query, **variables):
        body = shlex.quote(json.dumps({"query": query, "variables": variables}))
        token = f"-H 'Authorization: Bearer {session}'" if session else ""
        answer = json.loads(machine.succeed(
            f"curl -fsS -H 'Content-Type: application/json' {token} -d {body} http://localhost:8080/graphql"
        ))
        assert "errors" not in answer, answer
        return answer["data"]

    def wait():
        for unit in ["area-server", "area-hooks", "area-edge", "mailpit-default"]:
            machine.wait_for_unit(f"{unit}.service")
        machine.wait_until_succeeds("curl -fsS http://localhost:8080/graphql", timeout=60)

    def me():
        return ask("{ me { username emailConfirmed } }")["me"]

    wait()

    with subtest("the web client and the API answer on one port"):
        assert '<div id="app">' in machine.succeed("curl -fsS http://localhost:8080/workflows")
        assert ask("{ version }")["version"]

    with subtest("an account is confirmed with the code read in Mailpit"):
        account = {"username": "ada", "email": "ada@example.com", "password": "correct horse battery staple"}
        ask("mutation($i: RegisterInput!) { register(input: $i) { __typename } }", i=account)
        signed_in = ask(
            "mutation($i: SignInInput!) { signIn(input: $i) { ... on SignedIn { token } } }",
            i={"login": "ada", "password": account["password"]},
        )
        session = signed_in["signIn"]["token"]
        mail = machine.wait_until_succeeds("curl -fsS http://localhost:8025/view/latest.txt", timeout=30)
        code = re.findall(r"\b\d{6}\b", mail)[0]
        ask("mutation($c: String!) { confirmEmail(code: $c) { __typename } }", c=code)
        assert me() == {"username": "ada", "emailConfirmed": True}

    with subtest("the secrets reach both programs, and nobody else"):
        for unit in ["area-server", "area-hooks"]:
            pid = machine.succeed(f"systemctl show -P MainPID {unit}").strip()
            machine.succeed(f"tr '\\0' '\\n' < /proc/{pid}/environ | grep -qx AREA_DISCORD_BOT_TOKEN=not-a-token")
        machine.fail("runuser -u nobody -- cat /run/credentials/@system/area.env")

    with subtest("the database answers its own users only, and no network"):
        machine.fail("ss -Hltn 'sport = :5432' | grep .")
        machine.succeed("runuser -u area -- psql -U area_app area -c 'SELECT 1 FROM accounts'")
        machine.fail("runuser -u area -- psql -U area_owner area -c 'SELECT 1'")
        machine.fail("runuser -u nobody -- psql -U area_app area -c 'SELECT 1'")

    with subtest("the hook runner comes back after a crash"):
        before = machine.succeed("systemctl show -P MainPID area-hooks").strip()
        machine.succeed("systemctl kill -s KILL area-hooks")
        machine.wait_until_succeeds(
            f"systemctl is-active area-hooks && [ $(systemctl show -P MainPID area-hooks) != {before} ]", timeout=60
        )

    with subtest("the account and its session outlive a reboot"):
        machine.shutdown()
        machine.start()
        wait()
        assert me() == {"username": "ada", "emailConfirmed": True}

    with subtest("no service failed"):
        failed = machine.succeed("systemctl list-units --failed --no-legend 'area-*' 'postgresql*'").strip()
        assert not failed, failed
  '';
}
