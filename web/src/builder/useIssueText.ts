import { useI18n } from 'vue-i18n'
import { MAX_COMPARISONS, MAX_NODES, type Issue, type Warning } from './model'

export function useIssueText() {
  const { t } = useI18n()

  function inComparison(issue: Issue | Warning, text: string, prefixed: boolean) {
    if (!('comparison' in issue)) return text
    return prefixed
      ? t('builder.issues.inComparison', { position: issue.comparison + 1, text })
      : text.charAt(0).toUpperCase() + text.slice(1)
  }

  function describeIssue(issue: Issue, prefixed: boolean): string {
    switch (issue.code) {
      case 'choose_action':
        return t('builder.issues.chooseAction')
      case 'choose_reaction':
        return t('builder.issues.chooseReaction')
      case 'required':
        return t('builder.issues.required', { param: issue.label })
      case 'not_connected':
        return t('builder.issues.notConnected', { service: issue.service })
      case 'both_branches_empty':
        return t('builder.issues.bothBranchesEmpty')
      case 'invalid_key_path':
        return t('builder.issues.invalidKeyPath', { param: issue.label })
      case 'key_path_not_accepted':
        return t('builder.issues.keyPathNotAccepted', { param: issue.label })
      case 'not_upstream':
      case 'unknown_key':
        return 'param' in issue
          ? t(`builder.issues.${issue.code === 'not_upstream' ? 'notUpstream' : 'unknownKey'}`, {
              param: issue.label,
              ref: issue.ref,
            })
          : inComparison(
              issue,
              t('builder.issues.comparedNotUpstream', { ref: issue.ref }),
              prefixed,
            )
      case 'optional_not_allowed':
        return t('builder.issues.optionalNotAllowed', { param: issue.label, ref: issue.ref })
      case 'comparison_count':
        return t('builder.issues.comparisonCount', { max: MAX_COMPARISONS })
      case 'left_side':
        return inComparison(issue, t('builder.issues.leftSide'), prefixed)
      case 'unknown_comparison':
      case 'comparison_kind':
        return inComparison(issue, t('builder.issues.comparisonKind'), prefixed)
      case 'empty_value':
        return inComparison(issue, t('builder.issues.emptyValue'), prefixed)
      case 'too_many_nodes':
        return t('builder.issues.tooManyNodes', { max: MAX_NODES, count: issue.count })
    }
  }

  function describeWarning(warning: Warning, prefixed: boolean): string {
    switch (warning.code) {
      case 'maybe_strict':
        return warning.optional
          ? t('builder.warnings.maybeStrict', {
              param: warning.label,
              ref: warning.ref,
              optional: warning.optional,
            })
          : t('builder.warnings.maybeStrictRequired', { param: warning.label, ref: warning.ref })
      case 'maybe_negative':
        return inComparison(warning, t('builder.warnings.maybeNegative'), prefixed)
    }
  }

  return {
    issueText: (issue: Issue) => describeIssue(issue, true),
    warningText: (warning: Warning) => describeWarning(warning, true),
    issueTextInPlace: (issue: Issue) => describeIssue(issue, false),
    warningTextInPlace: (warning: Warning) => describeWarning(warning, false),
  }
}
