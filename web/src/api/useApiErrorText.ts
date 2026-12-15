import { useI18n } from 'vue-i18n'
import { ApiError } from '.'

export function useApiErrorText() {
  const { t } = useI18n()
  return (error: unknown): string =>
    t(`api.errors.${error instanceof ApiError ? error.kind : 'http'}`)
}
