// Toast Composable - Global toast management
import { reactive } from 'vue'
import type { App } from 'vue'

export interface Toast {
  id: string
  type: 'success' | 'error' | 'warning' | 'info'
  title: string
  description?: string
  duration?: number
  action?: {
    label: string
    onClick: () => void
  }
}

interface ToastState {
  toasts: Toast[]
  add: (toast: Omit<Toast, 'id'>) => string
  remove: (id: string) => void
  clear: () => void
}

const state: ToastState = reactive({
  toasts: [],
  add(toast) {
    const id = `${Date.now()}-${Math.random().toString(36).slice(2, 9)}`
    state.toasts.push({ ...toast, id })
    if (toast.duration !== 0) {
      setTimeout(() => state.remove(id), toast.duration ?? 5000)
    }
    return id
  },
  remove(id) {
    const idx = state.toasts.findIndex(t => t.id === id)
    if (idx >= 0) state.toasts.splice(idx, 1)
  },
  clear() {
    state.toasts.length = 0
  }
})

// Vue plugin for global toast
export const ToastPlugin = {
  install(app: App) {
    app.provide('toast', state)
    app.config.globalProperties.$toast = state
  }
}

// Global toast instance for Toast component
let globalToastInstance: any = null

export function setToastInstance(instance: any) {
  globalToastInstance = instance
}

export function getToastInstance() {
  return globalToastInstance
}

// Composable for using toast in components
export function useToast() {
  const add = (type: Toast['type'], title: string, description?: string, options?: Partial<Toast>) => {
    return state.add({ type, title, description, ...options })
  }

  return {
    state,
    success: (title: string, description?: string, options?: Partial<Toast>) => add('success', title, description, options),
    error: (title: string, description?: string, options?: Partial<Toast>) => add('error', title, description, options),
    warning: (title: string, description?: string, options?: Partial<Toast>) => add('warning', title, description, options),
    info: (title: string, description?: string, options?: Partial<Toast>) => add('info', title, description, options),
    remove: state.remove,
    clear: state.clear
  }
}

// For non-component usage
export const toast = {
  success: (title: string, description?: string, options?: Partial<Toast>) => state.add({ type: 'success', title, description, ...options }),
  error: (title: string, description?: string, options?: Partial<Toast>) => state.add({ type: 'error', title, description, ...options }),
  warning: (title: string, description?: string, options?: Partial<Toast>) => state.add({ type: 'warning', title, description, ...options }),
  info: (title: string, description?: string, options?: Partial<Toast>) => state.add({ type: 'info', title, description, ...options }),
  remove: state.remove,
  clear: state.clear
}