import type { Locale } from '@/i18n'
import type { StepCatalogue } from './model'

const LABELS = {
  en: {
    reviewRequested: 'GitHub · Review requested on a pull request',
    repository: 'Repository',
    postMessage: 'Discord · Post a channel message',
    channel: 'Channel',
    message: 'Message',
    createTask: 'Todoist · Create a task',
    content: 'Task',
    description: 'Description',
  },
  fr: {
    reviewRequested: 'GitHub · Relecture demandée sur une pull request',
    repository: 'Dépôt',
    postMessage: 'Discord · Publier un message dans un salon',
    channel: 'Salon',
    message: 'Message',
    createTask: 'Todoist · Créer une tâche',
    content: 'Tâche',
    description: 'Description',
  },
} satisfies Record<Locale, Record<string, string>>

export function sampleCatalogue(locale: Locale): StepCatalogue {
  const label = LABELS[locale]
  return {
    actions: [
      {
        id: 'github.review_requested',
        service: 'github',
        serviceName: 'GitHub',
        label: label.reviewRequested,
        params: [{ id: 'repository', label: label.repository, required: true }],
      },
    ],
    reactions: [
      {
        id: 'discord.post_message',
        service: 'discord',
        serviceName: 'Discord',
        label: label.postMessage,
        params: [
          { id: 'channel', label: label.channel, required: true },
          { id: 'message', label: label.message, required: true, long: true },
        ],
      },
      {
        id: 'todoist.create_task',
        service: 'todoist',
        serviceName: 'Todoist',
        label: label.createTask,
        params: [
          { id: 'content', label: label.content, required: true },
          { id: 'description', label: label.description, required: false, long: true },
        ],
      },
    ],
  }
}

export const sampleConnected = (service: string) => service === 'github'
