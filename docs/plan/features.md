# Additional features: selection and ownership

- Status: Declared at the Plan milestone. It can be revised once, at the MVP (14 Dec 2026), then it is
  frozen.
- Date: 2026-11-30

## The rule we must meet

With M = 4 members, the selected features must total **D ≥ 8**. A feature counts only when **all** of its
acceptance criteria can be observed, so we declare what we can finish and keep candidates in reserve.

## Declared selection: D = 15

| Feature | D | Feature lead | What the feature lead learns from it (feature lead to correct) |
| --- | :-: | --- | --- |
| ENG-TEMPLATES · Shareable templates | 3 | P1 | Designing a versioned, portable file format, and validating untrusted input at import |
| ENG-ADR · Architecture decision records | 1 | P2 | Recording a decision with real alternatives and the cost accepted |
| SEC-GDPR · Personal data compliance | 2 | P2 | Mapping personal data across the system; export and deletion that really delete |
| SYS-HEALTH · Health checks | 1 | P3 | Bounded checks on each dependency, without leaking secrets |
| SYS-SECRETS · Secrets management | 1 | P3 | Secret scanning over history; secrets reaching services without files |
| SYS-RELEASE · Release automation, **Nix variant** | 2 | P4 | Versioned, traceable and reversible releases built by Nix |
| SYS-BACKUP · Backup and restore | 2 | P4 | Scheduled backups and a restore an evaluator can run |
| SYS-K8S · Container orchestration, **Nix variant** | 3 | P4 | Orchestrating replicas with NixOS and `systemd` instead of Kubernetes |

Points per feature lead: P1 3, P2 3, P3 2, P4 7. P4 leads the most by choice, since the infrastructure is
the technical question P4 defends. Points say who answers for a feature, not who builds it. Anyone builds
anything except pinned tasks, and every feature worth 2 points or more gets a feature partner, so that it
never rests on one person
([How do we count each member's share of the work?](https://github.com/Holo-Org/Area/issues/25)).
The partners are named in
[Which declared features serve our use cases, and what changes at the MVP revision?](https://github.com/Holo-Org/Area/issues/24).
Moving or dropping one of P4's features is reviewed at the MVP revision.

Domains: 2 engineering, 1 security, 5 systems. The subject asks for several domains when possible; the
reserve below is where the balance can improve at the MVP.

## The two variants

Both follow from [ADR-0002](../adr/0002-nix-instead-of-docker-compose.md). The teaching staff accept any
divergence the team can defend. Their written agreement on these two, as on ADR-0001 and ADR-0002, is a
ticket of the [wayfinder map](https://github.com/Holo-Org/Area/issues/6):
[Get the teaching staff's written agreement on our divergences from the subject](https://github.com/Holo-Org/Area/issues/20).

**SYS-K8S, Nix variant.** No Kubernetes manifests: the orchestration is declared in the flake, as NixOS
services. Three adapted acceptance criteria:

- the server runs as several instances and keeps answering when the evaluator kills one;
- configuration and secrets come from the orchestrator, not from images or committed files;
- the group diagnoses a deliberately broken component with `systemctl` and `journalctl`.

**SYS-RELEASE, Nix variant.** OCI images are still built by Nix and published, for the Docker Compose
path. The deployment itself runs Nix closures, not images. The reasons, alternatives and security
consequences are in
[What does the SYS-RELEASE Nix variant keep, and where does it diverge?](https://github.com/Holo-Org/Area/issues/19)
Four criteria are kept, one of them extended, and two are adapted:

- **As written:** every integration into `main` builds the server and web-client images once, tags them
  with the commit and publishes them to GHCR; the evaluator pulls one by its tag.
- **As written, and extended:** a version tag produces a release with its images, the signed APK and a
  changelog since the previous release. The release also names the Nix store paths it deploys.
- **Adapted:** the deployment runs the release's Nix closures, fetched signed from a binary cache, and the
  host has local builds disabled. The product reports its tag, commit and store path, and the evaluator
  matches them to a release.
- **Adapted in mechanism:** a deployment whose post-deployment check fails switches the host back,
  without human action, to the NixOS system it ran before, by the store path it recorded before
  switching. The check verifies the reported commit and one real query against the database, and never
  uses SYS-HEALTH.
- **As written:** `nix run .#redeploy -- vX.Y.Z`, also a workflow action, redeploys any earlier release,
  and the evaluator runs it.
- **As written:** a live badge in the README shows the state of `main`.

## Reserve, for the MVP revision

| Order | Features | D |
| --- | --- | :-: |
| First | ENG-ADMIN 2, ENG-ASYNC 3, ENG-EXT 2, SEC-CRYPTO 2, SEC-DEPS 1 | 10 |
| Then | ENG-RETRY 2, SEC-AUTH 2, SYS-OBS 3 | 7 |

## Not selected

AI-EVAL, AI-GUARD, AI-MULTIMODAL, AI-NODE, AI-PROMPT, AI-REVIEW, SEC-SSRF, SEC-THREAT.

## Progress expected at the MVP

The MVP must show observable progress on at least a third of the declared points, so **5 of 15**. The
[task breakdown](task-breakdown.md) plans ENG-ADR (1), SYS-SECRETS (1), SYS-HEALTH (1) and SYS-BACKUP (2)
before 14 Dec.
