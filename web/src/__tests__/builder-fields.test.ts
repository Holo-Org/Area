import { afterEach, describe, expect, it, vi } from 'vitest'
import { cleanup, render, screen } from '@testing-library/vue'
import userEvent from '@testing-library/user-event'
import axe from 'axe-core'
import { ApiError } from '@/api'
import BuilderForm from '@/builder/BuilderForm.vue'
import { kindOf, toStepCatalogue } from '@/builder/catalogue'
import { LOOKUP_KEY, type Lookup } from '@/builder/lookup'
import type { StepCatalogue } from '@/builder/model'
import { useBuilder } from '@/builder/useBuilder'
import { createAppI18n } from '@/i18n'
import { CHANNELS, serverCatalogue, testCatalogue } from './catalogue'

const always = () => true

function withTrigger(catalogue: StepCatalogue, params: StepCatalogue['actions'][number]['params']) {
  return {
    ...catalogue,
    actions: [
      {
        id: 'test.every_kind',
        service: 'test',
        serviceName: 'Test',
        label: 'Test · Every kind',
        params,
        keys: [],
      },
    ],
  }
}

function renderBuilder(catalogue: StepCatalogue, lookup?: Lookup, locale: 'en' | 'fr' = 'en') {
  const builder = useBuilder()
  const view = render(BuilderForm, {
    props: { builder, catalogue, connected: always },
    global: {
      plugins: [createAppI18n(locale)],
      provide: lookup ? { [LOOKUP_KEY as symbol]: lookup } : {},
    },
  })
  return { builder, ...view }
}

async function openTrigger(user: ReturnType<typeof userEvent.setup>, label: string) {
  await user.click(screen.getByRole('button', { name: /^trigger/ }))
  await user.selectOptions(screen.getByLabelText('Action'), label)
}

