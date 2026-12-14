import type { StepCatalogue } from './model'

// A stand-in for the server's catalogue, with the services of the MVP workflow:
// a review requested on GitHub becomes a Discord message and a Todoist task.
// T39 replaces it with the `catalogue` query.
export const sampleCatalogue: StepCatalogue = {
  actions: [
    {
      id: 'github.review_requested',
      service: 'github',
      serviceName: 'GitHub',
      label: 'GitHub · Review requested on a pull request',
      params: [{ id: 'repository', label: 'Repository', required: true }],
    },
  ],
  reactions: [
    {
      id: 'discord.post_message',
      service: 'discord',
      serviceName: 'Discord',
      label: 'Discord · Post a channel message',
      params: [
        { id: 'channel', label: 'Channel', required: true },
        { id: 'message', label: 'Message', required: true, long: true },
      ],
    },
    {
      id: 'todoist.create_task',
      service: 'todoist',
      serviceName: 'Todoist',
      label: 'Todoist · Create a task',
      params: [
        { id: 'content', label: 'Task', required: true },
        { id: 'description', label: 'Description', required: false, long: true },
      ],
    },
  ],
}

export const sampleConnected = (service: string) => service === 'github'
