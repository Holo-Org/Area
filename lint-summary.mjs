// Reads `eslint --format json` on stdin, prints one line per message: file:line:col rule (severity) message
import { readFileSync } from 'node:fs'
import { relative } from 'node:path'
const results = JSON.parse(readFileSync(0, 'utf8'))
let n = 0
for (const r of results) {
  const file = relative(process.cwd(), r.filePath)
  if (!r.messages.length) console.log(`${file}: no messages`)
  for (const m of r.messages) {
    n++
    console.log(`${file}:${m.line}:${m.column}  ${m.ruleId ?? '(parse)'}  ${m.severity === 2 ? 'error' : 'warn'}  ${m.message}`)
  }
}
console.log(`\n${n} messages in ${results.length} files`)
