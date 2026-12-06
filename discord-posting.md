# How does AREA post a Discord message that mentions the Owner?

Researched on 2026-12-06 from Discord's own developer documentation only. "Not established" means I found no primary source for the point; it does not mean the answer is "no".

How to read this file: facts are quoted or paraphrased from the cited page. Sections marked **Judgement** are my opinion, not documented fact.

## Sources and versions

All claims come from the MDX source of the Discord developer docs, repository `discord/discord-api-docs`, branch `main`, commit `bb64849` (committed 2026-12-04). The pages at `docs.discord.com/developers/...` are built from that source; I fetched the rendered Webhook Resource page to confirm it matches. Last change to each source file I rely on:

| Page (URL) | Last changed in the repo |
|---|---|
| <https://docs.discord.com/developers/resources/webhook> | 2026-06-25 |
| <https://docs.discord.com/developers/resources/message> | 2026-12-02 |
| <https://docs.discord.com/developers/resources/user> | 2026-10-31 |
| <https://docs.discord.com/developers/resources/guild> | 2026-11-23 |
| <https://docs.discord.com/developers/topics/oauth2> | 2026-11-25 |
| <https://docs.discord.com/developers/topics/rate-limits> | 2026-02-10 |
| <https://docs.discord.com/developers/topics/opcodes-and-status-codes> | 2026-11-17 |
| <https://docs.discord.com/developers/events/gateway> | 2026-09-17 |
| <https://docs.discord.com/developers/gateway/getting-started-with-privileged-intent-review> | 2026-10-30 |
| <https://docs.discord.com/developers/reference> | 2026-11-30 |

**Not read:** Discord's Developer Policy and Developer Terms of Service. The docs only redirect to `support-dev.discord.com`, and that host (like `support.discord.com`) answered HTTP 403 to my fetcher. I did not work around the block. Anything that lives only in the Help Center (app verification details, the DM privacy setting, how to copy a user ID) is therefore "not established" below.

## Short answer

- **A bot token** can post to a guild channel and to a direct message, using plain HTTPS calls. It needs no Gateway connection and no public URL to post. `<@id>` mentions work in both. A bot can only DM a user it shares a guild with: Discord documents error 50278, "Cannot send messages to this user due to having no mutual guilds".
- **A channel webhook** posts to one channel only. It needs no bot and no authentication, just a secret URL. Mentions work if AREA already has the user id. It is documented as channel-bound; DMs are not documented.
- **The Owner's own OAuth 2.0 grant cannot post a message by itself.** No documented web-API scope sends a message as the user. Two scopes matter: `identify` gives AREA the Owner's user id (what `<@id>` needs), and `webhook.incoming` makes Discord create a channel webhook for AREA in the channel the Owner picks.
- Earlier research (`oauth-services.md`) was right that Discord's webhook *events* do not carry channel messages, but those are a different feature. Discord documents two webhook directions: incoming (post into Discord) and events (Discord calls you). Posting uses the first and needs no public URL.

**Recommendation (Judgement):** one AREA-owned Discord application. Link each Owner with OAuth `identify` to store their Discord user id. Post with the bot over REST only (no Gateway). Offer the channel webhook as an optional lighter mode for channel posts. Details and the alternatives I weighed are in "Recommendation".

## Comparison

| | Bot token | Channel webhook (URL created in channel settings) | Owner OAuth2 grant (`identify`, `webhook.incoming`) |
|---|---|---|---|
| Posts to a guild channel | Yes: needs `SEND_MESSAGES` in that channel | Yes, one fixed channel | `identify`: no. `webhook.incoming`: yes, via the webhook it creates |
| Posts a direct message | Yes, via Create DM then Create Message; the bot must share a guild with the user | Not documented (webhooks are described as channel-bound) | No documented scope for it |
| Mentions a user | `<@id>` in `content`; `allowed_mentions` controls pings | Same; default parse is users only | Same through the webhook |
| Where AREA learns the id | OAuth `identify` (`GET /users/@me`), or another source of the id | Same; the webhook alone does not tell you who the Owner is | `identify` returns `id` |
| What the Owner must do | A member with `MANAGE_GUILD` installs the bot; channel permissions must allow it to post | A member with `MANAGE_WEBHOOKS` creates the webhook and gives AREA the URL | Click through the consent screen; for `webhook.incoming`, pick a channel |
| What AREA stores | One bot token for the whole app, plus per-Owner user id, per-Owner channel id | Per webhook: `id` + `token` (the URL) | Per Owner: user id; optionally access and refresh tokens; for `webhook.incoming`, webhook `id` + `token` |
| Public URL for posting | No | No | No (OAuth redirect URI is a registered URL; see below) |
| Gateway needed to post | No (not needed for REST calls) | No | No |
| Privileged intents | None needed to post | None | None |
| Review or approval | None found for posting; verification is a size gate (see Limits) | None | None for `identify` and `webhook.incoming` (not on the partner-only list) |