async function violations(container: Element) {
  const result = await axe.run(container, { rules: { 'color-contrast': { enabled: false } } })
  return result.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(' | ')}`)
}

describe('the catalogue from the server', () => {
  it('reads each kind it knows, and any other as unsupported', () => {
    expect(['TEXT', 'LONG_TEXT', 'NUMBER', 'CHOICE', 'FILE'].map(kindOf)).toEqual([
      'text',
      'long_text',
      'number',
      'choice',
      'file',
    ])
    expect(kindOf('HOLOGRAM')).toBe('unsupported')
  })

  it('names each Action after its service, and keeps a comparison it cannot fill in apart', () => {
    const server = serverCatalogue('fr')
    server.comparisons.push({
      __typename: 'Comparison',
      id: 'number.more_than',
      label: 'plus de',
      kinds: ['NUMBER'],
      rightSide: 'AMOUNT',
    })
    const catalogue = toStepCatalogue(server)
    expect(catalogue.actions[0]?.label).toBe('GitHub · Relecture demandée sur une pull request')
    expect(catalogue.reactions.map((r) => r.service)).toEqual(['discord', 'todoist'])
    expect(catalogue.reactions[0]?.params[0]).toMatchObject({ kind: 'choice', lookedUp: true })
    expect(catalogue.comparisons[catalogue.comparisons.length - 1]).toMatchObject({
      rightSide: 'unsupported',
    })
  })
})

describe('the fields of a step', () => {
  afterEach(cleanup)

  it('gives each kind its own field, and says when one is not supported', async () => {
    const catalogue = withTrigger(testCatalogue(), [
      {
        id: 'size',
        label: 'Size',
        kind: 'choice',
        required: true,
        acceptsKeyPaths: false,
        options: [
          { value: 's', label: 'Small' },
          { value: 'l', label: 'Large' },
        ],
      },
      {
        id: 'draft',
        label: 'Drafts too',
        kind: 'boolean',
        required: false,
        acceptsKeyPaths: false,
      },
      { id: 'days', label: 'Days', kind: 'number', required: false, acceptsKeyPaths: false },
      { id: 'since', label: 'Since', kind: 'date', required: false, acceptsKeyPaths: false },
      { id: 'scan', label: 'Scan', kind: 'file', required: false, acceptsKeyPaths: false },
      { id: 'beam', label: 'Beam', kind: 'unsupported', required: false, acceptsKeyPaths: false },
    ])
    const { builder, container } = renderBuilder(catalogue)
    const user = userEvent.setup()
    await openTrigger(user, 'Test · Every kind')

    await user.selectOptions(screen.getByLabelText(/^Size/), 'Large')
    await user.click(screen.getByLabelText(/^Drafts too/))
    await user.type(screen.getByLabelText(/^Days/), '3')
    expect((screen.getByLabelText(/^Days/) as HTMLInputElement).type).toBe('number')
    expect((screen.getByLabelText(/^Since/) as HTMLInputElement).type).toBe('date')
    expect(builder.draft.value.trigger.settings).toMatchObject({
      size: 'l',
      draft: 'true',
      days: '3',
    })
    expect(
      screen.getAllByText('This kind of setting is not supported by this version of AREA yet.'),
    ).toHaveLength(2)
    expect(await violations(container)).toEqual([])
  })

  it('searches a looked-up choice and keeps the label of the one picked', async () => {
    const lookup = vi.fn<Lookup>(async (_c, _p, search) =>
      CHANNELS.filter((c) => c.label.includes(search)),
    )
    const { builder, container } = renderBuilder(testCatalogue(), lookup)
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Add a step after trigger' }))
    const reaction = screen.queryByRole('button', { name: 'Reaction' })
    if (reaction) await user.click(reaction)
    await user.selectOptions(screen.getByLabelText('Reaction'), 'Discord · Post a channel message')

    const channel = screen.getByLabelText(/^Channel/)
    await user.click(channel)
    expect(await screen.findByRole('button', { name: '#releases' })).toBeTruthy()
    await user.type(channel, 'rev')
    await vi.waitFor(() => expect(screen.queryByRole('button', { name: '#releases' })).toBeNull())
    expect(lookup).toHaveBeenLastCalledWith('discord.post_message', 'channel', 'rev')
    expect(screen.getByText('1 option found.')).toBeTruthy()
    expect(await violations(container)).toEqual([])

    await user.click(screen.getByRole('button', { name: '#reviews' }))
    const step = builder.draft.value.reactions[0]!
    expect(step.settings.channel).toBe('101')
    expect(step.labels).toEqual({ channel: '#reviews' })
    expect(document.activeElement?.textContent?.trim()).toBe('Change')
    expect(screen.getByText('#reviews')).toBeTruthy()

    await user.click(screen.getByRole('button', { name: 'Change' }))
    expect(step.settings.channel).toBe('')
    expect(step.labels).toEqual({})
    expect(document.activeElement).toBe(screen.getByLabelText(/^Channel/))
  })

  it('says when the options cannot be loaded', async () => {
    renderBuilder(testCatalogue(), () => Promise.reject(new Error('down')))
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Add a step after trigger' }))
    const reaction = screen.queryByRole('button', { name: 'Reaction' })
    if (reaction) await user.click(reaction)
    await user.selectOptions(screen.getByLabelText('Reaction'), 'Discord · Post a channel message')
    await user.click(screen.getByLabelText(/^Channel/))
    expect(await screen.findByText(/^The options could not be loaded\./)).toBeTruthy()
    expect(screen.queryByRole('button', { name: '#reviews' })).toBeNull()
  })

  it('says when the server refuses to list the options, without asking to try again', async () => {
    renderBuilder(testCatalogue(), () =>
      Promise.reject(new ApiError('graphql', 'this server is not configured for Discord')),
    )
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Add a step after trigger' }))
    const reaction = screen.queryByRole('button', { name: 'Reaction' })
    if (reaction) await user.click(reaction)
    await user.selectOptions(screen.getByLabelText('Reaction'), 'Discord · Post a channel message')
    await user.click(screen.getByLabelText(/^Channel/))
    expect(
      await screen.findByText(/^The server cannot list the options for this setting\./),
    ).toBeTruthy()
    expect(screen.queryByText(/Try again in a moment/)).toBeNull()
  })

  it.each(['en', 'fr'] as const)(
    'says when the server offers no action to start with (%s)',
    async (locale) => {
      const { container } = renderBuilder(
        { ...testCatalogue(locale), actions: [] },
        undefined,
        locale,
      )
      await userEvent.click(screen.getByRole('button', { name: /^trigger/ }))
      expect(
        screen.getByText(
          locale === 'en'
            ? /^This server offers no action to start a workflow with/
            : /^Ce serveur ne propose aucune action/,
        ),
      ).toBeTruthy()
      expect(screen.queryByRole('combobox')).toBeNull()
      expect(await violations(container)).toEqual([])
    },
  )
})
