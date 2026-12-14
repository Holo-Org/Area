import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Locale } from '@/i18n'
import { sampleCatalogue, sampleConnected } from './sample'

export function useCatalogue() {
  const { locale } = useI18n()
  const catalogue = computed(() => sampleCatalogue(locale.value as Locale))
  return { catalogue, connected: sampleConnected }
}
