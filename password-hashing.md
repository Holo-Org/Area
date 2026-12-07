# How are local account passwords hashed, and how is sign-in limited?

Research for Holo-Org/Area issue #74. Gathered on 2026-12-07 from primary sources
only: the OWASP Password Storage and Authentication Cheat Sheets, RFC 9106,
NIST SP 800-63B-4, the PHC string format specification, the Go module source and
package documentation, the Go module proxy and the Go vulnerability database.
Where a source is silent or could not be reached, this file says "not verified".
The measurements were run on a laptop, not on the deployment host (see
"Measurements").

## Question

Which algorithm and parameters hash the passwords of local accounts, which Go
package does it, how the result is stored, what rules a password must meet,
whether to add a pepper, and what limits keep online guessing and the hashing
cost itself in check on a small single-machine host.

Context: local accounts (task T23) sign in with a password. The same password is
re-checked for recent authentication (10 minutes) before linking or unlinking an
OIDC identity. Sign-ups are limited to 20 per IP per hour (answer to #27);
sign-in attempts are not limited yet. The host is a small NixOS machine, size
unknown. Sessions are opaque server-side tokens.

## Short answer

- **Hash:** Argon2id with m=19456 KiB (19 MiB), t=2, p=1, a 16-byte random salt
  and a 32-byte tag. This is OWASP's headline minimum configuration, the middle of
  its five sets of stated equal defence, and it keeps the memory per sign-in low.
- **Go package:** `golang.org/x/crypto/argon2` at v0.60.0, function `IDKey`. It
  derives a key and nothing else, so about 100 lines for the PHC string, the
  constant-time compare, the rehash flag and the pepper are ours. No vulnerability
  in the Go vulnerability database touches it.
- **Stored as:** a PHC string, `$argon2id$v=19$m=19456,t=2,p=1$<salt>$<tag>`,
  in one text column, plus a small integer for the pepper identifier.
- **Rehash on login:** after a successful check, if the stored parameters or the
  pepper identifier differ from the current ones, store a fresh hash.
- **Password rules:** at least 15 characters, at most 128, no composition rules,
  any Unicode, NFC-normalised, refused if on a blocklist, with the reason given.
- **Sign-in limits:** a cap on simultaneous hashes, a failure counter per account
  with growing delays (not a lockout), a failure budget per IP, and identical
  answers for unknown accounts. Values are in "Recommendation".

Everything under "Recommendation" is my judgement from these sources, and is
marked as such. The sources fix the minimum parameters and the rules. They do not
fix the sign-in limit values.

## What the sources say

### OWASP Password Storage Cheat Sheet

Source: <https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html>.
The page shows no revision date; this is the live page on 2026-12-07.

- Order of preference: Argon2id first; scrypt when Argon2id is not available; bcrypt
  only for legacy systems; PBKDF2 when FIPS-140 compliance is required.
- Argon2id: use one of five minimum configurations. The page says they give an
  equal level of defence and differ only in the trade between CPU and RAM:

  | m (KiB) | t | p |
  |---:|---:|---:|
  | 47104 (46 MiB) | 1 | 1 |
  | 19456 (19 MiB) | 2 | 1 |
  | 12288 (12 MiB) | 3 | 1 |
  | 9216 (9 MiB) | 4 | 1 |
  | 7168 (7 MiB) | 5 | 1 |

  The page also says to benchmark the chosen parameters on the target system, and
  that raising parallelism does not guarantee slower guessing.
- scrypt: N=2^17 (128 MiB), r=8, p=1, or a trade of memory for parallelism down to
  N=2^13 with p=10. bcrypt: work factor at least 10, and a 72-byte input limit in
  most implementations, so enforce a 72-byte maximum. PBKDF2-HMAC-SHA256: 600,000
  iterations.
- Work factor and denial of service: a work factor set too high degrades the
  application, and an attacker can use many login attempts to exhaust the server's
  CPU. There is no ideal value; it depends on the server and the number of users and
  has to be found by experiment. As a general rule one hash should take under a
  second.
- Upgrading: the usual way is to re-hash at the user's next successful sign-in.
  Hashes of users who never return are not upgraded, and the page suggests expiring
  those. Storing the algorithm and work factor with the hash in a standard format,
  the modular PHC string format being its example, makes a mix of old and new hashes
  easy.
- Pepper: worth considering as defence in depth, though it adds nothing alone. It is
  shared between passwords, secret, must not be stored with the hash, and belongs in
  a secrets vault or HSM. A pepper cannot be changed without each user's password, so
  changing it means forcing a password reset for everyone it protected. Two styles
  are named: added before hashing, or an HMAC over the finished hash.
- Unicode: the library must accept all code points, must not reduce entropy before
  hashing, and must accept input with a NULL byte.

### OWASP Authentication Cheat Sheet

Source: <https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html>
(no revision date shown).

- Length: under 8 characters is weak with MFA and under 15 without; allow at least
  64; do not truncate silently; allow all characters including Unicode and
  whitespace; no composition rules.
- Screen new passwords against breached passwords (Pwned Passwords, which can be
  self-hosted, is named). Suggests a strength meter (zxcvbn-ts).
- Comparing: use a safe comparison that caps the input length and runs in constant
  time.
- Account lockout: the failure counter belongs to the account, not to the source IP
  address, because attackers rotate addresses. A policy has three numbers: threshold,
  observation window and duration. An exponential lockout starts at a very short
  period, one second for example, and doubles after each failure. Lockout can be
  abused to lock other users out, so the page suggests letting the forgotten-password
  flow work while locked out. It gives no numbers for any of the three.
- CAPTCHA is a defence in depth that makes brute force slower, not a preventive
  control. Multi-factor authentication is called by far the best defence against
  automated attacks; this research does not cover it.
- Errors: answer generically whether the ID or password was wrong, the account does
  not exist, or it is locked or disabled. A different HTTP status for success and
  failure also leaks. Timing differences count too, so the code path should not exit
  early.
- Changing a password requires verifying the current password.

### RFC 9106 (Argon2)

Source: <https://www.rfc-editor.org/rfc/rfc9106.txt>. Informational, IRTF, September
2021, version 1.3 of Argon2.

- Argon2id is the primary variant; Argon2d and Argon2i are supplementary.
- Section 4: FIRST RECOMMENDED is Argon2id with t=1, p=4, m=2^21 KiB (2 GiB), a
  128-bit salt and a 256-bit tag. SECOND RECOMMENDED, for when much less memory is
  available, is t=3, p=4, m=2^16 KiB (64 MiB). Section 7.4 suggests the first as the
  default for all environments and the second as the default for memory-constrained
  ones.
- The same section gives a procedure for a tailored choice: fix p=4, find the most
  memory each call can afford, find the most time it can afford, then take the
  largest t that fits.
- Salt: 128 bits is enough for every application. Tag: 128 bits is enough for most,
  and the RFC recommends 256 bits in its two sets.
- The RFC does not define an encoded string, and its Security Considerations do not
  discuss denial of service.

### PHC string format

Source: <https://github.com/C2SP/C2SP/blob/main/phc-strings.md> (the old
`P-H-C/phc-string-format` repository points there).

