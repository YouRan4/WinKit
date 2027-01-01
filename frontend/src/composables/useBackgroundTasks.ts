import { reactive, computed } from 'vue'

export interface BackgroundTask {
  key: string
  title: string
  description?: string
  startedAt: number
}

export interface WinSxSInfo {
  actualSize?: string
  reclaimable?: string
  recommended?: boolean
  error?: string
}

export const backgroundTaskState = reactive<{
  tasks: BackgroundTask[]
  winsxsInfo: WinSxSInfo | null
}>({
  tasks: [],
  winsxsInfo: null,
})

export function isTaskRunning(key: string): boolean {
  return backgroundTaskState.tasks.some(t => t.key === key)
}

export function isAnyTaskRunning(keys: string[]): boolean {
  return keys.some(k => isTaskRunning(k))
}

export function useTaskRunning(keys: string | string[]) {
  const list = Array.isArray(keys) ? keys : [keys]
  return computed(() => isAnyTaskRunning(list))
}

export function updateBackgroundTask(
  key: string,
  patch: { title?: string; description?: string },
) {
  const task = backgroundTaskState.tasks.find(t => t.key === key)
  if (!task) return
  if (patch.title !== undefined) task.title = patch.title
  if (patch.description !== undefined) task.description = patch.description
}

export interface RunBackgroundTaskOptions<T> {
  key: string
  conflictKeys?: string[]
  title: string
  description?: string
  run: () => Promise<T>
}

export async function runBackgroundTask<T>(
  opts: RunBackgroundTaskOptions<T>,
): Promise<{ skipped: boolean; result?: T; error?: unknown }> {
  const checkKeys = [opts.key, ...(opts.conflictKeys || [])]
  if (isAnyTaskRunning(checkKeys)) {
    return { skipped: true }
  }

  backgroundTaskState.tasks.push({
    key: opts.key,
    title: opts.title,
    description: opts.description,
    startedAt: Date.now(),
  })

  try {
    const result = await opts.run()
    return { skipped: false, result }
  } catch (error) {
    return { skipped: false, error }
  } finally {
    const idx = backgroundTaskState.tasks.findIndex(t => t.key === opts.key)
    if (idx !== -1) {
      backgroundTaskState.tasks.splice(idx, 1)
    }
  }
}
