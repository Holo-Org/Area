---
name: pr-and-issue-voice
description: How to write the body of a pull request or an issue. Use whenever drafting, rewriting, or reviewing a PR description or an issue body, including when breaking a plan into tickets or preparing a change for review.
---

# Before writing: look for a template

Never draft a body from scratch before checking whether the project already defines one.

Look for template files in the repository:

- `.github/PULL_REQUEST_TEMPLATE.md` or `.github/pull_request_template.md`, and several variants under `.github/PULL_REQUEST_TEMPLATE/`
- `.github/ISSUE_TEMPLATE/*.md` and `*.yml`, or a single `.github/ISSUE_TEMPLATE.md`
- `.gitlab/merge_request_templates/*.md` and `.gitlab/issue_templates/*.md`

Then look for written conventions in the project's own documentation — `CONTRIBUTING.md`, files under `docs/`, a project `CLAUDE.md`. A convention described in prose counts as a template even when no template file exists.

When several templates could apply, pick the one whose purpose matches the change and say which you picked. Ask me when the choice is genuinely ambiguous.

## Following a template

The template decides the structure. The rules below decide the prose that goes inside it.

- Keep its sections, their order, and their headings exactly as they are, and add none of your own.
- Keeping a section is not a reason to fill it. When one does not apply to this change, leave it exactly as the template has it — empty — rather than padding it with filler or `N/A`. An empty section tells the reader the template was followed and this part did not apply; invented content tells them nothing and costs them the time to read it.
- A section asking for context, motivation, or rationale wants the **change's own** rationale, written in the body's voice. That is ordinary content, not session context, and it never licenses referring to our conversation.
- Only in an **issue** does such a section also qualify as the section that may hold session context under the exception below. A PR template never does, whatever its sections are called.
- Leave the template's HTML guidance comments (`<!-- ... -->`) in place.
- Remove checklist entries that do not apply to this change. Keep the ones that do, ticking only what has actually been done and can be pointed to; leave the rest unticked for me.

# Whose voice the body is in

The body is never you speaking, and it is never addressed to me.

- In a **pull request**, the PR itself speaks, introducing its own changes.
- In an **issue**, the issue speaks, in the voice of the subject of its user story.

Write it that way throughout. No first person for yourself, no second person for me.

# The reader has not seen our conversation

Nobody reading the PR or the issue can see how it was produced, so nothing may depend on that.

- Never explain a change in terms of decisions we reached together: "this change was introduced because we decided…", "as discussed", "per your request", "following your feedback". Delete such sentences entirely rather than rewording them.
- Never refer to me, to yourself, or to the session.
- Do not carry over framing that only makes sense to someone who watched the work happen — "as mentioned earlier", "the approach we settled on", "the original attempt".

State what the change does and why it is correct on its own terms.

# Where session context is allowed

Context from our conversation may appear in exactly two places:

- a **comment** on the issue — never in the issue body;
- a section of the body that exists specifically to hold it.

It is never allowed in a PR body.

Where you do write it, write it for someone who has seen none of it: be explicit, and quote what you are referring to with `>` characters, 4chan greentext style.

```text
> the field stays nullable until the backfill finishes

Scoping the validation to the migration window follows from that, rather than
rejecting the null outright.
```