- Form: `$<id>[$v=<version>][$<param>=<value>,...][$<salt>[$<hash>]]`. Salt and hash
  are base64 without padding.
- For Argon2: identifiers `argon2d`, `argon2i`, `argon2id`; version 19; parameters
  `m`, `t`, `p` (required, in that order), optional `keyid` and `data`; salt 8 to 48
  bytes (default 16); hash 12 to 64 bytes (default 32).
- Example in the document: `$argon2id$v=19$m=65536,t=2,p=1$gZiV/M1gPc22ElAH/Jh1Hw$CWOrkoo7oJBQ/iyh7uJ0LO2aLEfrHwTWllSAxT0zRno`.

### NIST SP 800-63B-4

Sources: the web edition at <https://pages.nist.gov/800-63-4/sp800-63b.html>
(snapshot dated 26 August 2025 on the page) and the publication page
<https://csrc.nist.gov/pubs/sp/800/63/b/4/final>, which gives the publication date as
July 2025 and says it supersedes SP 800-63B of 2 March 2020. The PDF at
nvlpubs.nist.gov returned 404, so the wording below is from the web edition only.

- Section 3.1.1.2 (password verifiers):
  - A password used as the only factor is at least 15 characters (SHALL); 8 when
    it is one part of multi-factor authentication.
  - SHOULD permit at least 64 characters; SHOULD accept Unicode and the space
    character, each code point counted as one character.
  - SHALL NOT impose other composition rules; SHALL NOT require periodic changes
    (but SHALL force a change on evidence of compromise); SHALL NOT allow hints or
    knowledge-based questions.
  - SHALL verify the entire password and not truncate it. SHOULD apply NFC
    normalisation before hashing.
  - SHALL compare a new password against a blocklist of commonly used, expected or
    compromised passwords, the whole password and not substrings, SHALL give the
    reason for a rejection and SHALL offer guidance. Context words such as the
    service name and the username belong on the list. Very large blocklists add
    little, because online guessing is throttled.
  - SHALL allow password managers and autofill; SHOULD allow paste.
  - Storage: SHALL be salted and hashed with a suitable password hashing scheme;
    salt at least 32 bits; the cost factor SHOULD be as high as practical without
    hurting verifier performance; a reference to the scheme and cost factor SHOULD
    be stored to allow migration; verifiers SHOULD add one more keyed hashing or
    encryption operation with a secret key kept apart from the hashes, which is a
    pepper in all but name.
