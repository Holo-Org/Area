# AREA

An automation product in which a user connects services so that an event in one triggers tasks in others.
It is built by four members in three milestones: the Plan, the MVP and the Final.

## Where it stands

| Milestone | Defence | State |
| --- | --- | --- |
| Plan | Tue 1 December 2026 | Delivered: see [the Plan](docs/plan/README.md) |
| MVP | Tue 15 December 2026, 9:00 | In progress: see [the MVP](docs/mvp.md) |
| Final | Mon 18 January 2027 | After the MVP |

## What it is made of

The stack is decided and each choice is argued against its alternatives in [the cases](docs/cases/README.md):

- a server in Go with gqlgen, over PostgreSQL 18, run as an API process and a hook-worker process from one
  codebase;
- a web client in Vue 3, and an Android client that is the same application packaged with Capacitor;
- one GraphQL schema as the contract between them, instead of OpenAPI ([ADR-0001](docs/adr/0001-graphql-instead-of-openapi.md));
- Nix to build, run and deploy, instead of Docker Compose ([ADR-0002](docs/adr/0002-nix-instead-of-docker-compose.md)).

The code arrives pull request by pull request, each closing an issue of the
[tracker](https://github.com/Holo-Org/Area/issues).

## Setup and operation

Everything is built and run with Nix, from the flake of this repository, on `x86_64-linux` or on macOS with
Apple silicon (`aarch64-darwin`).

### Install Nix

Install Nix with [its multi-user installer](https://nixos.org/download/), then open a new shell so that
`nix` is on the `PATH`.

```sh
# Linux
curl --proto '=https' --tlsv1.2 -L https://nixos.org/nix/install | sh -s -- --daemon
# macOS 14 or newer
curl --proto '=https' --tlsv1.2 -L https://nixos.org/nix/install | sh
```

### Enable flakes

Every command below is a flake command, which Nix still ships behind the experimental features
`nix-command` and `flakes`. Turn both on for your user:

```sh
mkdir -p ~/.config/nix
echo 'experimental-features = nix-command flakes' >> ~/.config/nix/nix.conf
```

To try a single command without that, give it `--experimental-features 'nix-command flakes'`.

### Enter the dev shell

`nix develop` opens a shell with every toolchain: Go, Node.js, PostgreSQL 18, the Android SDK and the
checks of [`jj-vet.toml`](jj-vet.toml). `nix develop .#checks` holds what the checks need, without the
Android SDK. With [direnv](https://direnv.net/), [`.envrc`](.envrc) loads the default shell by itself.

In a Git clone, `nix develop .` reads the work tree through Git and copies only the files Git tracks. A jj
repository that is not colocated has no `.git`, so Nix would read it as a plain directory and copy every
untracked file, `.env` included, into the world-readable store. There, give Nix jj's Git store and the
commit of the working copy instead, for `nix develop`, `nix run` and `nix build` alike:

```sh
nix develop "git+file://$(jj git root)?rev=$(jj log -r @ --no-graph -T commit_id)&allRefs=1"
```

[AGENTS.md](AGENTS.md) says the same for each kind of clone, with the checks to run before a review.

### Run the product

From inside the repository, `nix run` starts every part under process-compose, and stops them together:

| Process | What it is | Where |
| --- | --- | --- |
| `database` | PostgreSQL 18 for this workspace, with every migration applied | A Unix socket |
| `mailpit` | [Mailpit](https://mailpit.axllent.org/), which catches every mail the server sends | <http://localhost:8025> |
| `server` | The GraphQL API, in development mode | `127.0.0.1:8081`, behind the edge |
| `hooks` | The hook runner, which polls the trigger of every enabled workflow | No port |
| `edge` | nginx, serving the web client and the API on one origin | <http://localhost:8080> |

The edge answers:

- `/`: the web client;
- `POST /graphql`: the GraphQL API, whose contract is [`server/schema.graphql`](server/schema.graphql);
- `GET /graphql`: GraphiQL, to explore and call that API from a browser;
- `GET /health`: whether the server and each of its dependencies answer, as JSON;
- `POST /csp-reports`: the Content-Security-Policy reports that browsers send.

[docs/http-routes.md](docs/http-routes.md) describes the routes outside GraphQL.

Sign up in the web client, and read the code that confirms the address in Mailpit. The database is kept between runs. To start again from an empty one, run `nix run .#database -- --reset`
once and stop it with Ctrl-C.

The server and the hook runner read the tokens of the services from the shell `nix run` starts in.
[`.env.example`](.env.example) lists them, says where to get each one, and how to load them.
`AREA_HOOKS_POLL_INTERVAL` sets how often the hook runner polls each trigger, as a Go duration such as `30s`,
instead of every minute.

### Run the whole system in a virtual machine

`nix run .#vm` boots a NixOS machine that runs AREA as a host would: PostgreSQL, the server, the hook runner
and the edge are the systemd services that [`nix/nixos/module.nix`](nix/nixos/module.nix) declares. It
serves the web client on <http://localhost:8080> and the confirmation codes on <http://localhost:8025>, to
this computer only, so stop `nix run` first: it uses the same ports.

The machine reads the tokens of the services from `~/.config/area/secrets.env`, or from the file that
`AREA_SECRETS_FILE` names. It is a copy of [`.env.example`](.env.example), filled in and kept outside the
repository. Without it the machine boots all the same, with those services off.

The terminal becomes the machine's console, already logged in. `journalctl -fu 'area-*'` follows the log of
every service, and `poweroff` stops the machine. Its disk is kept in `~/.local/state/area/vm.qcow2`: delete
that file to start again from an empty system.

On macOS, Nix also needs a builder for `aarch64-linux`, such as
[the one nixpkgs provides](https://nixos.org/manual/nixpkgs/stable/#sec-darwin-builder).

### Deploy on a NixOS host

The flake's `nixosModules.default` declares the same services. A host imports it and turns it on:

```nix
{
  services.area = {
    enable = true;
    secretsFile = "/var/lib/secrets/area.env";
  };
}
```

In production mode, the default, the file must name the relay that sends the confirmation codes, with
`AREA_SMTP_HOST`. The edge listens on `127.0.0.1:8080` over plain HTTP, for a reverse proxy that holds the
certificate: name that proxy in `services.area.trustedProxy`, or all its visitors share one limit on sign-in
attempts.

### Back up and restore

On a host and in the virtual machine, a timer dumps the database every hour into `/var/backup/area`, one file
per backup, named after its time in UTC, and keeps the last 48. Only `postgres` and `root` can read them.
`services.area.backup` changes the schedule, the number kept and the directory. The files are on the machine
they protect: copy them elsewhere to survive the loss of its disk.

As `root`, `area-restore` alone lists the backups, and with one of them puts it back:

```sh
area-restore /var/backup/area/area-20270118T090000Z.dump
```

What was written since that backup is lost, so with the default schedule a restore loses at most the last
hour. The hook runner no longer knows what it did in that time either: it starts those runs again, which can
post a message twice. The server is stopped during the restore. A backup that cannot be read changes nothing,
and the database that a restore replaces stays as `area_before_restore` until the next one.

### Build the parts

| Command | What it builds |
| --- | --- |
| `nix build .#server` | `bin/area-server` and `bin/area-hooks`, after running the server's tests on PostgreSQL 18 |
| `nix build .#web` | The web client's static files |
| `nix build .#apk` | The Android APK, unsigned, as `area-unsigned.apk` |
| `nix run .#sign-apk -- <signed.apk>` | Signs that APK with the key that `AREA_APK_KEYSTORE`, `AREA_APK_KEYSTORE_PASSWORD` and, when the keystore holds several, `AREA_APK_KEY_ALIAS` name |
| `nix flake check` | Every check a pull request must pass |

On an Android emulator, install the signed APK and give it the server address `http://10.0.2.2:8080`: the
emulator reaches the computer it runs on at `10.0.2.2`, where `nix run` or `nix run .#vm` serves the edge.

## Public API

What counts as the public API, and what a version number promises about it, is in
[docs/public-api.md](docs/public-api.md).

## Reading further

- [The glossary](CONTEXT.md): what each word of the project means.
- [The decisions](docs/decisions.md): every decision, with a link to where its answer is written.
- [The personas and their use cases](docs/persona/personas.md).
- [How to contribute](HOWTOCONTRIBUTE.md), which follows [the organisation's rules](https://github.com/Holo-Org/.github/blob/main/CONTRIBUTING.md).
- [Security policy](SECURITY.md).
