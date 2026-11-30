# Which services give students OAuth2 apps without long review delays?

Answers Holo-Org/Area issue #11. Researched on 2026-11-30 from official developer documentation only. "Not documented" means the page I read says nothing on the point; it does not mean the answer is "no".

How to read this file: facts are quoted or paraphrased from the cited page. Every section marked **Judgement** is my opinion, not a documented fact.

## Scope and method

The product needs at least 5 services, at least 3 of them on OAuth 2.0 delegated access, and Actions + REActions >= 10. Demos run locally, often with no public URL. For each service I record:

- whether a student can register an OAuth2 app, and the needed scopes;
- review or verification, with its duration when the docs give one;
- test-user or development-mode limits;
- what can serve as a polling cursor;
- webhooks: public-URL requirement and signature verification;
- rate limits.

I did not read every endpoint of every API. Gaps are listed in "What I could not verify" at the end.

## Summary table

| Service | Student can register? | Review for obvious scopes | Dev-mode limit | Polling cursor | Webhook signature |
|---|---|---|---|---|---|
| GitHub | Yes, no review described | None described | None described | ETag / `Last-Modified`, `since` | HMAC-SHA256 |
| GitLab.com | Yes, no approval described | None described | Not documented | `after` date; integer `id` (cursor use not documented) | Signing token (HMAC-SHA256) or plain secret token |
| Google (Gmail, Calendar, Drive) | Yes | Sensitive: up to 10 days. Restricted: several weeks plus annual reassessment. `drive.file` and `gmail.labels` are non-sensitive | Testing mode: 100 test users, 7-day authorisation expiry | `historyId`, `syncToken`, Drive `pageToken` | Calendar: channel token only. Gmail: via Pub/Sub |
| Microsoft Graph | Yes, needs an Entra tenant | Calendars delegated: no admin consent. Mail: not verified | Not documented | `@odata.deltaLink` | `clientState` only, plus validation-token handshake |
| Discord | Yes | Common scopes: none. Partner-only scopes exist. Privileged intents need approval at 100+ servers | See review column | Snowflake `after` | Ed25519 (application webhooks only) |
| Spotify | Yes | Extended quota: organisations only, 250k MAU, up to six weeks | 5 users, owner needs Premium | `after` Unix ms (recently played), `snapshot_id` (playlists) | No webhooks found |
| Twitch | Yes, needs 2FA | None described | Not documented | Not researched | HMAC-SHA256 |
| Notion | Yes (public integration) | "Marketplace submission or review is not required" | Not documented | `last_edited_time` sort, `start_cursor` | HMAC-SHA256 |
| Slack | Yes | Unlisted distribution: no Marketplace review | Not documented | `oldest` timestamp, `cursor` | HMAC-SHA256 |
| Dropbox | Yes | Production: review once 50 users linked | 500 users, freeze after 50 without applying | `list_folder` cursor | HMAC-SHA256 |
| Strava | Yes, needs a Strava subscription | Review beyond 10 athletes | Single-player, then 10 athletes | `after` epoch (activities) | None documented |
| Todoist | Yes | None described | Not documented | `sync_token` | HMAC-SHA256 |

## GitHub (OAuth App)

Sources: <https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/creating-an-oauth-app>, <https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/scopes-for-oauth-apps>, <https://docs.github.com/en/rest/activity/events>, <https://docs.github.com/en/rest/activity/notifications>, <https://docs.github.com/en/rest/issues/issues>, <https://docs.github.com/en/webhooks/using-webhooks/validating-webhook-deliveries>, <https://docs.github.com/en/webhooks/testing-and-troubleshooting-webhooks/testing-webhooks>, <https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api>

- **Registration**: under "your personal account or under any organization you have administrative access to". The page describes no review. "A user or organization can own up to 100 OAuth apps." Up to 10 callback URLs. Whether localhost callbacks are allowed: not documented on that page.
- **Scopes**:
  - `repo`: "Grants full access to public and private repositories including read and write access to code, commit statuses," and repository webhooks.
  - `public_repo`: "Limits access to public repositories."
  - `admin:repo_hook`: "Grants read, write, ping, and delete access to repository hooks".
  - `notifications`, `read:user`, `user:email` also exist.
  - The scopes page maps none of these to issues or comments. The `X-Accepted-OAuth-Scopes` response header tells you what an endpoint needs.
  - The page describes no scope review. Users see the scopes on the authorisation form and can edit them, so the app must handle receiving less than it asked for.
