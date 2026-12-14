export const PASSWORD_MIN_LENGTH = 8

export const PASSWORD_RULES = ['length', 'lowercase', 'uppercase'] as const
export type PasswordRule = (typeof PASSWORD_RULES)[number]

const checks: Record<PasswordRule, (password: string) => boolean> = {
  length: (password) => [...password].length >= PASSWORD_MIN_LENGTH,
  lowercase: (password) => /\p{Ll}/u.test(password),
  uppercase: (password) => /\p{Lu}/u.test(password),
}

export function unmetPasswordRules(password: string): PasswordRule[] {
  return PASSWORD_RULES.filter((rule) => !checks[rule](password))
}
