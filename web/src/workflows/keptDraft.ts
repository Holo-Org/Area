import type { Draft } from '@/builder/model'

export const DRAFTS_STORAGE_KEY = 'area.drafts'

export interface KeptDraft {
  username: string
  name: string
  draft: Draft
}

function read(storage: Storage): Record<string, KeptDraft> {
  try {
    const saved = JSON.parse(storage.getItem(DRAFTS_STORAGE_KEY) ?? '{}')
    return saved && typeof saved === 'object' && !Array.isArray(saved) ? saved : {}
  } catch {
    return {}
  }
}

/** The unsaved changes of one editor, kept in the tab for the account that made them. */
export function keptDraft(
  username: string | undefined,
  workflowId = 'new',
  storage: Storage = sessionStorage,
) {
  function write(kept: KeptDraft | undefined) {
    const drafts = { ...read(storage) }
    if (kept) drafts[workflowId] = kept
    else delete drafts[workflowId]
    storage.setItem(DRAFTS_STORAGE_KEY, JSON.stringify(drafts))
  }

  return {
    load(): KeptDraft | undefined {
      const kept = read(storage)[workflowId]
      return username && kept?.username === username && kept.draft?.trigger ? kept : undefined
    },
    keep(name: string, draft: Draft) {
      if (username) write({ username, name, draft })
    },
    drop() {
      write(undefined)
    },
  }
}

export function dropEveryDraft(storage: Storage = sessionStorage) {
  storage.removeItem(DRAFTS_STORAGE_KEY)
}
