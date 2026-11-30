# Which Keystore-backed plugin stores the mobile session token?

Research for Holo-Org/Area issue #18. Gathered on 2026-11-30 from primary
sources only: plugin repositories and source code, npm registry metadata,
Capacitor's and Ionic's official docs, Android's official docs. Where a source
is silent, this file says "not documented". Nothing here was run on a device.

## Question

Which maintained Capacitor plugin stores the session token in Android's
Keystore-backed storage, and what are its limits?

Context: the mobile client is a Vue 3 web app packaged with Capacitor. Login
uses the system browser with PKCE and returns a one-time code; the app then
holds a session token for the GraphQL API. The spike kept it in memory only.

## Short answer

Three maintained community plugins store a string in Android Keystore-backed
storage: `@aparajita/capacitor-secure-storage`,
`capacitor-secure-storage-plugin` and `@capgo/capacitor-native-biometric`.
`@capacitor/preferences` does not encrypt. Ionic's Identity Vault is a paid
product whose public docs do not state the Android storage mechanism.

Shared limit, found in every candidate: they keep the ciphertext in an app
`SharedPreferences` file and the key in the Android Keystore. Android Auto Backup
includes shared preferences files by default, and Capacitor's Android template
ships `android:allowBackup="true"`. The app must set backup rules itself (see
"Backup and uninstall").

Another shared gap: all three candidates were released against Capacitor 8. The
current Capacitor major, 9, was published today (2026-11-30). None documents
Capacitor 9 support yet.

My recommendation is at the end, marked as judgement.

## Platform facts (Android and Capacitor docs)

- Android Keystore keeps key material non-exportable: "Key material never enters
  the application process" and can be bound to a TEE or secure element. Hardware
  binding only applies when the device supports the algorithm combination, so
  check `KeyInfo.getSecurityLevel()` to know. Source:
  <https://developer.android.com/privacy-and-security/keystore>
- A key can require user authentication, per operation via `BiometricPrompt`
  or for a time window. A biometric-only key is invalidated by default when new
  biometrics are enrolled. Same source.
- StrongBox is optional, slower and "for most apps ... not necessary". Same
  source.
- `EncryptedSharedPreferences` (`androidx.security:security-crypto`) is
  deprecated: its API reference shows "Deprecated in 1.1.0" with the note "This
  class is deprecated. Use SharedPreferences instead." The same page warns that
  the file should not be backed up with Auto Backup, because the key is likely
  absent after a restore. Source:
  <https://developer.android.com/reference/androidx/security/crypto/EncryptedSharedPreferences>
  The page names no replacement library, so the official Jetpack wrapper is not
  an option to build on.
- Auto Backup includes "Shared preferences files" by default; `allowBackup`
  defaults to `true`; backups run at most roughly daily. Sources:
  <https://developer.android.com/identity/data/autobackup>
  The same page says "To back up user credentials and authentication tokens,
  don't store them in shared preferences or a file" and points to the Block Store
  API. That advice is about tokens that should survive a restore, which is the
  opposite of what a session token needs.
- Capacitor's Android project template sets `android:allowBackup="true"` and
  ships no backup rules. Source:
  <https://github.com/ionic-team/capacitor/blob/main/android-template/app/src/main/AndroidManifest.xml>
- Capacitor's security guide says to keep sensitive values only in memory, or use
  keychain/keystore techniques, and says the native APIs are "complex and
  low-level", so a plugin is wanted. Source:
  <https://capacitorjs.com/docs/guides/security>
- Capacitor status: v9 Active, released 2026-11-30; v8 Extended Support, maintenance
  ends 2027-05-30, extended support ends 2027-11-30. Source:
  <https://capacitorjs.com/docs/main/reference/support-policy>
- Capacitor 9 plugin changes include Android `minSdk` 24 to 26 and `compileSdk`
  36 to 37, and a `@capacitor/core` peer dependency of `>=9.0.0`. Source:
  <https://capacitorjs.com/docs/updating/plugins/9-0>

## Candidates

Versions and dates come from the npm registry (`npm view`) on 2026-11-30.
Repository facts come from the GitHub API and the repositories' own files.

| | `@capacitor/preferences` | `@aparajita/capacitor-secure-storage` | `capacitor-secure-storage-plugin` | `@capgo/capacitor-native-biometric` | Ionic Identity Vault |
|---|---|---|---|---|---|
| Latest version (npm) | 9.0.2 (2026-11-30) | 8.0.1 (2026-09-23) | 0.14.2 (2026-11-14) | 8.9.3 (2026-11-11) | not on public npm |
| Licence | MIT | MIT | MIT | MPL-2.0 | not stated |
| Android encryption | none documented | Keystore AES key, AES/GCM, in SharedPreferences | Keystore RSA key pair, RSA/ECB/PKCS1Padding, in SharedPreferences | Keystore AES/GCM key, in SharedPreferences; biometric mode uses a Keystore RSA key that wraps a fresh AES key | "Android KeyStore" listed as a native integration; mechanism not stated |
| Capacitor support | `>=9.0.0` peer, tracks majors | README says Capacitor 8 | `>=8.0.0` peer; 0.12.0 for Capacitor 7 | `>=8.0.0` peer; v8 for Capacitor 8 | docs say Capacitor 7 and above |
| Biometric gating | no | no (README points to a separate sibling plugin) | no | yes, optional | "native fingerprint identification" |
| Open issues | 82 in the shared plugins repo | 3 | 1 | 1 | not applicable |
| Cost | free | free | free | free | subscription |

