# Do we keep coding agents working tickets, guided by the shared skills?

| | |
| --- | --- |
| Ticket | [Do we keep coding agents working tickets, guided by the shared skills?](https://github.com/Holo-Org/Area/issues/70) |
| Lead | Everyone |
| Ready by | Defence: Final, Mon 18 Jan 2027 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/70#issuecomment-7498365302) |
| Verdict | **Keep**: each member's agent is that member's own tool, paid and answered for by them; the rules are trusted, not enforced |
| Evidence taken | 7 December 2026 |
| Criteria | [18. Coding agents](../plan/criteria.md#18-coding-agents) |

## The need

The subject casts the team as software architects, whose goal is "neither to reinvent the wheel nor to
write numerous lines of code". It also asks that "every member explains their own contribution", that "the
repository history supports that explanation, it does not replace it", and that "evaluators must be able to
verify any of your claims live". The four subject texts contain no rule on using AI tools to build the
project. Epitech's own policy on students' use of AI could not be found; one undated page calls AI "un
objet pédagogique transversal" and sets no rule.

What the team settled on 7 December, in the grilling on the ticket:

| Point | Decision |
| --- | --- |
| Which tools | Any coding agent. The shared skills and `AGENTS.md` are the contract. The whole team uses Claude and Claude Code today |
| Attribution | No agent trailer and no label: the member who pushes a change is its author and answers for it |
| What an agent may do | Take an `acting: agent` ticket ("Fully specified; a fresh agent session can take it as written") and open a pull request. A member reviews it and runs `/merge` |
| What an agent never does | Merge, resolve a HITL ticket by answering in place of a member, or hold a secret or signing key |

## The alternatives

| Alternative | Gate: free for the team | Gate: maintained | Argued |
| --- | --- | --- | --- |
| Coding agents that take tickets and open pull requests | **Unknown.** Claude Code is not on Claude's Free plan; it comes with the paid Pro and Max plans. Whether the members pay for it themselves is not recorded. GitHub's plan for verified students is free and includes limited "chat and agent usage", which may or may not cover this use | Yes | Yes |
| Assistants used in chat, with no access to the repository | Yes: free tiers exist | Yes | Yes |
| Completion in the editor only | Yes: unlimited completions on GitHub's plan for verified students | Yes | Yes |
| No AI assistance | Yes | n/a | Yes |

The first alternative's gate has to be settled by the team: if each member pays for their own plan, the
current decision fails "free for the team", whatever the rest of this case says.

## The criteria and the evidence

### Every change an agent drafts is reviewed, merged and explained by a member (decisive)

Reviewed and merged: the `review` ruleset requires an approval from a member other than the last pusher, and
only the merge bot can update `main`, on a member's `/merge`. These hold for every alternative: an agent
pushes under its member's account, so another member approves.

Explained: nothing checks it. The only controlled study of learning with an AI assistant is Anthropic's own
(Shen and Tamkin, [arXiv 2601.20245](https://arxiv.org/abs/2601.20245), January 2026): 52 mostly junior
engineers learning an unfamiliar library scored 50% on a comprehension quiz with AI help against 67%
without (p = 0.01), the gap largest on debugging, with no significant time saved. Those who asked for
explanations kept their understanding. It tested a chat assistant, not an agent; its authors say agentic
tools "could have more pronounced effects". It is by the vendor of the tool this team uses.

Since no trailer or label marks an agent's work, the repository cannot show which changes an agent drafted.
The Bootstrap's mobile spike is one known case: its time log shows a coding agent doing the work with the
member's approvals, so its timings measure the agent, not the member
([selection-frontend.md](../plan/selection-frontend.md)).

All four alternatives can meet this criterion; agents put it most at risk, and nothing measures it.

### An agent cannot reach a secret, merge, or answer a ticket in a member's place (decisive)

| | Secret | Merge | Answer or close a ticket |
| --- | --- | --- | --- |
| Agents, on a member's machine | **Can**: it runs with the member's files, environment and tokens. Claude Code's own documentation: "a Bash command you approve can still write anywhere your user account can" | **Can** post `/merge` with the member's token: the bot accepts any member with write access. It cannot merge the member's own pull request, which needs someone else's approval, but it can merge another member's approved one | **Can**, with the member's token |
| Chat with no repository access | Only what the member pastes | No | No |
| Completion only | Reads the open files; runs nothing | No | No |
| None | No | No | No |

The settled rules forbid all three, but nothing enforces them. The repository has no shared agent settings
(no `.claude/settings.json` outside a spike), and whether a GitHub token can be scoped to open pull requests
without the right to approve or comment is not known. Claude Code's cloud sessions keep GitHub credentials
out of the machine the agent runs on and refuse branch deletions and tag pushes, but nothing in the project
requires them.

**Both alternatives with no repository access do better on this criterion**, by construction.

### Time saved on the tickets marked `acting: agent` (supporting)

Four tickets carry `acting: agent`, all research questions, closed 6 minutes, 9 minutes, 31 minutes and
about 5 days after they were opened. No code task has carried the label yet. Every other ticket was also
worked with an agent, so the project has no baseline without one.

The published evidence does not settle it for this team:

- METR's controlled trial (arXiv 2507.09089, July 2025): 16 experienced developers on their own mature
  repositories took 19% longer with AI (interval +2% to +39%). Its authors say small greenfield projects and
  unfamiliar code bases may see "substantial speedup"; this team is that case. Their February 2026 follow-up
  calls its own new data "only very weak evidence".
- Peng et al. (arXiv 2302.06590, 2023): one task, 55.8% faster with completion.
- Cui et al. (*Management Science*, read second-hand): 26% more tasks completed across three companies.
- No study of agents that take a ticket and open a pull request, on a small team, was found.

### The same conventions apply whatever the tool (supporting)

`AGENTS.md` is read by several tools; the skills live in `.claude/skills/`, Claude Code's format, and which
other tools read them is not established. The organisation's lint checks every pull request the same way,
whoever or whatever wrote it.

### Security cost (decisive)

The OWASP Top 10 for LLM Applications 2025 names the two risks here: prompt injection (LLM01), where "an LLM
takes in external content" carrying instructions, and excessive agency (LLM06), whose prevention includes
least privilege, human approval and authorisation "enforced downstream", not by the model. Invariant Labs
documented the pattern on GitHub in May 2025: a malicious issue in a public repository led an agent with a
token covering private repositories to publish their content in a pull request.

Scenario: an instruction planted in an issue or a pull request does not lead to a merge, a leaked secret or a
ticket closed in a member's place.

- **Area's tracker is public**: any GitHub user can open an issue or comment, and an `acting: agent` ticket
  is meant to be taken "as written". No text from outside the team has been posted so far.
- **What limits it today**: a merge of the member's own pull request still needs another member's approval.
  Nothing else in the table above is blocked.
- **Not reproduced.** Planting an instruction for a live agent session is an experiment of its own, on a
  throwaway repository; it is condition 1 below.

Chat and completion have no tool to act with, so a planted instruction can at worst produce bad code that a
member pastes and a reviewer reads. They are cheaper on this criterion too.

### Learning cost (decisive)

Every member uses Claude Code, by choice. Moving to chat or completion costs little to learn; what it costs
is the work the agents do now, which cannot be measured (see above). The learning the subject cares about is
the members' own understanding of what they push, and there the evidence, thin as it is, points against
delegating the writing.

## Verdict

**Keep.** Assistants with no access to the repository do better on two decisive criteria, what an agent can
reach and the security cost. Agents do better on what the team gets done, which nobody can measure.

The team settled the split on 7 December 2026, and the gate with it:

- **There is no team agent.** Each member uses a coding agent of their own choosing, on their own
  subscription; the project neither pays for one nor shares one. The gate "free for the team" holds: the
  team pays nothing, as for each member's editor.
- **A member answers for their tool.** An agent is a tool the subject does not forbid, and handling it
  appropriately is the duty of the member using it, as with any other tool on their machine. The rules
  above (no merge, no answer to a decision ticket in a member's place, no secret) bind the member through
  their agent.

So the rules are **trusted, not enforced**: nothing in the repository stops an agent running with a member's
token from doing what the member could. What limits the damage is the same for every member: another member
approves every pull request, and only the merge app writes to `main`.

The three measures that would have enforced the rules, a planted-instruction test, agents without the
member's credentials, and a shared settings file, are left to each member for their own setup.

## Negative consequences accepted

- **No record of what an agent wrote.** Attribution by pusher keeps the history honest about responsibility
  and silent about tools, so time saved can never be measured from the repository.
- **Members understand less of what they push** if they let the agent write without asking for explanations,
  which is what the one study about learning measured.
- **Review load grows** with every agent pull request, against a limit of three in review.

## The product under assistants with no access to the repository

Members write the code and the tickets themselves, pasting context into a chat assistant and copying back
what they keep. The `acting: agent` label disappears, and the Nix tasks kept "agent-ready" by
[How do we count each member's share of the work?](https://github.com/Holo-Org/Area/issues/25) become
ordinary tasks. The wayfinder, grilling and ticketing skills become checklists a member follows by hand,
since they assume access to the tracker. No token, file or terminal is within a model's reach, and a planted
instruction in a public issue reaches a member's eyes first. Output per member falls by an amount nobody can
measure on this project.

## Review trigger

- Any agent action that merged, commented `/merge`, closed or answered a ticket, or touched a secret.
- The first issue or comment on Area from outside the team.
- A member unable to explain a change they pushed, at a Monday planning or at a defence.

## Sources

- Subject: `area-project.txt`, the role and the individual defence. Epitech:
  <https://www.epitech.eu/2026/03/06/epitech-ia-pedagogie-active/>.
- The grilling comment on [#70](https://github.com/Holo-Org/Area/issues/70); the organisation's
  `docs/agents/triage-labels.md`; `AGENTS.md`.
- Claude Code security, <https://code.claude.com/docs/en/security>, read 7 December 2026; Claude plans,
  <https://support.claude.com/en/articles/11049741-choosing-a-claude-plan>; GitHub Copilot plans,
  <https://docs.github.com/en/copilot/concepts/billing/individual-plans>.
- OWASP Top 10 for LLM Applications 2025, <https://genai.owasp.org/llm-top-10/>; Invariant Labs,
  <https://invariantlabs.ai/blog/mcp-github-vulnerability>, 26 May 2025.
- METR, arXiv 2507.09089 v2, and <https://metr.org/blog/2026-02-24-uplift-update/>; Peng et al., arXiv
  2302.06590; Cui et al., *Management Science*, doi 10.1287/mnsc.2025.00535; Shen and Tamkin, arXiv
  2601.20245, and <https://www.anthropic.com/research/AI-assistance-coding-skills>.
- Project data: the `acting:` labels, from [`evidence/process-metrics.py`](evidence/process-metrics.py).
