import type { CatalogueQuery } from '@/api/generated/graphql'
import { toStepCatalogue } from '@/builder/catalogue'
import type { Locale } from '@/i18n'

type ServerCatalogue = CatalogueQuery['catalogue']
type Service = ServerCatalogue['services'][number]
type Component = Service['actions'][number]
type Parameter = Component['parameters'][number]
type Key = Component['keys'][number]

const LABELS = {
  en: {
    reviewRequested: 'Review requested on a pull request',
    repository: 'Repository',
    requestedReviewer: 'Requested reviewer',
    prTitle: 'Pull request title',
    prUrl: 'Pull request link',
    postMessage: 'Post a channel message',
    channel: 'Channel',
    message: 'Message',
    messageUrl: 'Message link',
    createTask: 'Create a task',
    content: 'Task',
    description: 'Description',
    taskUrl: 'Task link',
    comparisons: {
      equals: 'equals',
      does_not_equal: 'does not equal',
      contains: 'contains',
      does_not_contain: 'does not contain',
      starts_with: 'starts with',
      does_not_start_with: 'does not start with',
      ends_with: 'ends with',
      does_not_end_with: 'does not end with',
      is_present: 'is present',
      is_absent: 'is absent',
    },
  },
  fr: {
    reviewRequested: 'Relecture demandée sur une pull request',
    repository: 'Dépôt',
    requestedReviewer: 'Relecteur demandé',
    prTitle: 'Titre de la pull request',
    prUrl: 'Lien de la pull request',
    postMessage: 'Publier un message dans un salon',
    channel: 'Salon',
    message: 'Message',
    messageUrl: 'Lien du message',
    createTask: 'Créer une tâche',
    content: 'Tâche',
    description: 'Description',
    taskUrl: 'Lien de la tâche',
    comparisons: {
      equals: 'est égal à',
      does_not_equal: 'n’est pas égal à',
      contains: 'contient',
      does_not_contain: 'ne contient pas',
      starts_with: 'commence par',
      does_not_start_with: 'ne commence pas par',
      ends_with: 'se termine par',
      does_not_end_with: 'ne se termine pas par',
      is_present: 'est présent',
      is_absent: 'est absent',
    },
  },
} satisfies Record<Locale, Record<string, unknown>>

export const CHANNELS = [
  { value: '101', label: '#reviews' },
  { value: '102', label: '#releases' },
  { value: '103', label: '#random' },
]

function param(
  id: string,
  label: string,
  kind: string,
  more: Partial<Omit<Parameter, '__typename' | 'id' | 'label' | 'kind'>> = {},
): Parameter {
  return {
    __typename: 'Parameter',
    id,
    label,
    kind: kind as Parameter['kind'],
    required: false,
    acceptsKeyPaths: false,
    destination: false,
    lookedUp: false,
    options: [],
    ...more,
  }
}

function key(id: string, label: string, kind: string, presence: 'ALWAYS' | 'MAYBE'): Key {
  return { __typename: 'Key', id, label, kind: kind as Key['kind'], presence }
}

function component<T extends 'Action' | 'REAction'>(
  typename: T,
  id: string,
  name: string,
  parameters: Parameter[],
  keys: Key[],
) {
  return { __typename: typename, id, name, description: '', parameters, keys }
}

export function serverCatalogue(locale: Locale): ServerCatalogue {
  const label = LABELS[locale]
  const text = Object.entries(label.comparisons).map(([id, text]) => ({
    __typename: 'Comparison' as const,
    id: `${id.startsWith('is_') ? 'any' : 'text'}.${id}`,
    label: text,
    kinds: ['TEXT', 'LONG_TEXT', 'URL'] as ServerCatalogue['comparisons'][number]['kinds'],
    rightSide: (id.startsWith('is_') ? 'NONE' : 'SAME_KIND') as 'NONE' | 'SAME_KIND',
  }))
  return {
    __typename: 'Catalogue',
    services: [
      {
        __typename: 'Service',
        id: 'github',
        name: 'GitHub',
        actions: [
          component(
            'Action',
            'github.review_requested',
            label.reviewRequested,
            [param('repository', label.repository, 'TEXT', { required: true })],
            [
              key('requested_reviewer', label.requestedReviewer, 'TEXT', 'MAYBE'),
              key('pr_title', label.prTitle, 'TEXT', 'ALWAYS'),
              key('pr_url', label.prUrl, 'URL', 'ALWAYS'),
            ],
          ),
        ],
        reactions: [],
      },
      {
        __typename: 'Service',
        id: 'discord',
        name: 'Discord',
        actions: [],
        reactions: [
          component(
            'REAction',
            'discord.post_message',
            label.postMessage,
            [
              param('channel', label.channel, 'CHOICE', {
                required: true,
                destination: true,
                lookedUp: true,
              }),
              param('message', label.message, 'LONG_TEXT', {
                required: true,
                acceptsKeyPaths: true,
              }),
            ],
            [key('message_url', label.messageUrl, 'URL', 'ALWAYS')],
          ),
        ],
      },
      {
        __typename: 'Service',
        id: 'todoist',
        name: 'Todoist',
        actions: [],
        reactions: [
          component(
            'REAction',
            'todoist.create_task',
            label.createTask,
            [
              param('content', label.content, 'TEXT', { required: true, acceptsKeyPaths: true }),
              param('description', label.description, 'LONG_TEXT', { acceptsKeyPaths: true }),
            ],
            [key('task_url', label.taskUrl, 'URL', 'ALWAYS')],
          ),
        ],
      },
    ],
    comparisons: text,
  }
}

export function testCatalogue(locale: Locale = 'en') {
  return toStepCatalogue(serverCatalogue(locale))
}

export const sampleConnected = (service: string) => service === 'github'
