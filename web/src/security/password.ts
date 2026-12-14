export const PASSWORD_MIN_LENGTH = 15
export const PASSWORD_MAX_LENGTH = 128

export const PASSWORD_RULES = ['minLength', 'maxLength'] as const
export type PasswordRule = (typeof PASSWORD_RULES)[number]

export function normalizePassword(password: string): string {
  return password.normalize('NFC')
}

function length(password: string): number {
  return [...normalizePassword(password)].length
}

const checks: Record<PasswordRule, (password: string) => boolean> = {
  minLength: (password) => length(password) >= PASSWORD_MIN_LENGTH,
  maxLength: (password) => length(password) <= PASSWORD_MAX_LENGTH,
}

export function unmetPasswordRules(password: string): PasswordRule[] {
  return PASSWORD_RULES.filter((rule) => !checks[rule](password))
}
