import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'

const PACKAGES = ['@capacitor/android', '@capacitor/core', '@capacitor/cli']
const LINE = '8'

const manifest = JSON.parse(readFileSync(new URL('../package.json', import.meta.url), 'utf8'))
const pinned = { ...manifest.dependencies, ...manifest.devDependencies }

let behind = false
for (const name of PACKAGES) {
  const published = JSON.parse(
    execFileSync('npm', ['view', `${name}@${LINE}`, 'version', '--json'], { encoding: 'utf8' }),
  )
  const newest = [published].flat().at(-1)
  if (pinned[name] === newest) {
    console.log(`${name} ${pinned[name]}: newest ${LINE}.x`)
  } else {
    console.error(`${name} ${pinned[name]}: ${newest} is out, update to it`)
    behind = true
  }
}
process.exit(behind ? 1 : 0)
