import vue from 'eslint-plugin-vue'
import svelte from 'eslint-plugin-svelte'
import solid from 'eslint-plugin-solid/configs/typescript'
import * as tsParser from '@typescript-eslint/parser'
import svelteParser from 'svelte-eslint-parser'
import vueParser from 'vue-eslint-parser'

// Each framework's own recommended flat config, nothing hand-picked, plus two additions:
//  - ESLint core `no-script-url` on every file, to see what the core rule does with templates;
//  - `svelte/valid-compile`, which is NOT in eslint-plugin-svelte's recommended set (3.24.1) and is
//    the only way a Svelte compiler warning (a11y_invalid_attribute) reaches ESLint.
export default [
  ...vue.configs['flat/recommended'],
  ...svelte.configs['flat/recommended'],
  {
    files: ['**/*.vue'],
    languageOptions: { parser: vueParser, parserOptions: { parser: tsParser } },
  },
  {
    files: ['**/*.svelte'],
    languageOptions: { parser: svelteParser, parserOptions: { parser: tsParser } },
    rules: { 'svelte/valid-compile': 'warn' },
  },
  {
    files: ['**/*.{ts,tsx}'],
    ...solid,
    languageOptions: { parser: tsParser },
  },
  {
    files: ['**/*.{vue,svelte,ts,tsx}'],
    rules: { 'no-script-url': 'error' },
  },
]
