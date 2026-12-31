# Persistence and accounts

What the server stores, who may read it, and how a person signs up, confirms an address and stays signed in.
The words are those of the [glossary](../CONTEXT.md).

## The database

Everything the server keeps is in one PostgreSQL 18 database. The API process and the hook worker share it and
exchange nothing else: a run the worker records is a row the API reads.

Two roles reach it. `area_owner` owns the tables and applies the migrations. `area_app`, the role of both
processes, reads and writes rows and cannot change the schema.

The migrations are in [`server/db/migrations`](../server/db/migrations), numbered, each with its way back. The
queries are in [`server/db/queries`](../server/db/queries), and sqlc generates their Go code from them. Both
take the schema from the migrations, so a column exists in one place.

### What an account owns

Every row below belongs to one account, directly or through a workflow, and disappears with it.

- `accounts`: the username, the address, when it was confirmed, and the password's hash.
- `email_codes`: the live confirmation code of an account, as a salted hash. There is at most one.
- `sessions`: one row per sign-in, with the SHA-256 of its token. The token itself is not stored, so a copy of
  the database signs nobody in.
- `external_identities`: a person as a provider knows them, unique by provider and subject. The Discord
  connector reads the owner's Discord user id from here.
- `subscriptions`: the services an account has set up. Nothing writes it yet.
- `workflows`: the name, the owner and whether the workflow is enabled.
- `nodes`: the trigger, the condition and the reactions of a workflow, as a tree. Each node points at its
  parent, a reaction after the condition carries its branch, and the settings are a JSON object by parameter
  identifier. The labels beside them hold what the owner saw when choosing, such as a channel's name.

### What the hooks and the runs write

- `hooks`: one per enabled workflow, with its cursor, the floor it never reads below, and a fingerprint of the
  trigger it was made for. A workflow whose trigger changes gets a new hook.
- `hook_occurrences`: every occurrence a hook has seen. Its key, the hook and the occurrence together, is what
  keeps a workflow from starting twice.
- `runs`: one per occurrence, with its outcome, the values the trigger published and what became of each
  reaction. An unfinished row is work to do: the table is also the queue the worker takes runs from.

The occurrence, its run and the cursor that moves past it are written in one transaction. A crash leaves all
three or none, so an occurrence is neither lost nor started twice. [Workflows and runs](workflows.md) says what
happens after that.

A run keeps the values the trigger and the reactions published, which can be personal, such as the title of a
pull request. It needs them to go on after an interruption. The API never returns them.

## Accounts

A local account has a username, an address and a password. Its rules, with the limits below, are in
[`server/accounts`](../server/accounts), and every limit is a field of `Limits`.

### Registration

A password holds 15 to 128 characters, is not in a list of known common ones, and does not contain the
username. There is no rule on which characters it uses. It is hashed with Argon2id at the minimum OWASP
recommends (19 MiB, 2 passes), at most two at a time, so that sign-ins cannot exhaust the server's memory.

Registration answers the same whether or not the address already belongs to a confirmed account: the holder of
that address is told by mail instead. A username that is taken is reported, since it is public.

One IP may register 20 times an hour, and one address receives at most 5 mails an hour.

### Confirmation

The server mails a code of 6 digits, valid for 15 minutes and for 5 attempts. A new code replaces the old one
and can be asked for once a minute.

Until then the account is unconfirmed: it can sign in, but it cannot save or enable a workflow. Several people
may register the same address, because an address proves nothing before it is confirmed. The first to confirm
keeps it, and the other sign-ups with that address are deleted. An account still unconfirmed after 7 days is
deleted too.

A server in development mode sends its mail to `localhost:1025`, where `nix run` starts Mailpit. In production
mode it needs an SMTP relay and does not start without one.

### Sessions

Signing in takes the username, or the address once it is confirmed. It returns a random token of 256 bits,
which the client sends as `Authorization: Bearer`. An unknown name and a wrong password answer the same and
cost the same time.

A session ends after 30 minutes without a request that needs it, and 2 hours after the sign-in at the latest.
The server also has longer limits for the Android application, 30 days and 90 days, but it has no way yet to
tell that a password sign-in comes from the application, so every session gets the shorter ones. Signing out
deletes the session at once.

After 4 failures for one account, each further one doubles a wait, up to 15 minutes. One IP may fail 30 times,
then regains 2 attempts a minute. These counts are in memory: a restart forgets them.

The web client keeps the token in `sessionStorage`, so it goes with the tab. The Android application encrypts it
with a key of the Android Keystore.

## The tokens of the services

GitHub and Todoist are reached with personal tokens, which the operator gives the server in its environment, as
[`.env.example`](../.env.example) lists. They stand in for delegated tokens, which each owner would grant from
their own account and could revoke there. Until those exist, this is what a personal token exposes:

- There is one token per service for the whole instance. Every workflow with a Todoist reaction creates its tasks
  in the account the token belongs to, whoever owns the workflow.
- Any confirmed account can watch the repositories listed in `AREA_GITHUB_REPOSITORIES`, and so read the titles
  and links of their pull requests, even in a repository it has no access to on GitHub. List only repositories
  that every account of the instance may read.
- A Todoist token gives full access to its account, where a delegated one could be limited. The GitHub token
  should be a fine-grained one, read-only on issues, for the listed repositories only.
- Whoever reads the environment of the server holds both tokens, and they do not expire on their own. The
  [security policy](../SECURITY.md) says what to do when one leaks.

An instance with these tokens is therefore for people who trust each other and its operator.

Discord is different: AREA posts through its own bot, whose token belongs to no person. The bot only offers an
owner the channels where both of them may write.