- Section 3.2.2 (rate limiting): consecutive failed attempts on one account SHALL be
  limited to at most 100, by disabling that authenticator. 100 is an upper bound and
  lower limits are allowed. Techniques that reduce the chance of locking out the real
  user MAY be added: a bot-detection challenge, a wait that grows as the account
  nears its limit (the text's example is 30 seconds up to an hour), and risk-based
  signals such as the IP address. After a success the verifier SHOULD reset the count.
- NIST does not name algorithms or parameters in this text. It defers to the latest
  revision of SP 800-132 or updated NIST guidelines. Not checked here: whether SP
  800-132's current revision lists Argon2id.

### The Go packages

- `golang.org/x/crypto` v0.60.0, published 2026-12-04, is the latest tag listed by
  the module proxy (<https://proxy.golang.org/golang.org/x/crypto/@latest>). Its
  `go.mod` says `go 1.26.0`. The installed Go is 1.27.4, which is also the latest
  listed at <https://go.dev/dl/?mode=json>.
- `argon2` (<https://pkg.go.dev/golang.org/x/crypto/argon2>): the package exports
  `IDKey`, `Key` (Argon2i) and `Version = 0x13`, and nothing else. No encoder, no
  verifier. Its documentation says to use Argon2id (`IDKey`) when unsure, and
  repeats RFC 9106's two recommended sets. In the v0.60.0
  source, `IDKey` calls `deriveKey` with `nil, nil` for the secret and associated
  data, so Argon2's own secret-input pepper is out of reach. `deriveKey` panics if
  `time < 1` or `threads < 1`, and allocates `memory` KiB, rounded down to a
  multiple of 4 x `threads`. The only assembly is for amd64 and loong64; on other
  architectures, arm64 included, the generic Go code runs.
- `bcrypt` (<https://pkg.go.dev/golang.org/x/crypto/bcrypt>): `MinCost` 4, `MaxCost`
  31, `DefaultCost` 10; `GenerateFromPassword` returns `ErrPasswordTooLong` above 72
  bytes; `Cost(hash)` reads the cost of a stored hash, which is how a rehash rule
  would be written.
- The standard library has `crypto/pbkdf2` in the installed Go 1.27.4. `scrypt` is
  in `x/crypto`. There is no Argon2 or bcrypt in the standard library (checked with
  `go doc`).
- On the pkg.go.dev pages for `argon2` and `bcrypt`, the version shown is v0.60.0
  and a banner says the package is not in the latest version of its module. The
  proxy lists v0.60.0 as latest. I did not establish why the banner appears.
- Vulnerabilities: the Go vulnerability database index
  (<https://vuln.go.dev/index/modules.json>, database modified 2026-12-04) has 32
  entries for `golang.org/x/crypto`. I read each entry's affected packages: none
  lists `argon2`, `bcrypt`, `scrypt`, `pbkdf2` or `blake2b`. The latest fix among them
  is v0.58.1-0.20261009181718-2f1f834330b2, so v0.60.0 is past all of them.
  `govulncheck` 1.10.0 on the spike reports no vulnerabilities.

## Measurements

Code and raw output: this directory (see its README
and `RESULTS.md`; the README says how to rerun it).

**Machine:** `Darwin Renauds-MacBook-Air 25.5.0 ... RELEASE_ARM64_T8142 arm64`,
Apple M5 (10 cores, as macOS reports them 4 "Super" and 6 "Efficiency"), 32 GiB, Go 1.27.4,
`golang.org/x/crypto` v0.60.0. **This is a laptop, not the host.** The host's CPU,
architecture, core count and RAM are unknown. The memory figures carry over to
another machine; the times do not. A small cloud core is probably several times
slower than one M5 core (my expectation, not measured), and I did not measure the
amd64 assembly path.

Peak memory is the operating system's `ru_maxrss` of a child process, minus that of
a child that computes one SHA-256 (5.2 MiB). "Fit" is the largest number of hashes
started at the same moment whose measured peak stays within the budget (one round).

| Config | Wall, one hash (ms) | CPU per hash (ms) | Per hash, 8 at once (MiB) | Peak RSS after 15 hashes in a row (MiB) | Fit in 1 GiB | Fit in 2 GiB |
|---|---:|---:|---:|---:|---:|---:|
| Argon2id m=46 MiB, t=1, p=1 | 18.9 | 20.4 | 46.2 | 94.8 | 22 | 44 |
| **Argon2id m=19 MiB, t=2, p=1** | **14.6** | **14.8** | **19.2** | **40.4** | **53** | **106** |
| Argon2id m=12 MiB, t=3, p=1 | 13.5 | 14.6 | 12.1 | 25.8 | 83 | 168 |
| Argon2id m=9 MiB, t=4, p=1 | 13.1 | 13.3 | 9.2 | 20.6 | 111 | 222 |
| Argon2id m=7 MiB, t=5, p=1 | 12.6 | 12.8 | 7.1 | 22.7 | 143 | 286 |
| Argon2id RFC 9106 SECOND (64 MiB, t=3, p=4) | 24.5 | 95.2 | 64.2 | 194.3 | 15 | 31 |
| Argon2id RFC 9106 FIRST (2 GiB, t=1, p=4) | 471 (330 to 1111) | 1577 | 2051.7 (one only) | 5912 (3 hashes) | 0 | 0 |
| bcrypt cost 10 | 44.4 | 44.3 | about 0 | 0.2 | not memory-bound | not memory-bound |
| bcrypt cost 12 | 177.5 | 177.5 | about 0 | 0.5 | not memory-bound | not memory-bound |
| scrypt N=2^17, r=8, p=1 | 141.4 | 142.0 | 128.3 | 258.4 | 7 | 15 |
| PBKDF2-HMAC-SHA256, 600,000 | 51.2 | 51.7 | about 0 | 0.1 | not memory-bound | not memory-bound |

What the numbers say:

- **Memory per hash is about the algorithm's `m`, plus Go's overhead.** Hashes
  running in a row in one process peak at about twice `m` (40.4 MiB for the 19 MiB
  set) because the Go garbage collector does not free each 19 MiB block at once.
  When sizing a host, count two times `m` per concurrent hash, or set `GOMEMLIMIT`
  (not measured here).
- **Argon2id's CPU time follows m x t, not p.** The RFC SECOND set uses 95 ms of CPU
  per hash against 15 ms; its 24.5 ms wall time is four cores working together. On
  one core it takes 87 ms.
- **RFC FIRST does not fit in 2 GiB** and took up to 1.1 s here.
- **bcrypt and PBKDF2 use no memory**, so memory exhaustion is not the risk for them;
  CPU is. On this CPU bcrypt cost 10 is slower than the Argon2id minimum. OWASP's
  Argon2id sets are minimum configurations of equal defence, not equal times, so
  this does not make bcrypt the stronger choice.
- **A burst of sign-ins on few cores** (all started together; `GOMAXPROCS` limits the
  threads Go runs, which does not reproduce a slower core):

  | Config | Cores | 1 sign-in (ms) | 4 at once (ms) | 16 at once (ms) |
  |---|---:|---:|---:|---:|
  | Argon2id 19 MiB, t=2 | 1 | 15 | 63 | 245 |
  | Argon2id 19 MiB, t=2 | 2 | 15 | 37 | 142 |
  | Argon2id RFC SECOND | 1 | 87 | 349 | 1424 |
  | Argon2id RFC SECOND | 2 | 45 | 184 | 733 |
  | bcrypt cost 12 | 2 | 177 | 366 | 1440 |

  Time until the last one finishes. Sixteen simultaneous attempts on one core take a
  quarter of a second with the minimum set and 1.4 s with RFC SECOND. A cap on
  simultaneous hashes does not reduce the CPU those attempts cost; it bounds memory
  and keeps latency predictable. Only the per-account and per-IP counters reduce the
  CPU an attacker can spend.

## Recommendation (my judgement)

### Algorithm and parameters

Argon2id, m=19456 KiB, t=2, p=1, salt 16 bytes, tag 32 bytes, through
`golang.org/x/crypto/argon2.IDKey` at v0.60.0 (Go 1.26 or later).

Why:

- Argon2id is OWASP's first choice and RFC 9106's primary variant, and the
  package's own documentation says to use it.
- The host is small and its size unknown, and the memory of a hash is what a flood
  of sign-ins multiplies. Of the five OWASP sets, 19 MiB with t=2 is the one OWASP
  prints as its headline minimum; it needs 19.2 MiB per hash measured, against 46.2
  for t=1. Going lower (12, 9, 7 MiB) saves memory but moves to t=3 to t=5 for the
  same stated defence, with no measurable saving in CPU on this machine, so the
  middle set is the balance.
- `p=1` follows OWASP. A higher `p` buys wall-clock time only when cores are free,
  and a small host has few.
- The parameters are a minimum, not a margin. The rehash rule below is what lets us
  raise them once the host is known. If the host has at least 2 GiB for hashing and
  four free cores, RFC 9106 SECOND (m=65536, t=3, p=4) is the next step.

### Storage

- One `text` column `password_hash`, nullable (OIDC accounts are created without a
  password), holding the PHC string above, in the exact format the specification
  fixes (parameters in the order m, t, p; base64 without padding).
- One `smallint` column `password_pepper_id`, 0 when no pepper is used.
- No separate salt column: it is inside the string.
- On reading a stored string, bound the parameters before hashing (the spike
  accepts m up to 256 MiB, t up to 10, p up to 8). `argon2` allocates whatever it
  is told, so a corrupted row must not be able to ask for gigabytes.

### Verify and rehash

1. Parse the string. Compute the tag with the stored salt and parameters. Compare
   with `crypto/subtle.ConstantTimeCompare`.
2. On success, if the stored `m`, `t`, `p` or pepper identifier differ from the
   current configuration, hash the password again and store it with
   `UPDATE ... SET password_hash = $new WHERE id = $id AND password_hash = $old`,
   so a password changed in the meantime is not overwritten.
3. Never rehash on failure. Never rehash without the plaintext of a successful check.
4. The same function serves the recent-authentication re-check for linking and
   unlinking an identity.

The spike's `passwordhash` package implements and tests steps 1 and 2 (the
compare-and-set is an SQL matter and is not in it).

### Password rules

From NIST SP 800-63B-4 section 3.1.1.2 and the OWASP Authentication Cheat Sheet:

- Minimum 15 characters. The password is the only factor on a local account, which
  is the case both sources set at 15.
- Maximum 128 Unicode code points (both sources require allowing at least 64; 128 is
  my choice, to bound the work and the body size). Argon2 hashes the password through
  BLAKE2b first, so length is not the cost lever it is for bcrypt (72 bytes) or for
  some PBKDF2 implementations.
- Count code points after NFC normalisation, and hash the normalised bytes.
- No composition rules, no periodic expiry, no hints, no security questions. Allow
  spaces, paste and password managers.
- Refuse a password found in a blocklist (whole-password match, lower-cased), or equal
  to the username or the service name, and say why. Run it when a password is set or
  changed, never at sign-in.
- The blocklist: NIST says a very large list adds little because online guessing is
  throttled. The sources I read name Pwned Passwords and SecLists; I have not verified
  their licences, size or API terms, so I do not pick one here.
- Show a strength meter as guidance only (optional; NIST requires guidance, OWASP
  names zxcvbn-ts).

### Pepper

Recommended, but optional for T23: the format works with `password_pepper_id = 0`.

- NIST says verifiers SHOULD add a keyed iteration with a key stored apart from the
  hashes. OWASP says to consider one. It protects against the leak of the database
  alone, a dump or a backup, which is what password hashing exists for.
- Go's `argon2.IDKey` has no secret input, so use the OWASP "after hashing" style:
  `tag' = HMAC-SHA-256(pepper, tag)`.
- 32 random bytes, delivered to the process outside the database and outside the
  database backups. How that is done on the NixOS host is not verified here (I did
  not check agenix, sops-nix or systemd credentials). The local Docker Compose stack
  needs a documented development value, as #27 requires for SMTP.
- Rotation: OWASP says a changed pepper means forcing a password reset. A version
  number in `password_pepper_id` and the rehash rule make a gradual rotation possible,
  which is my design and not in either source. Losing the pepper makes every password
  fail until reset, so keep it in a backup that is not the database backup.

### Sign-in limits

The values are configuration, like the sign-up limits in #27. Starting values:

1. **Cap on simultaneous hashes, for the whole process.** One semaphore shared by
   sign-in, sign-up, the recent-authentication check and password change. Start at
   `S = 2` slots (never above the core count). With about 40 MiB of peak memory per
   slot (the "15 in a row" figure), that is about 80 MiB. A request that cannot get a
   slot within 1 second is refused with 503 and `Retry-After: 1`, without hashing.
   Memory is then bounded by `S x 2 x m` whatever the traffic; the CPU an attacker
   can burn is bounded by `S` cores.
2. **Failures per account, throttling and not locking.** Count consecutive failures
   per account, reset on success and after 24 hours without a failure. Failures 1 to
   4 are free. From the fifth, the next attempt must wait `min(2^(c-5) s, 15 min)`
   after the c-th failure (1 s, 2 s, 4 s ... 512 s, then 900 s). This is OWASP's
   exponential delay with a cap, and NIST's growing wait. An attempt made
   during a wait is refused with 429 and an empty body, before any hashing. At 100
   consecutive failures the password sign-in of that account is disabled until a
   reset by e-mail, which is NIST's limit of 100. The arithmetic: reaching 100
   failures takes about 21.5 hours at these delays (77,523 s), and 17 guesses
   fit in the first hour. A counter on the account, not on the IP, as OWASP says.
3. **Failures per IP.** A token bucket of 30 failed attempts, refilling 2 per minute
   (30 per 15 minutes sustained), per IPv4 address and per IPv6 /64. Count failures
   only, so a school network sharing one address is not blocked by its successful
   sign-ins. Refuse with 429 and an empty body when the bucket is empty. This reuses
   the style of the sign-up limit of #27. How the server learns the client address
   behind the reverse proxy is not verified.
4. **Same answer for unknown accounts.** An unknown or passwordless account gets the
   same 401, the same counters keyed on the submitted name, and a hash of a dummy
   value with the current parameters, so that neither the status nor the time
   tells whether the account exists. Bound the table of counters for names that do
   not exist (for example a 24-hour expiry), or an attacker can fill it.
5. **The recent-authentication check** uses the same counters and the same
   semaphore, keyed on the signed-in account, so a stolen session cannot be used to
   guess the password without limit.
6. **Log every throttle and every disablement** (OWASP: log and review lockouts), and
   never log a password.
7. **Where the counters live** (my choice): the per-account counter in PostgreSQL, so
   it survives a restart; the per-IP bucket in process memory, which assumes one
   server process. Whether there will be more than one process is not stated.

No CAPTCHA at the start: OWASP calls it defence in depth only, and NIST's text
treats a bot challenge as optional.

## Runner-up and alternatives rejected

**Runner-up: Argon2id RFC 9106 SECOND (m=64 MiB, t=3, p=4).** It is the stronger
setting and the RFC's own advice for limited memory. It lost because it costs 3.3
times the memory (64.2 against 19.2 MiB per hash, 194 against 40 MiB in a row) and
6.4 times the CPU (95 ms against 15 ms), and its four lanes only shorten the wall
time if four cores are free. On a host of unknown size, that makes each sign-in a
bigger lever. It becomes the pick once the host is known to have the room.

| Alternative | Why not |
|---|---|
| Argon2id RFC 9106 FIRST (2 GiB, t=1, p=4) | 2,052 MiB per hash measured, does not fit in 2 GiB, up to 1.1 s each |
| Argon2id 46 MiB, t=1 | Same stated defence as the chosen set at 2.4 times the memory per hash, and more CPU here (20 ms against 15 ms) |
| scrypt N=2^17 | OWASP: only when Argon2id is not available. 128 MiB per hash, so 7 in 1 GiB |
| bcrypt cost 10 to 12 | OWASP: legacy systems only. 72-byte limit: 64 Unicode characters can exceed 72 bytes, so NIST's advice to allow at least 64 characters would need an error or pre-hashing, and OWASP warns of null bytes and password shucking in pre-hashing. No memory cost, and the cost is CPU only: 44 ms at cost 10, 178 ms at cost 12 |
| PBKDF2-HMAC-SHA256, 600,000 | OWASP: for FIPS-140 compliance. No such requirement appears in the ticket; no memory cost, so it is cheap for attackers' GPUs (OWASP's reason for preferring memory-hard functions, not measured here) |
| Argon2i or Argon2d | RFC 9106 requires Argon2id and the Go package says to prefer `IDKey` |
| A hard lockout after a few failures | OWASP warns it can be used to lock out other users |
| Counting failures by IP only | OWASP: count by account, because attackers rotate addresses |
| CAPTCHA | Defence in depth only (OWASP); bot detection is optional in NIST |
| A third-party Argon2 wrapper library | Not evaluated: it is outside the sources I was asked to use, and the code needed is about 100 lines (`passwordhash/` in the spike) |

## Security consequences

- **Offline attack on a stolen database:** each guess costs an attacker at least the
  Argon2id minimum; with a pepper that is not in the database, a database-only leak
  gives nothing to attack. I did not research attacker guess rates, so I give no
  figure. The setting is a minimum, which is why the rehash rule matters.
- **Online guessing:** about 100 guesses per account in at least 21 hours, then the
  password sign-in of that account is disabled. 2,880 failures per day per IP
  address. The password rules and the blocklist are what make 100 guesses unlikely
  to succeed; NIST's own rationale for the limit of 100 is to balance guessing
  against the cost of recovery.
- **Lockout as an attack on the owner:** an attacker who knows a username can keep it
  in a 15-minute delay with one failure per 15 minutes, and can reach the 100
  disablement in about a day. The owner can then not sign in with the password. An
  account with a linked OIDC identity can still sign in through it. Everyone else
  depends on the e-mail password reset, which #27 lists as not decided. **That flow
  is a dependency of this design.** Without it, disablement at 100 is the only
  thing that cannot be lifted.
- **Cost as a lever:** the semaphore bounds memory at `S x 2 x m` (about 80 MiB with
  the starting values) and CPU at `S` cores. A flood of attempts then costs the
  service latency (503) and not an out-of-memory kill, which would also take down
  PostgreSQL on the same host. The cost is that sign-ins fail during a flood,
  including real ones.
- **Enumeration:** equal answers and equal time for unknown accounts, as OWASP
  asks. Sign-up still tells that a username is taken (accepted in #27).
- **Rehash writes:** a sign-in becomes a write. The compare-and-set stops a stale
  rehash from undoing a password change.
- **Pepper:** if added, losing it locks everyone out; keeping it with the database
  backup removes its purpose.
- **Memory pressure in a Go server:** garbage left by finished hashes makes real
  usage about twice `m` per slot (measured); `GOMEMLIMIT` was not tested.
- **Old hashes:** users who never sign in again keep their old parameters in the
  database. OWASP's answer is to expire them; not decided here.

## Not verified

- The deployment host: architecture, cores, RAM, other services' memory. No time
  was measured on it, and no amd64 time at all.
- The NIST wording comes from the web edition; the PDF was not reachable (404). The
  publication date is from the NIST publication page. Whether NIST's password-hashing
  list (SP 800-132, current revision) names Argon2id: not checked. Whether the
  10-minute recent-authentication window fits NIST's reauthentication rules: not
  checked.
- OWASP's cheat sheets show no revision date; they are read as live on 2026-12-07.
- The licences, size and API terms of any blocklist (Pwned Passwords, SecLists).
- How secrets reach a NixOS service (agenix, sops-nix, systemd credentials).
- How the server sees the client IP behind the reverse proxy, and whether more than
  one server process will run.
- The effect of `GOMEMLIMIT` or `GOGC` on the memory of concurrent hashes.
- Why pkg.go.dev shows "not in the latest version of its module" for v0.60.0.
- Attacker guess rates against Argon2id, bcrypt and the others: not researched.

## Not decided here

- E-mail password reset and what disables the 100-failure state: another ticket.
- Multi-factor authentication, which OWASP calls the best defence.
- The blocklist source and where it lives in the repository.
- Whether the semaphore, the counters and the limits become configuration keys or
  constants in T23.