- **Cursor**:
  - The events endpoints are "optimized for polling with the ETag header". A 304 is returned when nothing is new. The `X-Poll-Interval` header gives the minimum seconds between polls.
  - Events latency is "anywhere from 30s to 6h". A timeline holds at most 300 events from the past 30 days.
  - Issues list: `since` (ISO 8601, "last updated after") and `sort=updated`. The page documents no ETag/304 for this endpoint. Pull requests are returned as issues.
  - Notifications: `Last-Modified` / `If-Modified-Since`, plus a `since` parameter. The page states "These endpoints only support authentication using a personal access token (classic)" and that the list endpoint "does not work with GitHub App user access tokens, GitHub App installation access tokens, or fine-grained personal access tokens". It is therefore doubtful that an OAuth App token can use them. I did not test this.
  - Whether event `id`s increase monotonically: not documented on the pages read.
- **Webhooks**: header `X-Hub-Signature-256`, HMAC hex digest with SHA-256, prefixed `sha256=`, keyed with the webhook secret. A public URL is needed. For local development the docs describe smee.io (unauthenticated, "anyone with your webhook proxy URL can see the payloads") and name ngrok, localtunnel and the Hookdeck CLI.
- **Rate limits**: OAuth app user token 5,000 requests/hour, shared with the user's other tokens and apps. Unauthenticated 60/hour per IP. Whether 304 responses count: notifications and events pages say a 304 does not count against the limit (notifications: "leaving your current rate limit untouched"; events: "doesn't count against your rate limit").
- The scopes page suggests considering a GitHub App with fine-grained permissions. I did not research GitHub Apps further.

## GitLab.com

Sources: <https://docs.gitlab.com/integration/oauth_provider/>, <https://docs.gitlab.com/user/project/integrations/webhooks/>, <https://docs.gitlab.com/api/events/>, <https://docs.gitlab.com/user/gitlab_com/#gitlabcom-specific-rate-limits>, <https://docs.gitlab.com/user/gitlab_com/rate_limits/>

- **Registration**: Edit profile > Access > Applications > Add new application. The page describes no approval step for user-owned applications. Localhost redirect rules: not documented. "You can use a non-SSL URL instead, but you should use an SSL URL."
- **Scopes**: `api` ("complete read/write access"), `read_api`, `read_user`, `read_repository`. No review described.
- **Tokens**: "By default, access tokens expire after two hours (7200 seconds)", refreshable.
- **Cursor**: Events API accepts `after` / `before` (dates) and `sort`. Events have an integer `id`, but the page does not say how ids are assigned or whether they can be a cursor. Pagination parameters are documented only on `GET /users/:id/events` (`page`, `per_page`, default 20). Keyset pagination is not mentioned.
- **Webhooks**: creating a project webhook needs Maintainer or Owner. The plain `X-Gitlab-Token` header is "sent as plain text" and the docs say it "provides weaker security guarantees than a signing token". A signing token produces a `webhook-signature` header: space-separated `v1,{base64}` HMAC-SHA256 signatures over `{message_id}.{timestamp}.{body}`; check `webhook-timestamp` for replay. Whether GitLab.com refuses webhook URLs on local networks: not covered on the page I read.
- **Rate limits** (the page is hard to reconcile): the Free plan row shows a 100/min burst limit "in effect" and 5,000/hour sustained, while another row reads "2,000 requests each minute" for authenticated API traffic. Webhooks: 500 calls/min in a Free top-level namespace; 100 webhooks per project.

## Google (Gmail, Calendar, Drive)

