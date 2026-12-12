import { createI18n } from 'vue-i18n'
import en from './locales/en.json'
import fr from './locales/fr.json'

export type MessageSchema = typeof en

export const SUPPORTED_LOCALES = ['en', 'fr'] as const
export type Locale = (typeof SUPPORTED_LOCALES)[number]

export const DEFAULT_LOCALE: Locale = 'en'
export const LOCALE_STORAGE_KEY = 'area.locale'

export function isLocale(value: unknown): value is Locale {
  return typeof value === 'string' && (SUPPORTED_LOCALES as readonly string[]).includes(value)
}

/**
 * The locale to start with: the user's saved choice, else the first supported language the
 * browser prefers, else English.
 */
export function initialLocale(
  saved: string | null = localStorage.getItem(LOCALE_STORAGE_KEY),
  preferred: readonly string[] = navigator.languages ?? [navigator.language],
): Locale {
  if (isLocale(saved)) return saved
  for (const tag of preferred) {
    const language = tag.toLowerCase().split('-')[0]
    if (isLocale(language)) return language
  }
  return DEFAULT_LOCALE
}

export function createAppI18n(locale: Locale = initialLocale()) {
  return createI18n<[MessageSchema], Locale>({
    legacy: false,
    locale,
    fallbackLocale: DEFAULT_LOCALE,
    messages: { en, fr },
  })
}

/** Keeps `<html lang>` in step, so that screen readers pronounce the page in the right language. */
export function applyDocumentLocale(locale: Locale) {
  document.documentElement.lang = locale
}
