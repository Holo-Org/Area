import { mkdirSync, writeFileSync, appendFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'

// Evidence goes where run.sh says (EVIDENCE_DIR), else ./evidence.
const dir = resolve(process.env.EVIDENCE_DIR ?? 'evidence')

export function start(file: string, header: string) {
  mkdirSync(dirname(resolve(dir, file)), { recursive: true })
  writeFileSync(resolve(dir, file), header + '\n')
}

export function line(file: string, text = '') {
  appendFileSync(resolve(dir, file), text + '\n')
}