Sources: <https://developers.google.com/identity/protocols/oauth2/production-readiness/sensitive-scope-verification>, <https://developers.google.com/identity/protocols/oauth2/production-readiness/restricted-scope-verification>, <https://support.google.com/cloud/answer/15549945>, <https://support.google.com/cloud/answer/9110914>, <https://developers.google.com/workspace/gmail/api/auth/scopes>, <https://developers.google.com/workspace/drive/api/guides/api-specific-auth>, <https://developers.google.com/workspace/gmail/api/guides/sync>, <https://developers.google.com/workspace/gmail/api/guides/push>, <https://developers.google.com/workspace/gmail/api/reference/quota>, <https://developers.google.com/workspace/calendar/api/guides/sync>, <https://developers.google.com/workspace/calendar/api/guides/push>, <https://developers.google.com/workspace/calendar/api/guides/quota>, <https://developers.google.com/workspace/drive/api/guides/manage-changes>

- **Registration**: yes, via a Google Cloud project and consent screen.
- **Scope classification** (documented):
  - Gmail: `gmail.readonly` Restricted; `gmail.modify` Restricted; `gmail.metadata` Restricted; `gmail.compose` Restricted; `gmail.send` Sensitive; `gmail.labels` Non-sensitive.
  - Drive: `drive.file` Non-sensitive; `drive.appdata` Non-sensitive; `drive`, `drive.readonly`, `drive.metadata.readonly` Restricted.
  - Calendar: the Calendar scope pages I read (auth page and the scope index) give no sensitivity label. A search summary said `calendar.events` is sensitive, but I found no primary page stating it. Treat as unverified. The Cloud Console shows the classification when scopes are added (per the verification FAQ).
- **Verification and delays**:
  - Sensitive: "can take up to 10 days to complete". Brand verification must come first: automated review "usually completes in a few minutes", or "typically takes 2-3 business days" when branding changed. A published branding status is required before requesting data-access verification.
  - Restricted: "can potentially take several weeks to complete". Apps accessing restricted data "from or through a third-party server" need a security assessment by an empanelled assessor (CASA / App Defense Alliance), re-verified "at least every 12 months". The page gives no cost.
  - Exceptions listed: personal use, development or testing projects, service-owned data, internal use.
- **Testing mode (unverified app)**: limited to "up to 100 test users listed in the OAuth consent screen". "Authorizations by a test user will expire seven days from the time of consent." Separately, an unverified published app is capped at "100 new users in total", for the project's lifetime, and "can't be reset or changed".
- **Cursors**:
  - Gmail: `history.list` with `startHistoryId`. "History records are typically available for at least one week and often longer"; an expired id gives HTTP 404 and "your client must perform a full sync".
  - Calendar: `nextSyncToken` stored from the last page of a full list, sent back as `syncToken`; `410` means wipe and resync. Query parameters on incremental syncs are restricted.
  - Drive: `changes.getStartPageToken`, `changes.list`, store `newStartPageToken`.
- **Push**:
  - Gmail: Cloud Pub/Sub; must grant publish rights to `gmail-api-push@system.gserviceaccount.com`; `watch` must be renewed "at least once every 7 days" (daily recommended); max one notification per second per watched user. The subscription can be webhook push or "a pull (that is, initiated by your app)"; the page does not state outright that pull needs no public endpoint. Delivery can be delayed or dropped, so fall back to `history.list`.
  - Calendar: `watch` channel; address "must use HTTPS" with a valid certificate (self-signed rejected); "no automatic way to renew" a channel. Verification is only the optional `X-Goog-Channel-Token`; the page documents no signature.
  - Drive: `changes.watch` sends no change details; poll `changes.list` afterwards. Channel and expiry details are on another page I did not read.
- **Rate limits**: Gmail 1,200,000 quota units/min/project and 6,000 units/min/user; `history.list` costs 2, `messages.list` 5, `messages.get` 20 (60 for full/raw), `messages.send` 100. Calendar 10,000 requests/min/project and 600/min/user, `403` or `429` `usageLimits`.

## Microsoft Graph (Outlook mail and calendar, OneDrive, To Do)

Sources: <https://learn.microsoft.com/en-us/entra/identity-platform/quickstart-register-app>, <https://learn.microsoft.com/en-us/entra/identity-platform/reply-url>, <https://learn.microsoft.com/en-us/entra/identity-platform/publisher-verification-overview>, <https://learn.microsoft.com/en-us/graph/delta-query-overview>, <https://learn.microsoft.com/en-us/graph/change-notifications-overview>, <https://learn.microsoft.com/en-us/graph/change-notifications-delivery-webhooks>, <https://learn.microsoft.com/en-us/graph/permissions-reference>, <https://learn.microsoft.com/en-us/graph/throttling-limits>

