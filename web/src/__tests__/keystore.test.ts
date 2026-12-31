import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname, join } from 'node:path'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { openKeystoreStorage } from '@/platform'
import { ACCOUNT_STORAGE_KEY, createAppSession, SESSION_STORAGE_KEY, type Session } from '@/session'
import { fakeServer, type FakeServer } from './fakeServer'

const PLUGIN = '@capgo/capacitor-native-biometric'

const keystore = vi.hoisted(() => {
  const data = new Map<string, string>()
  return {
    data,
    getData: vi.fn(async ({ key }: { key: string }) => {
      const value = data.get(key)
      if (value === undefined) throw new Error('No data found')
      return { value }
    }),
    setData: vi.fn(async ({ key, value }: { key: string; value: string }) => {
      data.set(key, value)
    }),
    deleteData: vi.fn(async ({ key }: { key: string }) => {
      data.delete(key)
    }),
  }
})
vi.mock('@capgo/capacitor-native-biometric', () => ({ NativeBiometric: keystore }))

const written = () => vi.waitFor(() => expect(keystore.data.size).toBe(1))

describe('the session kept by the Android app', () => {
  beforeEach(() => {
    keystore.data.clear()
    vi.clearAllMocks()
    sessionStorage.clear()
    localStorage.clear()
  })

  it('is still there when the app starts again, and nowhere in the web storage', async () => {
    const server = fakeServer()
    server.add('ada', 'ada@example.com', 'a long enough password')
    const first = createAppSession(server.connect, await openKeystoreStorage())
    expect(first.isSignedIn.value).toBe(false)
    await first.signIn('ada', 'a long enough password')
    await written()
    expect([sessionStorage.length, localStorage.length]).toEqual([0, 0])

    const second = createAppSession(server.connect, await openKeystoreStorage())
    expect(second.isSignedIn.value).toBe(true)
    expect(second.account.value?.username).toBe('ada')
    await second.refresh()
    expect(second.isSignedIn.value).toBe(true)
  })

  it.each<[string, (session: Session, server: FakeServer) => Promise<void>]>([
    ['logs out', (session) => session.signOut()],
    [
      'comes back to a session that ended',
      (session, server) => {
        server.revokeAll()
        return session.refresh()
      },
    ],
  ])('is deleted once the user %s', async (_, leave) => {
    const server = fakeServer()
    server.add('ada', 'ada@example.com', 'a long enough password')
    const session = createAppSession(server.connect, await openKeystoreStorage())
    await session.signIn('ada', 'a long enough password')
    await written()
    await leave(session, server)
    await vi.waitFor(() => expect(keystore.data.size).toBe(0))
  })

  it('counts as absent when the Keystore cannot decrypt it, and can be kept again', async () => {
    keystore.data.set('session', 'restored from another phone')
    const storage = await openKeystoreStorage()
    expect(storage.getItem(SESSION_STORAGE_KEY)).toBeNull()
    keystore.getData.mockRejectedValueOnce(new Error('Failed to get data'))
    const again = await openKeystoreStorage()
    expect(again.getItem(SESSION_STORAGE_KEY)).toBeNull()
    again.setItem(SESSION_STORAGE_KEY, 'token')
    again.setItem(ACCOUNT_STORAGE_KEY, '{}')
    await vi.waitFor(async () =>
      expect((await openKeystoreStorage()).getItem(ACCOUNT_STORAGE_KEY)).toBe('{}'),
    )
    expect((await openKeystoreStorage()).getItem(SESSION_STORAGE_KEY)).toBe('token')
  })

  it('lasts until the app closes when the Keystore refuses to keep it', async () => {
    const log = vi.spyOn(console, 'error').mockImplementation(() => undefined)
    keystore.setData.mockRejectedValue(new Error('Failed to save data'))
    const storage = await openKeystoreStorage()
    storage.setItem(SESSION_STORAGE_KEY, 'token')
    await vi.waitFor(() => expect(log).toHaveBeenCalledOnce())
    expect(storage.getItem(SESSION_STORAGE_KEY)).toBe('token')
    log.mockRestore()
  })

  it('stays out of the backups', () => {
    const plugin = dirname(createRequire(import.meta.url).resolve(`${PLUGIN}/package.json`))
    const java = 'android/src/main/java/ee/forgr/biometric/NativeBiometric.java'
    const [, name] = /NATIVE_BIOMETRIC_SHARED_PREFERENCES = "(\w+)"/.exec(
      readFileSync(join(plugin, java), 'utf8'),
    )!
    const main = join(import.meta.dirname, '../../android/app/src/main')
    const excluded = (rules: string) =>
      readFileSync(join(main, `res/xml/${rules}.xml`), 'utf8').split(
        `<exclude domain="sharedpref" path="${name}.xml" />`,
      ).length - 1
    expect([excluded('backup_rules'), excluded('data_extraction_rules')]).toEqual([1, 2])
    const manifest = readFileSync(join(main, 'AndroidManifest.xml'), 'utf8')
    expect(manifest).toContain('android:fullBackupContent="@xml/backup_rules"')
    expect(manifest).toContain('android:dataExtractionRules="@xml/data_extraction_rules"')
  })
})
