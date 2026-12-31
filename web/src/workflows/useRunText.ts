import { useI18n } from 'vue-i18n'
import { useCatalogue } from '@/builder/useCatalogue'
import type { Run } from '.'

export function useRunText() {
  const { t, locale } = useI18n()
  const { catalogue } = useCatalogue()

  function componentLabel(id: string): string {
    const { actions, reactions } = catalogue.value
    return [...actions, ...reactions].find((def) => def.id === id)?.label ?? id
  }

  function comparisonText(written: { keyPath: string; comparison: string; value?: string }) {
    const def = catalogue.value.comparisons.find((c) => c.id === written.comparison)
    const text = `${written.keyPath} ${def?.label ?? written.comparison}`
    return written.value === undefined || def?.rightSide === 'none'
      ? text
      : `${text} “${written.value}”`
  }

  function outcomeText({ status, branch }: Pick<Run, 'status' | 'branch'>): string {
    if (status !== 'SUCCEEDED') return t(`workflows.history.outcomes.${status}`)
    if (branch === 'THEN') return t('workflows.history.outcomes.succeededThen')
    if (branch === 'ELSE') return t('workflows.history.outcomes.succeededElse')
    return t('workflows.history.outcomes.SUCCEEDED')
  }

  function problemText({ problem }: Pick<Run, 'problem'>): string {
    if (!problem) return ''
    const { node, missing } = problem
    if (!node) return t('workflows.history.problems.changed')
    return missing
      ? t('workflows.history.problems.missing', { node, value: missing })
      : t('workflows.history.problems.refused', { node })
  }

  function dateText(at: string, style: 'short' | 'medium' = 'short'): string {
    return new Intl.DateTimeFormat(locale.value, { dateStyle: style, timeStyle: style }).format(
      new Date(at),
    )
  }

  function checkedText(at: string | null): string {
    return at ? t('workflows.lastChecked', { when: dateText(at) }) : t('workflows.neverChecked')
  }

  return { componentLabel, comparisonText, outcomeText, problemText, dateText, checkedText }
}