- **Registration**: the quickstart lists as prerequisites "An Azure account that has an active subscription" (a free account is linked), at least the Application Developer role, and a workforce or external tenant ("You can use your Default Directory"). Account types include personal Microsoft accounts. The page describes no review.
- **Redirect URIs**: `http://localhost` is accepted; the port is ignored when matching localhost. Wildcards and query parameters are not allowed for apps that sign in personal accounts. Registering an `http://127.0.0.1` URI needs the manifest editor.
- **Scopes**: delegated `Calendars.Read` and `Calendars.ReadWrite` show admin consent required "No" and are available for personal Microsoft accounts. I could not read the `Mail.*` and `Files.*` rows (the page is 579k characters), so their consent requirements are **not verified**.
- **Verification**: publisher verification needs a verified Microsoft AI Cloud Partner Program account, and "Apps that are registered by using a Microsoft account can't be publisher verified". Where risk-based step-up consent is enabled, users in other tenants "can't consent to most newly registered multitenant apps that aren't publisher verified". Single-tenant use in the registering tenant is not covered by that note. Time for publisher verification: "in minutes" once the prerequisites are met (docs' wording).
- **Cursor**: delta query `@odata.deltaLink`, supported for `message`, `event`, `driveItem`, `todoTask`, `mailFolder`, and others. Directory-object tokens last seven days; for Outlook entities "the upper limit isn't fixed" and depends on a token cache. `410 Gone` means a full resync. Replays are possible, so make processing idempotent.
- **Webhooks (change notifications)**: "you must create a publicly accessible, HTTPS-secured endpoint"; subscription creation sends a `validationToken` that must be echoed within 10 seconds; each notification carries `clientState`, which you compare with the secret you set. No signature is documented. Acknowledge with 2xx within 3 seconds; retries last up to 4 hours. Maximum subscription lifetime for Outlook message, event and contact: 10,080 minutes (under 7 days); for rich notifications 1,440 minutes. Max 1,000 active subscriptions per mailbox. Latency: messages under 1 minute on average, 3 minutes maximum.
- **Rate limits**: the Outlook-specific numbers were not on the part of the throttling page I could read. General behaviour: `429 Too Many Requests` with `x-ms-throttle-*` headers.

## Discord

Sources: <https://docs.discord.com/developers/topics/oauth2>, <https://docs.discord.com/developers/events/gateway#privileged-intents>, <https://docs.discord.com/developers/resources/message#get-channel-messages>, <https://docs.discord.com/developers/events/webhook-events>, <https://docs.discord.com/developers/topics/rate-limits>

- **Registration**: the `redirect_uri` must be one "you registered when creating your application". No review for the common user scopes is mentioned.
- **Scopes needing approval**: `rpc*`, `dm_channels.read`, `identify.premium`, `voice`, `applications.builds.upload` are "only available to approved partners"; `relationships.read` needs a Social SDK request; `activities.read/write` are "not currently available for apps".
- **Tokens**: example `expires_in` 604800 (7 days), refreshable.
- **Reading messages**: `GET /channels/{id}/messages` takes `after` (snowflake), `before` or `around` (mutually exclusive), `limit` 1-100, newest first. It needs `VIEW_CHANNEL` and `READ_MESSAGE_HISTORY`. Without the `MESSAGE_CONTENT` privileged intent an app receives empty `content`, `embeds`, `attachments` and `components`.
- **Privileged intents**: `GUILD_MEMBERS`, `GUILD_PRESENCES`, `MESSAGE_CONTENT`. "Apps with fewer than 10,000 users can access privileged intents by enabling them in the Developer Portal"; verified apps (required at 100+ guilds) need intent approval.
- **Webhooks**: Discord's application webhook events cover Application Authorized/Deauthorized, Entitlements, Lobby Messages and Game Direct Messages. Channel-message events are not in that list; those come through the Gateway, which I did not research here. Application webhooks need "a public endpoint", a `PING` answered with 204, `X-Signature-Ed25519` + `X-Signature-Timestamp` verification, and a reply within 3 seconds.
- **Rate limits**: "up to 50 requests per second" globally for bots; per-route buckets via `X-RateLimit-*`; 10,000 invalid requests (401/403/429) per 10 minutes per IP before a temporary ban.

## Spotify

Sources: <https://developer.spotify.com/documentation/web-api/concepts/quota-modes>, <https://developer.spotify.com/documentation/web-api/tutorials/february-2026-migration-guide>, <https://developer.spotify.com/documentation/web-api/reference/get-recently-played>, <https://developer.spotify.com/documentation/web-api/concepts/playlists>, <https://developer.spotify.com/documentation/web-api/concepts/scopes>, <https://developer.spotify.com/documentation/web-api/concepts/rate-limits>

- **Registration**: yes. New apps start in development mode. "Up to 5 authenticated Spotify users" with an allowlist; "The app owner must have a Spotify Premium account". The February 2026 guide repeats the Premium requirement and the 5-user cap for new apps (new rules from 11 Feb 2026, existing apps migrated 9 Mar 2026).
- **Extended quota mode** (unlimited users): "only accepts applications from organizations (not individuals)", legally registered, launched service, "at least 250k MAUs"; after approval, the app review "can take up to six weeks". Not realistic for a student project.
- **Scopes**: `user-read-recently-played`, `user-read-playback-state`, `user-modify-playback-state`, `playlist-modify-*`, `playlist-read-private`, `user-library-read/modify`. The scopes page mentions no review.
- **Cursor**: recently played accepts `after` / `before` as Unix milliseconds, max 50 items, response carries a `cursors` object. Playlists carry a `snapshot_id`; the page says it identifies a playlist version for targeting changes and does not call it a change-detection mechanism.
- **Feb 2026 changes**: playlist items are "only returned for playlists the user owns or collaborates on"; several browse, batch and profile endpoints were removed; search `limit` capped at 10. The recently played endpoint is not listed as removed.
- **Webhooks**: I found none in the official docs. The only statement that none exist is a community post from a Spotify reply, which is not a primary doc page and may be dated. Treat as "none documented".
- **Rate limits**: rolling 30-second window per app, `429` with `Retry-After`. The numeric limit is not given.

## Twitch

Sources: <https://dev.twitch.tv/docs/authentication/register-app/>, <https://dev.twitch.tv/docs/eventsub/>, <https://dev.twitch.tv/docs/eventsub/handling-webhook-events/>, <https://dev.twitch.tv/docs/eventsub/handling-websocket-events/>, <https://dev.twitch.tv/docs/api/guide/#twitch-rate-limits>

- **Registration**: verify the account by email and enable two-factor authentication. The page describes no manual review. Localhost redirect rules: not documented on that page. Review or dev-mode limits for the scopes: not documented on the pages read.
- **Webhooks (EventSub)**: callback "must use SSL and listen on port 443" and be reachable from the internet. HMAC-SHA256 over message id + timestamp + raw body, compared with `Twitch-Eventsub-Message-Signature`. Reply to the challenge in plain text; answer notifications "within a few seconds".
- **WebSocket transport** (`wss://eventsub.wss.twitch.tv/ws`): uses user access tokens (app tokens make subscriptions fail), up to 3 connections per user token, 300 subscriptions per connection, and `max_total_cost` 10. The page does not say a public URL is needed, which suggests it works locally; I did not test it.
- **Cursor**: REST polling cursors not researched.
- **Rate limits**: token bucket; default 1 point per request; `429` with `Ratelimit-*` headers. The documented example shows 800; no general figure is stated.

## Notion

Sources: <https://developers.notion.com/docs/authorization>, <https://developers.notion.com/reference/webhooks>, <https://developers.notion.com/reference/post-search>, <https://developers.notion.com/reference/request-limits>

- **Registration**: public integrations use OAuth 2.0 and can be installed in any workspace; internal connections need a workspace owner. The authorisation page says "Marketplace submission or review is not required". Who may create a public integration: not stated. Access-token lifetime: not stated; refreshing rotates both tokens.
- **Cursor**: search can sort by `last_edited_time` ascending or descending; pagination uses `start_cursor` / `next_cursor`. Maximum `page_size` not stated on the page read.
- **Webhooks**: URL must be SSL and publicly reachable ("Localhost endpoints are not reachable"); a one-time `verification_token` handshake in the UI; `X-Notion-Signature` HMAC-SHA256 of the body keyed with that token. Aggregated events such as `page.content_updated` "may not be sent immediately", about a minute or two.
- **Rate limits**: 600 requests/min (Business and Enterprise) or 180/min otherwise, per connection; `429` with `Retry-After`.

## Slack

Sources: <https://docs.slack.dev/app-management/distribution>, <https://docs.slack.dev/apis/events-api/>, <https://docs.slack.dev/authentication/verifying-requests-from-slack>, <https://docs.slack.dev/apis/web-api/rate-limits>, <https://docs.slack.dev/reference/methods/conversations.history>, <https://docs.slack.dev/changelog/2025/05/29/rate-limit-changes-for-non-marketplace-apps>

- **Registration and review**: "Activate Public Distribution" gives an install URL without Marketplace review. Marketplace listing is reviewed and "intended for commercial distribution". Whether a student can install a custom app in a workspace they do not own: not documented on the pages read.
- **Cursor**: `conversations.history` takes `oldest` / `latest` Unix timestamps and `cursor` pagination (`limit` max 999); needs `channels:history` (or the private/DM equivalents); Tier 3.
- **Rate-limit change**: for unlisted commercially distributed apps created on or after 29 May 2025, `conversations.history` and `conversations.replies` fall to 1 request/minute with at most 15 messages per request. The page states internal customer-built apps are not affected.
- **Events**: HTTP delivery needs a public endpoint; Socket Mode is the alternative that exposes none. Acknowledge within 3 seconds; up to three retries. Signature: `X-Slack-Signature` and `X-Slack-Request-Timestamp`, HMAC-SHA256 over `v0:{timestamp}:{body}`, five-minute replay window.
- **Rate limits**: Web API tiers 1-4 (about 1, 20+, 50+, 100+ requests/min); `chat.postMessage` about one message per second per channel.

## Dropbox

Sources: <https://docs.dropboxapi.com/dropbox-api/docs/oauth>, <https://docs.dropboxapi.com/dropbox-api/docs/webhooks>, <https://docs.dropboxapi.com/dropbox-api/docs/developer-resources/developer-guide>

- **Tokens**: "Dropbox access tokens are short lived"; use `token_access_type=offline` for a refresh token; PKCE is supported. Localhost or HTTP redirect rules: not documented.
- **Limits**: a development app can link up to 500 users; after 50 linked users you have two weeks to apply for production or further linking freezes. Applications are not reviewed until at least 50 users are linked; no review time is given.
- **Cursor**: `/files/list_folder/continue` with a stored cursor. Webhook notifications carry no cursor.
- **Webhooks**: URL must be publicly reachable (localhost and 127.0.0.1 won't work); `GET` challenge echoed within 10 seconds; `X-Dropbox-Signature` is HMAC-SHA256 of the raw body keyed with the app secret; disabled after more than 35 errors in 10 minutes and a 4.5% failure rate.
- **Rate limits**: not documented on the pages read.

## Strava

Sources: <https://developers.strava.com/docs/getting-started/>, <https://developers.strava.com/docs/authentication/>, <https://developers.strava.com/docs/webhooks/>, <https://developers.strava.com/docs/rate-limits/>, <https://developers.strava.com/docs/reference/>

- **Registration**: "A Strava subscription is a prerequisite for creating an app." New apps start in single-player mode (only your own account). One upgrade from the dashboard allows 10 connected athletes; beyond that, "please submit your app for review". Review time: not documented.
- **Tokens**: access tokens expire after six hours; each refresh returns a new refresh token and invalidates the old one. `localhost` and `127.0.0.1` are whitelisted redirects.
- **Scopes**: `activity:read` (needed for activity webhooks), `activity:write`, `read`.
- **Cursor**: `GET /athlete/activities` takes `after` / `before` epoch timestamps, `page`, `per_page`.
- **Webhooks**: one subscription per app covering all athletes; `hub.challenge` handshake; reply 200 within two seconds; retried up to three times in total. No signature mechanism is documented. Payloads carry ids only.
- **Rate limits**: 200 requests/15 min and 2,000/day by default (100/1,000 for non-upload); 400/4,000 after the upgrade.

## Todoist

Sources: <https://developer.todoist.com/api/v1/authorization.md>, <https://developer.todoist.com/api/v1/sync/overview.md>, <https://developer.todoist.com/api/v1/webhooks.md>, <https://developer.todoist.com/api/v1/request-limits.md>

- **Registration**: App Management Console; the page describes no review. Scopes: `task:add`, `data:read`, `data:read_write`, `data:delete`, `project:delete`, `backups:read`. Access tokens last one hour (`expires_in: 3600`) and refresh tokens rotate. Localhost is allowed for testing only for dynamic registration or metadata documents; for console-registered apps the redirect rules are not stated.
- **Cursor**: Sync API `sync_token` (`*` for a full sync, then the token from the previous response).
- **Webhooks**: HTTPS with no port only, so a bare `localhost:PORT` URL is not accepted. `X-Todoist-Hmac-SHA256` is base64 HMAC-SHA256 of the payload keyed with `client_secret`. "Requests may arrive late, out of order, or not at all", with up to three retries 15 minutes apart. The docs say to treat webhooks as notifications, not as the primary source.
- **Rate limits**: per user, 1,000 partial and 100 full sync requests per 15 minutes. 429 handling not described on that page.

## What I could not verify

- Google Calendar scope sensitivity (no primary page stated it) and Google Pub/Sub pull-subscription cost or setup.
- Microsoft `Mail.*` / `Files.*` admin-consent defaults and the Outlook-specific throttling numbers (pages too large to read in full).
- Whether a GitHub OAuth App token works on the notifications endpoints (docs say PAT classic only).
- Twitch polling cursors, Twitch dev-mode limits, and the Discord Gateway message events.
- Todoist and Dropbox rate limits and 429 behaviour, Slack install rights in a workspace the student does not own, and GitLab.com's current authenticated-API limit (two figures on the page).
- Which services the team uses daily: not stated in the ticket.
- Nothing was tested by running real OAuth flows or webhook deliveries; all of the above is from documentation.

## Shortlist (**Judgement**, not documented fact)

Ranking weighs: no review delay for demo-sized use, a documented polling cursor, and how well the service works without a public URL. It ignores the team's daily habits, which I do not know.

1. **GitHub.** No review described, 5,000 requests/hour, ETag-based 304s that do not consume quota, and HMAC-signed webhooks. Use repo events and issues with `since` for Actions; avoid the notifications endpoints unless tokens are PATs. Trade-off: events latency of 30 seconds to 6 hours, so keep polling as the base and add webhooks (with smee.io) only for demos.
2. **Google Calendar and Gmail.** Testing mode needs no review for up to 100 test users, which covers a school demo. `syncToken` and `historyId` are solid cursors. Trade-offs: Testing-mode authorisations expire after 7 days, so re-authorise before each demo; Gmail read scopes are Restricted, which would force a multi-week security assessment if the app ever went public; push needs a public HTTPS URL (Calendar) or Pub/Sub (Gmail).
3. **Todoist.** No review described, a clean `sync_token`, signed webhooks. Trade-offs: only worth it if the team actually uses Todoist; webhooks need HTTPS on the default port and may be late or missing, so polling stays the base.
4. **Microsoft Graph (Outlook calendar and mail).** Delta tokens are good cursors and localhost redirects work. Trade-offs: needs an Entra tenant and Azure account; Mail consent not verified; webhooks need a public HTTPS URL and expire within 7 days.
5. **Discord, GitLab, Notion, Slack, Dropbox.** Each is workable. Discord is the likeliest for daily student use, but reading message text needs the privileged intent (a toggle below 100 guilds). GitLab mirrors GitHub with weaker cursor documentation. Notion and Slack have no review for own-workspace use but lean on webhooks or Socket Mode.

**Weak fits for this project**: Spotify (5 users, Premium owner, extended mode closed to individuals, no webhooks found) and Strava (subscription required, single-player until upgraded, no webhook signature). They could still work as a single-account demo.

A possible set of 5 satisfying the "3 OAuth2" rule from the above is GitHub + Google + Todoist or Microsoft Graph, plus two services from the rest. This is a suggestion, not a requirement derived from the docs.
