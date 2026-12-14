import type { Locale } from '@/i18n'
import type { ComparisonDef, Kind, StepCatalogue } from './model'

const LABELS = {
  en: {
    reviewRequested: 'GitHub · Review requested on a pull request',
    repository: 'Repository',
    requestedReviewer: 'Requested reviewer',
    prTitle: 'Pull request title',
    prUrl: 'Pull request link',
    postMessage: 'Discord · Post a channel message',
    channel: 'Channel',
    message: 'Message',
    messageUrl: 'Message link',
    createTask: 'Todoist · Create a task',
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
    reviewRequested: 'GitHub · Relecture demandée sur une pull request',
    repository: 'Dépôt',
    requestedReviewer: 'Relecteur demandé',
    prTitle: 'Titre de la pull request',
    prUrl: 'Lien de la pull request',
    postMessage: 'Discord · Publier un message dans un salon',
    channel: 'Salon',
    message: 'Message',
    messageUrl: 'Lien du message',
    createTask: 'Todoist · Créer une tâche',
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

const TEXTUAL: Kind[] = ['text', 'long_text', 'url']

function comparisons(labels: Record<string, string>): ComparisonDef[] {
  const text = ['equals', 'does_not_equal', 'contains', 'does_not_contain']
    .concat(['starts_with', 'does_not_start_with', 'ends_with', 'does_not_end_with'])
    .map((id) => ({
      id: `text.${id}`,
      label: labels[id]!,
      kinds: TEXTUAL,
      rightSide: 'same_kind' as const,
    }))
  const any = ['is_present', 'is_absent'].map((id) => ({
    id: `any.${id}`,
    label: labels[id]!,
    kinds: TEXTUAL,
    rightSide: 'none' as const,
  }))
  return [...text, ...any]
}

export function sampleCatalogue(locale: Locale): StepCatalogue {
  const label = LABELS[locale]
  return {
    actions: [
      {
        id: 'github.review_requested',
        service: 'github',
        serviceName: 'GitHub',
        label: label.reviewRequested,
        params: [
          {
            id: 'repository',
            label: label.repository,
            kind: 'text',
            required: true,
            acceptsKeyPaths: false,
          },
        ],
        keys: [
          {
            id: 'requested_reviewer',
            label: label.requestedReviewer,
            kind: 'text',
            presence: 'maybe',
          },
          { id: 'pr_title', label: label.prTitle, kind: 'text', presence: 'always' },
          { id: 'pr_url', label: label.prUrl, kind: 'url', presence: 'always' },
        ],
      },
    ],
    reactions: [
      {
        id: 'discord.post_message',
        service: 'discord',
        serviceName: 'Discord',
        label: label.postMessage,
        params: [
          {
            id: 'channel',
            label: label.channel,
            kind: 'text',
            required: true,
            acceptsKeyPaths: false,
            destination: true,
          },
          {
            id: 'message',
            label: label.message,
            kind: 'long_text',
            required: true,
            acceptsKeyPaths: true,
          },
        ],
        keys: [{ id: 'message_url', label: label.messageUrl, kind: 'url', presence: 'always' }],
      },
      {
        id: 'todoist.create_task',
        service: 'todoist',
        serviceName: 'Todoist',
        label: label.createTask,
        params: [
          {
            id: 'content',
            label: label.content,
            kind: 'text',
            required: true,
            acceptsKeyPaths: true,
          },
          {
            id: 'description',
            label: label.description,
            kind: 'long_text',
            required: false,
            acceptsKeyPaths: true,
          },
        ],
        keys: [{ id: 'task_url', label: label.taskUrl, kind: 'url', presence: 'always' }],
      },
    ],
    comparisons: comparisons(label.comparisons),
  }
}

export const sampleConnected = (service: string) => service === 'github'
