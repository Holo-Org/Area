import { useI18n } from 'vue-i18n'
import type { Comparison } from '@/builder/model'
import { useCatalogue } from '@/builder/useCatalogue'
import type { Run } from './runs'

export function useRunText() {
  const { t, locale } = useI18n()
  const { catalogue } = useCatalogue()

  function componentLabel(id: string): string {
    const { actions, reactions } = catalogue.value
    return [...actions, ...reactions].find((def) => def.id === id)?.label ?? id
  }

  function comparisonText(comparison: Comparison): string {
    const def = catalogue.value.comparisons.find((c) => c.id === comparison.comparison)
    const operator = def?.label ?? comparison.comparison
    return def?.rightSide === 'none'
      ? `${comparison.keyPath} ${operator}`
      : `${comparison.keyPath} ${operator} “${comparison.value}”`
  }

  function outcomeText(run: Run): string {
    if (run.outcome !== 'completed') return t(`workflows.history.outcomes.${run.outcome}`)
    if (run.branch === 'then') return t('workflows.history.outcomes.completedThen')
    if (run.branch === 'else') return t('workflows.history.outcomes.completedElse')
    return t('workflows.history.outcomes.completed')
  }

  function dateText(at: string, style: 'short' | 'medium' = 'short'): string {
    return new Intl.DateTimeFormat(locale.value, { dateStyle: style, timeStyle: style }).format(
      new Date(at),
    )
  }

  function checkedText(at: string | undefined): string {
    return at
      ? t('workflows.checks.lastChecked', { when: dateText(at) })
      : t('workflows.checks.never')
  }

  return { componentLabel, comparisonText, outcomeText, dateText, checkedText }
}
