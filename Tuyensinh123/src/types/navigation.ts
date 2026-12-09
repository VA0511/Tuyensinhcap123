// Navigation Types
import type { Component } from 'vue'

export interface NavItem {
  id: string
  label: string
  to?: string
  icon?: string | Component
  badge?: { label: string; variant: 'default' | 'success' | 'warning' | 'error' | 'info' | 'brand' }
  children?: NavItem[]
  disabled?: boolean
  expanded?: boolean
  exactActiveClass?: string
  active?: boolean
  // Shown only when the signed-in user holds this permission.
  permission?: string
}

export interface NavGroup {
  label: string
  items: NavItem[]
}

// Icon components (SVG components)
export type IconComponent = {
  name: string
  component: Component
}

// Common icons as string references (for dynamic imports)
export const Icons = {
  HomeIcon: 'HomeIcon',
  DocumentPlusIcon: 'DocumentPlusIcon',
  UserCircleIcon: 'UserCircleIcon',
  MagnifyingGlassIcon: 'MagnifyingGlassIcon',
  DocumentListIcon: 'DocumentListIcon',
  ChartBarIcon: 'ChartBarIcon',
  AcademicCapIcon: 'AcademicCapIcon',
  BuildingOfficeIcon: 'BuildingOfficeIcon',
  ClipboardDocumentListIcon: 'ClipboardDocumentListIcon',
  MapIcon: 'MapIcon',
  CogIcon: 'CogIcon',
  BellIcon: 'BellIcon',
  HelpIcon: 'HelpIcon',
  EnvelopeIcon: 'EnvelopeIcon'
} as const

export type IconName = keyof typeof Icons