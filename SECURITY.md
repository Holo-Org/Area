# Security

## Reporting a vulnerability

Report it privately, through
[Report a vulnerability](https://github.com/Holo-Org/Area/security/advisories/new)
on this repository's Security tab. It opens a draft security advisory that only
the maintainers can read. Do not open a public issue, pull request or comment
about it.

Say which part is affected (the server, the web client, the Android application,
or the deployment), how to reproduce it, and what an attacker gains.

A secret of this project found anywhere public, such as a key, a token or a
password, is reported the same way.

## A leaked secret

This is for the members. A secret has leaked once it is anywhere but where it is
kept: in a commit, even one that was never merged, in an issue, a log or a chat.

1. Rotate it: revoke it at the service that issued it, and issue another.
2. Then delete the copy that leaked. Deleting first leaves a secret that works in
   the hands of whoever read it.

A key of the organisation, which only an owner of the organisation can rotate,
goes to P4 the same day.

The key that signs the APK cannot be rotated without a cost: Android refuses an
update signed with another key, so everyone who installed the application has to
uninstall it before installing the next one.

[`.env.example`](.env.example) names every secret and says where it comes from.
gitleaks looks for one in every commit, before a push and in CI, but it only
recognises some formats: a push that passes proves nothing.

## What happens next

The conversation stays in the draft advisory. A confirmed vulnerability rated
critical or high is worked on the day it is confirmed, ahead of other work in
progress. The advisory is published once the fix is released, crediting the
reporter unless they ask otherwise.

## Supported versions

Fixes land on `main` and ship in the next release. Earlier releases are not
patched.
