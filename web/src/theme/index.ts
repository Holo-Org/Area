import { inject, ref, watch, type App, type InjectionKey, type Ref } from 'vue'

export const THEMES = ['light', 'dark'] as const
export type Theme = (typeof THEMES)[number]

export const THEME_STORAGE_KEY = 'area.theme'

const THEME_KEY: InjectionKey<Ref<Theme>> = Symbol('theme')

export function isTheme(value: unknown): value is Theme {
  return typeof value === 'string' && (THEMES as readonly string[]).includes(value)
}

export function initialTheme(
  saved: string | null = localStorage.getItem(THEME_STORAGE_KEY),
  prefersDark: boolean = window.matchMedia?.('(prefers-color-scheme: dark)').matches ?? false,
): Theme {
  if (isTheme(saved)) return saved
  return prefersDark ? 'dark' : 'light'
}

export function applyTheme(theme: Theme) {
  document.documentElement.dataset.theme = theme
  document.documentElement.style.colorScheme = theme
}

export function createAppTheme(theme: Theme = initialTheme()) {
  const current = ref<Theme>(theme)
  return {
    install(app: App) {
      app.provide(THEME_KEY, current)
      applyTheme(current.value)
      watch(current, (value) => {
        applyTheme(value)
        localStorage.setItem(THEME_STORAGE_KEY, value)
      })
    },
  }
}

export function useTheme(): Ref<Theme> {
  const theme = inject(THEME_KEY)
  if (!theme) throw new Error('useTheme needs the plugin from createAppTheme')
  return theme
}