### `@capacitor/preferences` (official, not encrypted)

- Stores to `SharedPreferences` on Android. The docs say nothing about
  encryption and point to Ionic Secure Storage (paid) for encrypted data. "Stored
  data is cleared if the app is uninstalled." Source:
  <https://capacitorjs.com/docs/apis/preferences>
- The storage guide says it "is meant for small amounts of data" and points to
  Ionic's paid security suite for encryption. Source:
  <https://capacitorjs.com/docs/guides/storage>
- Not a candidate for the token. It does not meet the Keystore requirement.
- It is the only candidate whose npm peer range already names Capacitor 9
  (`>=9.0.0`; version 9.0.2).

### `@aparajita/capacitor-secure-storage`

- Android: README says data "is encrypted using AES in GCM mode with a secret key
  generated by the Android KeyStore, then stored in SharedPreferences". The source
  (`SecureStorage.java`) confirms `AES/GCM/NoPadding` and one Keystore key per
  prefixed item. It sets no user-authentication requirement and no StrongBox flag.
- Uninstall: README says "If the app is deleted, its data is deleted as well."
- Backup: not documented. The plugin's own `AndroidManifest.xml` is empty, so it
  sets no backup rules.
- Values: any JSON type, not only strings. Web fallback is unencrypted
  `localStorage` (documented as debugging only).
- Capacitor: README says it is "for Capacitor 8". `package.json` lists
  `@capacitor/core` under `dependencies`, not `peerDependencies`. Whether that
  matters for an app on Capacitor 9 is not documented.
- Maintenance: last release 8.0.1 on 2026-09-23, last push the same day. Three
  open issues. Issue #32 (opened 2026-11-28) asks whether Capacitor 9 stable
  will be validated; no maintainer reply at time of reading. Issue #5 (2023)
  asks for `EncryptedSharedPreferences` and is open. Single npm maintainer.
- Sources: <https://github.com/aparajita/capacitor-secure-storage>,
  <https://www.npmjs.com/package/@aparajita/capacitor-secure-storage>

### `capacitor-secure-storage-plugin` (Martin Kasa)

- Android: README says "implemented by AndroidKeyStore and SharedPreferences".
  Source (`PasswordStorageHelper.java`): an RSA key pair in the Keystore; values
  are encrypted with `RSA/ECB/PKCS1Padding`, chunked by 245 bytes when longer
  than one block, so a token of any length works. No user-authentication binding.
- Backup: documented in the README. The encrypted values live in `cap_sec.xml`.
  With Auto Backup on, the file is backed up and restored after reinstall, but the
  Keystore key is not, so restored values cannot be decrypted. Since 0.14.2 the
  plugin removes such values on read and `get` rejects as if the key did not
  exist. The README gives `backup_rules.xml` and `data_extraction_rules.xml`
  exclusions. This is the only candidate that documents this.
- Other limits (README): iOS Keychain data survives reinstall; web is
  base64-encoded `localStorage`; strings only; `get` throws if the key is
  missing.
- Capacitor: `>=8.0.0` peer; fixed older versions per Capacitor major.
- Maintenance: version 0.14.0 to 0.14.2 published 2026-11-13/14; one open issue
  (iOS accessibility option); still a 0.x version.
- Sources: <https://github.com/martinkasa/capacitor-secure-storage-plugin>,
  <https://www.npmjs.com/package/capacitor-secure-storage-plugin>

### `@capgo/capacitor-native-biometric`

- Primarily a biometric plugin that also stores credentials and arbitrary data.
  `setData()`/`getData()` (since 8.6.0) store a string; README says values are
  "encrypted at rest using the platform secure storage backend (Android Keystore
  + SharedPreferences, iOS Keychain)". It names `session.token` as an example
  key and says Android payloads "work best" under about 8 KB.
- Source (`NativeBiometric.java`): `AES/GCM/NoPadding` with a Keystore key; it
  tries a StrongBox-backed key first and retries without StrongBox if
  unavailable. Fresh random IVs since 8.2.0, with a documented migration from an
  earlier fixed-IV format.
- Biometric option: `accessControl` set to `BIOMETRY_CURRENT_SET` or
  `BIOMETRY_ANY` creates a biometric-protected Keystore key and requires
  `BiometricPrompt` for storing and reading; `getSecureData()` retrieves such
  values. `authValidityDuration` of 0 (default) means a prompt per read; a value
  above 0 opens a window in which any in-app code can read silently (the README
  says so). `BIOMETRY_CURRENT_SET` values are lost if biometrics change.
- Backup and uninstall: not documented. The README says protected items are
  absent "after a fresh install", and nothing more.
- Capacitor: `>=8.0.0` peer. README compatibility table: v8 maintained, v7 "on
  demand", older not. README also carries a heading "Installation (Only supports
  Capacitor 7)", which contradicts the table; I could not tell which is stale.
