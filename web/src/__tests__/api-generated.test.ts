// @vitest-environment node
import { readdir, readFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'
import { basename, join } from 'node:path'
import { generate } from '@graphql-codegen/cli'
import { expect, it } from 'vitest'
import config from '../../codegen'

const root = fileURLToPath(new URL('../..', import.meta.url))
const generated = join(root, 'src/api/generated')

it('keeps src/api/generated in step with schema.graphql and the operations', async () => {
  const outputs = (await generate({ ...config, cwd: root, silent: true }, false)) ?? []

  const written = (await readdir(generated)).sort()
  const expected = outputs.map((output) => basename(output.filename)).sort()
  expect(written, 'run `npm run codegen`').toEqual(expected)

  for (const output of outputs) {
    const file = join(generated, basename(output.filename))
    expect(await readFile(file, 'utf8'), `run \`npm run codegen\`: ${file}`).toBe(output.content)
  }
}, 60_000)
