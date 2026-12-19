import { computed, inject, ref, watch, type App, type InjectionKey, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ApiClient } from '@/api'
import type { Locale } from '@/i18n'
import { EMPTY_CATALOGUE, toStepCatalogue } from './catalogue'
import type { OptionDef, StepCatalogue } from './model'
import { catalogueQuery, parameterOptionsQuery } from './operations'

export const OPTIONS_PAGE = 50

export type CatalogueState = 'loading' | 'ready' | 'failed'

interface Entry {
  state: CatalogueState
  catalogue: StepCatalogue
  error: unknown
}

export interface CatalogueStore {
  entry(locale: Locale): Readonly<Ref<Entry>>
  load(locale: Locale): Promise<void>
  options(
    component: string,
    parameter: string,
    search: string,
    locale: Locale,
  ): Promise<OptionDef[]>
}

const CATALOGUE_KEY: InjectionKey<CatalogueStore> = Symbol('catalogue')

const LOCALES: Record<Locale, 'EN' | 'FR'> = { en: 'EN', fr: 'FR' }

export function createCatalogueStore(api: ApiClient) {
  const entries = new Map<Locale, Ref<Entry>>()
  const pending = new Map<Locale, Promise<void>>()

  function entry(locale: Locale): Ref<Entry> {
    let found = entries.get(locale)
    if (!found) {
      found = ref<Entry>({ state: 'loading', catalogue: EMPTY_CATALOGUE, error: null })
      entries.set(locale, found)
    }
    return found
  }

  async function fetch(locale: Locale) {
    const current = entry(locale)
    try {
      const { catalogue } = await api.request(catalogueQuery, { locale: LOCALES[locale] })
      current.value = { state: 'ready', catalogue: toStepCatalogue(catalogue), error: null }
    } catch (error) {
      current.value = { ...current.value, state: 'failed', error }
    } finally {
      pending.delete(locale)
    }
  }

  const store: CatalogueStore = {
    entry,
    load(locale) {
      const current = entry(locale)
      if (current.value.state === 'ready') return Promise.resolve()
      let running = pending.get(locale)
      if (!running) {
        current.value = { ...current.value, state: 'loading' }
        running = fetch(locale)
        pending.set(locale, running)
      }
      return running
    },
    async options(component, parameter, search, locale) {
      const { parameterOptions } = await api.request(parameterOptionsQuery, {
        component,
        parameter,
        search,
        first: OPTIONS_PAGE,
        locale: LOCALES[locale],
      })
      return parameterOptions.map(({ value, label }) => ({ value, label }))
    },
  }

  return {
    ...store,
    install(app: App) {
      app.provide(CATALOGUE_KEY, store)
    },
  }
}

export function useCatalogueStore(): CatalogueStore {
  const store = inject(CATALOGUE_KEY)
  if (!store) throw new Error('useCatalogue needs the plugin from createCatalogueStore')
  return store
}

export function useCatalogue() {
  const store = useCatalogueStore()
  const { locale } = useI18n()
  const current = computed(() => store.entry(locale.value as Locale).value)
  const shown = ref<StepCatalogue | null>(null)
  watch(locale, (next) => void store.load(next as Locale), { immediate: true })
  watch(
    current,
    (entry) => {
      if (entry.state === 'ready') shown.value = entry.catalogue
    },
    { immediate: true },
  )

  return {
    catalogue: computed(() => shown.value ?? EMPTY_CATALOGUE),
    state: computed<CatalogueState>(() => (shown.value ? 'ready' : current.value.state)),
    error: computed(() => current.value.error),
    reload: () => store.load(locale.value as Locale),
    connected: () => false,
    options: (component: string, parameter: string, search: string) =>
      store.options(component, parameter, search, locale.value as Locale),
  }
}
