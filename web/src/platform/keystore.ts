export type KeyValueStorage = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>

const KEY = 'session'

/**
 * Reads what the app keeps encrypted by the Android Keystore, and returns it as a storage that
 * answers from memory and writes each change through. What cannot be decrypted counts as empty.
 */
export async function openKeystoreStorage(): Promise<KeyValueStorage> {
  const { NativeBiometric } = await import('@capgo/capacitor-native-biometric')
  const items = new Map<string, string>()
  try {
    const { value } = await NativeBiometric.getData({ key: KEY })
    for (const [name, item] of Object.entries(JSON.parse(value))) items.set(name, String(item))
  } catch {
    items.clear()
  }

  let written = Promise.resolve()
  function write() {
    written = written
      .then(() =>
        items.size
          ? NativeBiometric.setData({ key: KEY, value: JSON.stringify(Object.fromEntries(items)) })
          : NativeBiometric.deleteData({ key: KEY }),
      )
      .catch((error) => console.error('The session is not kept on this device.', error))
  }

  return {
    getItem: (name) => items.get(name) ?? null,
    setItem(name, value) {
      items.set(name, value)
      write()
    },
    removeItem(name) {
      if (items.delete(name)) write()
    },
  }
}
