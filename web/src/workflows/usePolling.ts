import { onMounted, onUnmounted } from 'vue'

export const POLL_INTERVAL_MS = 10_000

export function usePolling(refresh: () => void, interval = POLL_INTERVAL_MS) {
  let timer: ReturnType<typeof setInterval> | undefined
  onMounted(() => {
    timer = setInterval(refresh, interval)
  })
  onUnmounted(() => clearInterval(timer))
}