## Mechanism 1: bot token

**What it can post.** `POST /channels/{channel.id}/messages` posts "a message to a guild text or DM channel" and requires `SEND_MESSAGES` on a guild channel ([Create Message](https://docs.discord.com/developers/resources/message#create-message)). Auth is the header `Authorization: Bot <token>`, with a `User-Agent` of the form `DiscordBot ($url, $versionNumber)` ([Authentication and User Agent](https://docs.discord.com/developers/reference#authentication)). Denying `VIEW_CHANNEL` on a channel implicitly denies the other permissions there ([Permissions](https://docs.discord.com/developers/topics/permissions)), so the bot needs both on the target channel.

**Direct messages.** `POST /users/@me/channels` with `recipient_id` creates a DM channel, or returns the existing one ([Create DM](https://docs.discord.com/developers/resources/user#create-dm)). You then post to that channel id with Create Message. The docs warn: "DMs should generally be initiated by a user action. If you open a significant amount of DMs too quickly, your bot may be rate limited or blocked from opening new ones." Error code 50007 is "Cannot send messages to this user", and 50278 is "Cannot send messages to this user due to having no mutual guilds" ([JSON error codes](https://docs.discord.com/developers/topics/opcodes-and-status-codes#json)). The page does not say what causes 50007.

**Can a bot DM a user it shares no server with?** No page states a rule in prose, but the error table lists 50278 for exactly that case. Treat it as no. Two things I could not establish: (a) whether a user-installed app (see below) changes this; (b) whether the user's own "allow DMs from server members" privacy setting blocks bots. That setting is documented only in the Help Center, which I could not read. Third-party posts say it does; I do not rely on them.

**Mentioning.** Format is `<@USER_ID>`; `<@!USER_ID>` is deprecated ([Message Formatting](https://docs.discord.com/developers/reference#message-formatting)). Whether the user is notified depends on the sender's permissions and `allowed_mentions` ([same page](https://docs.discord.com/developers/reference#message-formatting)). For regular (bot) messages the default parses users, roles and everyone; an explicit `allowed_mentions` such as `{"users": ["<id>"]}` limits pings to that id, and ids not present in the content are "silently ignored" ([Allowed Mentions Object](https://docs.discord.com/developers/resources/message#allowed-mentions-object)). `@everyone`/`@here` and non-mentionable roles need `MENTION_EVERYONE` (same page). The docs also warn to use `allowed_mentions` when passing user-generated strings into content ([Create Message](https://docs.discord.com/developers/resources/message#create-message)). Setting `allowed_mentions` "does not guarantee a push notification": users' own notification settings still apply.

**Where AREA learns the id.** With the OAuth scope `identify`, `GET /users/@me` returns the user object including `id` ([Get Current User](https://docs.discord.com/developers/resources/user#get-current-user)); the same `user` appears in `GET /oauth2/@me` ([Get Current Authorization Information](https://docs.discord.com/developers/topics/oauth2#get-current-authorization-information)). Copying an id by hand (Developer Mode) is not established: it is in the Help Center only.

**What the Owner grants.** The install link uses scope `bot` plus a `permissions` integer ([Bot Authorization Flow](https://docs.discord.com/developers/topics/oauth2#bot-authorization-flow)). Server-installed apps "must be authorized by a server member with the `MANAGE_GUILD` permission" ([Installation Context](https://docs.discord.com/developers/resources/application#installation-context)). With "Public Bot" unchecked "only you can add the bot to guilds"; the `bot_public` field says "When `false`, only the app owner can add the app to guilds" ([Application object](https://docs.discord.com/developers/resources/application#application-object)). So AREA's bot must be public for any Owner to add it to their own server. Bots with "elevated permissions" force 2FA on the adding owner in servers with server-wide 2FA ([Two-Factor Authentication Requirement](https://docs.discord.com/developers/topics/oauth2#two-factor-authentication-requirement)); posting needs none of those.

**What AREA stores.** One bot token for the whole application ("found in your app's settings", [Bot Users](https://docs.discord.com/developers/topics/oauth2#bot-users)). Per Owner: Discord user id, and the target channel id. The Owner's OAuth tokens are not needed to post.

**Public URL / Gateway.** Posting is a REST call. The docs say bots connect via "the Gateway for real-time events, the HTTP API for REST operations, or both" ([Bots Overview](https://docs.discord.com/developers/bots/overview)), and that "in most cases, performing REST operations ... can be done using the HTTP API rather than the Gateway API" ([Gateway](https://docs.discord.com/developers/events/gateway)). I found no sentence that says in so many words "Create Message works without a Gateway session", but Create Message is a documented HTTP route authenticated by the bot token alone, and nothing on it mentions the Gateway. The Gateway is an outbound WebSocket opened by the app. A public URL is only needed for the opt-in HTTP interactions endpoint ([Interactions Overview](https://docs.discord.com/developers/interactions/overview)): "By default your app will receive interactions via a Gateway connection". AREA does not need slash commands to post.

**Intents.** The three privileged intents are `GUILD_PRESENCES`, `GUILD_MEMBERS` and `MESSAGE_CONTENT` ([Privileged Intents](https://docs.discord.com/developers/events/gateway#privileged-intents)). `MESSAGE_CONTENT` gates message content a bot *receives*. Posting needs none. The only place a Discord *trigger* would need them is reading others' messages, which is out of scope here.

**Limits.**

- `content` up to 2000 characters, up to 10 embeds totalling 6000 characters, request up to 25 MiB ([Create Message](https://docs.discord.com/developers/resources/message#create-message)).
- Global: "All bots can make up to 50 requests per second"; per-route buckets via `X-RateLimit-*` headers; no numeric limit for Create Message is published, and the docs say not to hard-code limits ([Rate Limits](https://docs.discord.com/developers/topics/rate-limits)).
- Invalid requests (401, 403, 429): 10,000 per 10 minutes per IP before a temporary ban (same page).
- Verification: the Gateway page says verified apps are "required for apps in 100+ guilds". The privileged-intent review threshold became "10,000 unique users who can see your app" on 2026-06-10 ([review guide](https://docs.discord.com/developers/gateway/getting-started-with-privileged-intent-review)). The two pages disagree on whether the guild count still matters for intents; the app-verification rules themselves are in the Help Center, which I could not read. Not established.

## Mechanism 2: channel (incoming) webhook

**What it can post.** "Incoming webhooks are HTTP endpoints tied to a specific Discord channel. You POST a payload to the URL and the message appears in that channel. No bot or persistent connection required." ([Webhooks](https://docs.discord.com/developers/platform/webhooks)). Webhooks "do not require a bot user or authentication to use" ([Webhook Resource](https://docs.discord.com/developers/resources/webhook)). Request: `POST /webhooks/{webhook.id}/{webhook.token}` ([Execute Webhook](https://docs.discord.com/developers/resources/webhook#execute-webhook)). Channel only: the object has `channel_id` and `guild_id`; the docs describe no DM target. DMs through a webhook are therefore not documented.

**Mentioning.** Same `<@id>` syntax. For webhooks "only user mentions are parsed" by default ([Allowed Mentions Object](https://docs.discord.com/developers/resources/message#allowed-mentions-object)), so `@everyone` and roles are not pinged unless `allowed_mentions` says so, and even then roles need to be mentionable. The webhook object does not identify an Owner: AREA must learn the id elsewhere (OAuth `identify`). Whether a mention notifies a user who cannot view the channel is not established.

**What the Owner must do.** Create Webhook "requires the `MANAGE_WEBHOOKS` permission" ([Create Webhook](https://docs.discord.com/developers/resources/webhook#create-webhook)). The Owner copies the URL into AREA. Webhook name must not contain `clyde` or `discord`, 1 to 80 characters (same page).

**What AREA stores.** The webhook `id` and `token`; together they are the credential. No bot, no OAuth token.

**Public URL.** None to post. (The unrelated webhook *events* feature does need a public signed endpoint; see [Webhooks](https://docs.discord.com/developers/platform/webhooks).)

**Limits.** Same message limits as above (`content` 2000, up to 10 embeds; [Execute Webhook](https://docs.discord.com/developers/resources/webhook#execute-webhook)). Rate-limit buckets are keyed on `webhook_id + webhook_token` ([Rate Limits](https://docs.discord.com/developers/topics/rate-limits)); the Webhook Resource page states no numeric limit. "If a webhook returns a 404 status you should not attempt to use it again - repeated attempts to do so will result in a temporary restriction" (same page). So AREA must drop a webhook after a 404 (deleted by the server admin).

## Mechanism 3: the Owner's OAuth 2.0 grant

**It cannot post by itself.** I read the full scope table ([OAuth2 Scopes](https://docs.discord.com/developers/topics/oauth2#shared-resources-oauth2-scopes)). None sends a channel message or DM as the user. `messages.read` is for the local RPC server only. `dm_channels.read` is partner-only. The Social SDK has `sdk.social_layer` for DMs on behalf of a player, but it is part of a games SDK with limited access, and its guide says to send "only in response to a user action. You should never automatically send messages" ([Social SDK scopes](https://docs.discord.com/developers/discord-social-sdk/core-concepts/oauth2-scopes), [Sending Direct Messages](https://docs.discord.com/developers/discord-social-sdk/development-guides/sending-direct-messages)). It does not fit automated workflows; I did not explore it further.

**`identify`.** Allows `GET /users/@me` without `email`; returns the user `id` ([scopes table](https://docs.discord.com/developers/topics/oauth2#shared-resources-oauth2-scopes), [Get Current User](https://docs.discord.com/developers/resources/user#get-current-user)). Not on the approval-required list.

**`webhook.incoming`.** "This generates a webhook that is returned in the oauth token response for authorization code grants". The consent screen has the user "select a channel in which to allow the webhook". The token response contains a `webhook` object with `id`, `token`, `url`, `channel_id`, `guild_id`; the docs say "you should store the `webhook.token` and `webhook.id`". "A new webhook is created each time, so you will need to save the token and id." ([Webhooks flow](https://docs.discord.com/developers/topics/oauth2#webhooks)). The access token expires (`expires_in` 604800 s in the example) and has a refresh token ([Authorization Code Grant](https://docs.discord.com/developers/topics/oauth2#authorization-code-grant)), but execution uses `id` + `token` with no Authorization header, so I believe AREA need not keep the OAuth tokens to post. The docs do not say this in so many words, and do not say whether revoking the token deletes the webhook: not established.

**Which channel permission the Owner needs to pick a channel** with `webhook.incoming`: not stated on the page. Not established.

**Combining `identify` and `webhook.incoming` in one grant:** the scope parameter is a space-separated list and the Webhooks page shows only `webhook.incoming`. Passthrough scopes "always" require authorization (`prompt` text). I found no sentence confirming or forbidding the combination. Not established; test it before relying on it.

**`guilds.join`** ("allows `/guilds/{guild.id}/members/{user.id}` to be used for joining users to a guild") lets AREA's bot add the Owner to a guild that the bot is in, using the Owner's access token. The bot needs `CREATE_INSTANT_INVITE` there ([Add Guild Member](https://docs.discord.com/developers/resources/guild#add-guild-member)). This is the documented way to create a shared guild, which a DM needs. It requires storing the Owner's access token only for that one call.

**Redirect URI.** The OAuth code flow needs a `redirect_uri` registered on the application ([Authorization Code Grant](https://docs.discord.com/developers/topics/oauth2#authorization-code-grant)). Whether `http://localhost` is accepted for a registered redirect is not stated on that page: not established here.

## Other things that are real

- **User-installed bot.** Apps can be installed to a user instead of a server; they "don't require any server-specific permissions" and appear in the user's DMs ([Installation Context](https://docs.discord.com/developers/resources/application#installation-context), [Overview of Apps](https://docs.discord.com/developers/quick-start/overview-of-apps)). The tutorial says "Once it's installed you can open a DM with it" ([Developing a User-Installable App](https://docs.discord.com/developers/tutorials/developing-a-user-installable-app)). Whether such a bot may open that DM itself and push messages without a user action, and without a mutual guild, is not established.
- **Other webhook flavours.** `/slack` and `/github` compatible execution endpoints exist on the same webhook ([Execute Slack-Compatible Webhook](https://docs.discord.com/developers/resources/webhook#execute-slack-compatible-webhook)). Not needed.
- **Application webhooks (type 3).** Used with interactions ([Webhook Types](https://docs.discord.com/developers/resources/webhook#webhook-object-webhook-types)). Not relevant to posting.

## Recommendation (Judgement)

Use **one AREA-owned application with a REST-only bot**, with **OAuth `identify`** to link each Owner.

1. At account link time, run the authorization code grant with `identify` (and, if a DM route is wanted, `guilds.join`). Store only the Discord user id (and the access token only if `guilds.join` is used).
2. Post with the bot token over HTTPS: `<@id>` plus `allowed_mentions: {"users": ["<id>"]}`. For "Discord message with a link" (freelancer flagship), DM the Owner. For team-visible mentions (pull request review, deadline), post to a channel the Owner chose.
3. Make the bot public and have a server admin (`MANAGE_GUILD`) invite it with the minimum permissions: `VIEW_CHANNEL` and `SEND_MESSAGES`.
4. To have a shared guild for DMs, run an AREA server and add Owners with `guilds.join`, or ask the Owner to join it.

Why this one: it is the only mechanism that covers both channel and DM with one stored secret, and the one id is learned the same way for both. A bot posting does not need the Gateway, intents, or any public URL.

**Alternatives weighed.**

- **Channel webhook only.** Least privilege, no bot in the server, no review. Cannot DM (not documented), so the freelancer workflow fails. One secret per channel per Owner to store. Good as an optional "post in my channel" mode.
- **`webhook.incoming` OAuth.** Gives AREA a webhook without the Owner copying a URL. Same limits as the manual webhook (channel only); the permission the Owner needs and the combination with `identify` are not established. Worth a short test before choosing it over the manual URL.
- **Owner's OAuth token posting as the user.** Not available for these purposes; no scope.
- **Bot with Gateway.** Only needed to read channel messages or to react to interactions. Not needed for posting. The earlier note that Gateway message events were not researched stands; this question did not require them.
- **User-installed bot.** Could avoid the mutual-guild problem, but I could not establish that it may push DMs unprompted.

## Security consequences

| Secret | Stored where, per what | If leaked | Scope control |
|---|---|---|---|
| Bot token | One per application, server-side secret | Anyone can act as the bot everywhere it is installed, within the permissions granted, and can DM users who share a guild with it. Reset path in the Developer Portal: not covered by the pages I read | Install with only `VIEW_CHANNEL` and `SEND_MESSAGES`; avoid elevated permissions (they trigger the 2FA rule) |
| OAuth `client_secret` | One per application | Attacker can exchange codes and refresh tokens in AREA's name | Token endpoint accepts form-encoded bodies only; docs recommend using `state` ([State and Security](https://docs.discord.com/developers/topics/oauth2#state-and-security)) and PKCE |
| Owner's Discord user id | Per Owner, database | Low: an id is not a credential | `identify` only |
| Owner's access and refresh tokens | Per Owner, only if kept | Calls on that Owner's behalf, limited to granted scopes (`identify`, `guilds.join` lets AREA's bot add them to a guild) | Request the fewest scopes; revoke with `POST /oauth2/token/revoke` (revoking one token revokes the whole authorization, [Token Revocation](https://docs.discord.com/developers/topics/oauth2#authorization-code-grant-token-revocation-example)) |
| Webhook `id` + `token` | Per channel per Owner, database | Anyone can post into that one channel (mentions parse users by default) and can edit or delete that webhook's messages; blast radius is a single channel. Deleted with `DELETE /webhooks/{id}/{token}` ([Delete Webhook with Token](https://docs.discord.com/developers/resources/webhook#delete-webhook-with-token)) | No scopes; permission set by the channel |

Other consequences:

- Treat any text coming from a third-party event (a pull request title, an event name) as untrusted: Discord strips some characters and warns to use `allowed_mentions` ([Create Message](https://docs.discord.com/developers/resources/message#create-message)). Always send an explicit `allowed_mentions` with only the Owner's id.
- Encrypt the bot token and webhook tokens at rest; do not log request URLs for webhook calls (the token is in the path).
- Keep a retry policy that honours `Retry-After` and stops on webhook 404 (restriction rule above).
- DMs: do not open many DMs fast ([Create DM](https://docs.discord.com/developers/resources/user#create-dm)). One DM per Owner per notification is within the documented guidance, but the actual limits are not published.

## Open points (not established)

1. Whether `identify` and `webhook.incoming` can be requested together, and what the Owner needs to pick a channel.
2. Whether revoking the OAuth token deletes a `webhook.incoming` webhook.
3. Whether a user-installed bot can open a DM and push messages without a user action and without a shared guild.
4. Whether the user's DM privacy setting blocks bot DMs, and the exact meaning of error 50007 (Help Center, 403 to my fetcher).
5. App verification rules and their numbers; the repo docs disagree (100 guilds in `events/gateway`, 10,000 users in the intent review guide).
6. The Developer Policy and Developer Terms of Service (403): any clause on automated DMs, storing tokens or data retention.
7. Numeric rate limits for Create Message and Execute Webhook (only "read the headers" is documented).
8. Whether localhost redirect URIs are accepted for the OAuth flow.
9. How to reset a leaked bot token (Developer Portal behaviour, not in the pages read).
10. Whether a mention reaches a user who cannot view the channel.
11. Nothing here was run against the live API. All of the above is from documentation.