- Limits it states: no protection "against determined attackers on compromised
  devices".
- Licence: MPL-2.0 (file-level copyleft; fine as an unmodified dependency, but
  check with the team).
- Maintenance: releases roughly every few days to weeks through November 2026
  (8.9.3 on 2026-11-11); one open issue; commercial vendor (Capgo) behind it.
- Sources: <https://github.com/Cap-go/capacitor-native-biometric>,
  <https://www.npmjs.com/package/@capgo/capacitor-native-biometric>

### Ionic Identity Vault (paid)

- The Capacitor docs present it as the easier API over Keychain/Keystore, usable
  with Auth Connect. Its product page lists "Android KeyStore", Touch ID, Face ID
  and "Android Fingerprint & PIN" as native integrations. Sources:
  <https://capacitorjs.com/docs/guides/security>,
  <https://ionic.io/products/identity-vault>
- Install docs say "Capacitor 7 and above is supported" and require Android
  targetSDK 35+. Source: <https://ionic.io/docs/identity-vault/install>
- Not documented in what I could read: pricing, licence terms, Android storage
  mechanism and key properties, backup or uninstall behaviour, Capacitor 9
  support. It is a subscription product ("Your subscription to Identity Vault
  includes ongoing updates and maintenance"), and not on the public npm registry.
- Not evaluated further: it adds cost and a vendor account for a student project,
  and its Android behaviour cannot be audited from public sources.

## Backup and uninstall (what to do whichever plugin wins)

- Uninstall: the Preferences docs and the Aparajita README say data is deleted
  with the app. Kasa and Capgo: not documented for Android (Kasa documents iOS
  Keychain data surviving reinstall).
- Backup: with Capacitor's default `allowBackup="true"`, shared preferences files
  are included in Auto Backup (Android docs). The Keystore key does not come
  with them (stated in the Kasa README and in the Android
  `EncryptedSharedPreferences` warning). Result: after a restore, the token
  ciphertext is present and unreadable. Only Kasa documents that its plugin
  recovers from this. For the others, behaviour is not documented.
- Fix, from Android's docs: exclude the plugin's preferences file with
  `fullBackupContent` and `dataExtractionRules`, or set `allowBackup="false"`.
  The file names are `cap_sec.xml` (Kasa), `WSSecureStorageSharedPreferences`
  (Aparajita, per `SecureStorage.java`), `NativeBiometricSharedPreferences`
  (Capgo, per source). Android docs add that on Android 12+ devices from some
  manufacturers `allowBackup="false"` does not stop device-to-device transfer, so
  prefer explicit `data-extraction-rules` exclusions for both `cloud-backup` and
  `device-transfer`.

## Not verified

- No plugin was installed or run. Behaviour on restore, on lock-screen change and
  on key invalidation was read from docs and source, not observed.
- Capacitor 9 compatibility of every candidate. Aparajita issue #32 is the only
  evidence, and it is a question, not an answer. Kasa and Capgo peer ranges allow
  9 but that is not a support statement.
- Which Capacitor major the team will use. The repository has no Capacitor
  project yet at the time of writing.
- Whether the AES keys in Aparajita and Capgo's non-biometric path are
  hardware-backed. Android only guarantees this per device
  (`KeyInfo.getSecurityLevel()`); no plugin documents what it reports.
- Identity Vault's Android internals, price and licence.
- Smaller npm packages that matched "capacitor secure storage"
  (`@atroo/capacitor-secure-storage-plugin`, `@capnative/capacitor-secure-storage`,
  `better-capacitor-secure-storage-plugin` and others) were listed but not
  reviewed.

## Recommendation (judgement, not a finding)

Reasoning: the token is a short-lived session credential, the threat model in
the Capacitor guide is casual access to app storage, and the team needs a
maintained plugin, not a paid vendor.

1. Decide the Capacitor major first. All three plugins target 8; Capacitor 8 is
   supported until at least 2027-05-30, and Capacitor 9 support is unconfirmed
   for each. Staying on 8 for now is the lower-risk path.
2. Pick `@capgo/capacitor-native-biometric` and use `setData`/`getData`
   (`accessControl: NONE`) for the token, with biometric gating available later
   through the same API if the team wants it. Reasons: most active releases,
   AES-GCM with random IVs, StrongBox attempted first, and the only candidate
   with a Keystore-bound biometric option. Cost: a
   large API surface for a simple need, MPL-2.0, and a contradictory README
   heading to clear up with the maintainers.
3. If the team prefers the smallest surface and plain MIT, the runner-up is
   `@aparajita/capacitor-secure-storage`. If recovery from a backup restore is
   the main worry, `capacitor-secure-storage-plugin` is the only one that
   documents it, at the price of RSA PKCS#1 v1.5 and a 0.x version.
4. Whichever is chosen, set backup exclusions for its preferences file and test
   an `adb shell bmgr` backup and restore before release. Keep the token's
   lifetime short on the server side, and handle a failed read by sending the
   user through login again.
5. Do not use `@capacitor/preferences` for the token.
