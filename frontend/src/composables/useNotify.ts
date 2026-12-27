import { reactive } from 'vue'

export interface NotifyOptions {
  title: string
  description?: string
  type?: 'info' | 'success' | 'warning' | 'error'
  duration?: number
}

export interface NotifyItem extends NotifyOptions {
  id: number
}

let nextId = 1
export const notifyState = reactive<{ items: NotifyItem[] }>({
  items: [],
})

export function dismissNotify(id: number) {
  const idx = notifyState.items.findIndex(i => i.id === id)
  if (idx !== -1) notifyState.items.splice(idx, 1)
}

export function useNotify() {
  return {
    create(options: NotifyOptions) {
      const id = nextId++
      const item: NotifyItem = {
        id,
        type: 'info',
        duration: 4500,
        ...options,
      }
      notifyState.items.push(item)
      if (item.duration && item.duration > 0) {
        setTimeout(() => dismissNotify(id), item.duration)
      }
      return { destroy: () => dismissNotify(id) }
    },
  }
}
