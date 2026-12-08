# Do we keep Discord for the team's communication?

| | |
| --- | --- |
| Ticket | [Do we keep Discord for the team's communication?](https://github.com/Holo-Org/Area/issues/65) |
| Lead | P4 |
| Ready by | Defence: Final, Mon 18 Jan 2027 |
| Status | Decided on 7 December 2026, in [its resolution](https://github.com/Holo-Org/Area/issues/65#issuecomment-7498361889) |
| Verdict | **Keep**, on two conditions |
| Evidence taken | 7 December 2026 |
| Criteria | [14. Team communication](../plan/criteria.md#14-team-communication) |

## The need

The team is in one room on Mondays and Tuesdays only. Wednesdays can be remote, P4 works remotely from 7 to
13 December, and the holidays (20 December to 3 January) are remote by nature. On those days the team needs to
talk, share a screen while pairing or reviewing, and see what GitHub reports.

This is not Discord as a service the product posts to
([How does AREA post to Discord and mention the workflow's Owner?](https://github.com/Holo-Org/Area/issues/38)).

The decision is written nowhere but this case's ticket: [method-and-tools.md](../plan/method-and-tools.md)
lists every other tool and not this one, as the audit in
[Is every decision the project rests on answered somewhere?](https://github.com/Holo-Org/Area/issues/59)
noted.

## The alternatives

| Alternative | Gate: free for four members | Gate: maintained | Argued |
| --- | --- | --- | --- |
| Discord | Yes | Yes | Yes |
| Slack | Yes, Free plan | Yes | Yes |
| Matrix, with Element | Yes on the public `matrix.org` server, or self-hosted | Yes | Yes |
| Microsoft Teams | Free plan, or a school Microsoft 365 account if Epitech provides one (not established) | Yes | Yes |
| E-mail | Yes | Yes | One line, below |

**E-mail** has no voice and no screen sharing, so it fails the second criterion outright.

## The criteria and the evidence

### Free for four members, with the history kept until the Final (decisive)

The project runs from 23 November 2026 to 18 January 2027: 56 days.

| | History on the free plan |
| --- | --- |
| Discord | No limit documented for messages in a server. Discord's support pages could not be read for this case, so this is not confirmed |
| Slack | 90 days of visible history, and since 26 August 2024, messages older than a year deleted. 90 days covers the project |
| Matrix | Kept by the homeserver; no limit on `matrix.org` was found |
| Teams | Not established |

All four pass, as far as could be read.

### Voice and screen sharing for the days the team is not in one room (decisive)

| | On the free plan |
| --- | --- |
| Discord | Voice channels, with screen sharing on by default; Go Live streams at 720p and 30 frames per second, up to 50 viewers |
| Slack | Huddles between two people only |
| Matrix | Element Call; whether `matrix.org` hosts group calls for free was not established |
| Teams | Meetings of up to 60 minutes and 100 participants (read in a search snippet only) |

Slack fails this criterion for a team of four. Teams cuts every call at an hour.

### GitHub notifications reach a channel (supporting)

Discord accepts GitHub's webhook payload as is, at a `…/github` suffix on a channel webhook's address. Slack
has the GitHub app, within the Free plan's 10 integrations. Matrix needs Hookshot, a bridge the team would
host, with a GitHub App and a public address. Teams has a GitHub connector; its plan limits were not checked.

### Every member already uses it (supporting)

Discord is the team's channel today. Nothing records whether any member uses Slack, Matrix or Teams
elsewhere.

### Security cost (decisive)

The vendor's record over three years: on 3 October 2025, Discord disclosed a breach at a third-party
customer-service provider, 5CA, which exposed the government ID photos of about 70,000 users who had appealed
an age check, with names, e-mail and IP addresses, limited billing data and support messages, but no
passwords and no messages beyond support. Slack's, Microsoft's and `matrix.org`'s records were not compiled.
Matrix had a protocol-level flaw in state resolution in 2025 (CVE-2025-49090), fixed by a new room version.

What the chat reaches: whatever members paste, and the webhook address that lets anyone who holds it post to
the channel. It holds no repository credential.

Scenario: where a secret pasted by mistake ends up, who can read it, and how it is removed.

- **Who reads it**: every member of the server, every bot in the channel, and the phones that show it in a
  notification.
- **Removal**: the author deletes the message. Whether Discord keeps a deleted message, and for how long, is
  not stated in anything read for this case; its privacy policy changes on 15 December 2026.
- **The only fix that works is to rotate the secret.** No chat service in the list scans messages for
  arbitrary secrets on a free plan, and none can make the readers forget.

**Not reproduced**: it would mean posting into the team's own server. The answer above holds for every
alternative.

### Learning cost (decisive)

None for Discord. Slack and Teams are familiar tools to many people but nothing records the members' use of
them. Matrix would add a homeserver choice and a bridge to run.

## Verdict

**Keep**, on two conditions:

1. **Write the decision down** in [method-and-tools.md](../plan/method-and-tools.md), with this case as its
   argument.
2. **Write the rule for a leaked secret**: a secret pasted anywhere but the secret store is rotated, then the
   message is deleted. SYS-SECRETS is selected and says nothing about chat today.

No alternative does better on a decisive criterion: Slack fails group voice, Teams limits calls to an hour,
Matrix needs hosting for anything beyond chat.

P4, who leads #65, set the rule on 7 December 2026: rotate first, delete second, and an organisation-level
key, which only an organisation owner can rotate, goes to P4 the same day. T27 (SYS-SECRETS) states it, and
T76 carries it into `HOWTOCONTRIBUTE.md`, which every contributor reads. The row in `method-and-tools.md` is
still to write.

## Negative consequences accepted

- **Discord's retention of deleted messages is unknown.** A pasted secret has to be treated as kept.
- **Conversations are not part of the record.** A decision reached in a call counts only once it is written in
  a ticket (case 10).
- **A consumer service, with a vendor-side breach in 2025** on the data it holds about its users.

## The product under Slack

A Slack workspace on the Free plan, with the GitHub app posting pull requests and issues to a channel. Text
works the same, and the 90 days of history last the project. Calls are between two people only, so the
remote Wednesdays, P4's remote week and the holidays lose the group call and the shared screen during
reviews, or the team pays for a plan.

## Review trigger

- A secret pasted into the chat.
- Discord changes its free plan's history or screen sharing.

## Sources

- Discord: GitHub-compatible webhooks, <https://discord.com/developers/docs/resources/webhook>; Go Live and
  screen share, <https://support.discord.com/hc/articles/360040816151>; account and server caps,
  <https://support.discord.com/hc/en-us/articles/33694251638295>; privacy policy effective 15 December 2026;
  security incident, <https://discord.com/press-releases/update-on-security-incident-involving-third-party-customer-service>.
- Slack Free plan, <https://slack.com/pricing>, history and huddles, read 7 December 2026.
- Matrix: Hookshot, <https://matrix-org.github.io/matrix-hookshot/>; CVE-2025-49090.
- Microsoft Teams free, <https://www.microsoft.com/microsoft-teams/free>, search snippet only.
