import { computed, onMounted, onUnmounted, ref, type Ref } from 'vue'
import { useSession } from '.'

const MINUTE = 60_000
const TICK = 10_000

// The server's own limits for a session opened in a browser.
export const IDLE_LIMIT = 30 * MINUTE
export const TOTAL_LIMIT = 120 * MINUTE

export const WARN_BEFORE = 5 * MINUTE
export const KEEP_ALIVE_EVERY = 5 * MINUTE

/**
 * Counts what the user does inside `root` as activity for the server, and tells when the
 * session is about to end.
 */
export function useSessionExpiry(root: Ref<HTMLElement | undefined>) {
  const session = useSession()
  const now = ref(Date.now())
  const usedAt = ref<number>()
  let askedAt = 0

  const expiry = computed(() => {
    const startedAt = session.startedAt.value
    if (startedAt === null || usedAt.value === undefined) return null
    const total = startedAt + TOTAL_LIMIT
    const idle = usedAt.value + IDLE_LIMIT
    return idle < total ? { at: idle, extendable: true } : { at: total, extendable: false }
  })

  const warning = computed(() =>
    expiry.value && expiry.value.at - now.value <= WARN_BEFORE ? expiry.value : null,
  )

  async function extend() {
    askedAt = Date.now()
    try {
      await session.refresh()
      usedAt.value = askedAt
    } catch {
      // The next activity asks again, and the page keeps working meanwhile.
    }
    now.value = Date.now()
  }

  function onActivity() {
    if (Date.now() - askedAt >= KEEP_ALIVE_EVERY) void extend()
  }

  function tick() {
    now.value = Date.now()
    if (expiry.value && now.value >= expiry.value.at) void extend()
  }

  let timer: ReturnType<typeof setInterval> | undefined
  onMounted(() => {
    void extend()
    timer = setInterval(tick, TICK)
    for (const event of ['input', 'keydown', 'pointerdown']) {
      root.value?.addEventListener(event, onActivity)
    }
  })
  onUnmounted(() => clearInterval(timer))

  return { warning, extend }
}
