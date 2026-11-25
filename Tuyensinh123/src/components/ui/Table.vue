<script setup lang="ts">
import { computed, ref } from 'vue'
import Skeleton from '@/components/ui/Skeleton.vue'
import { ArrowUpDownIcon, ArrowUpIcon, ArrowDownIcon, InboxIcon } from '@/components/ui/icons'

interface Column<T> {
  key: string
  header: string
  sortable?: boolean
  width?: string
  align?: 'left' | 'center' | 'right'
  render?: (row: T, index: number) => any
  class?: string
}

interface Props {
  columns: Column<any>[]
  data: any[]
  loading?: boolean
  striped?: boolean
  hoverable?: boolean
  bordered?: boolean
  compact?: boolean
  emptyText?: string
  rowKey?: string
  onRowClick?: (row: any, index: number) => void
}

const props = withDefaults(defineProps<Props>(), {
  columns: () => [],
  data: () => [],
  loading: false,
  striped: true,
  hoverable: true,
  bordered: false,
  compact: false,
  emptyText: 'No data available',
  rowKey: 'id',
  onRowClick: undefined
})

const emit = defineEmits<{
  sort: [key: string, direction: 'asc' | 'desc']
  rowClick: [row: any, index: number]
}>()

const sortState = ref<{ key: string; direction: 'asc' | 'desc' } | null>(null)

const handleSort = (column: Column<any>) => {
  if (!column.sortable) return

  if (sortState.value?.key === column.key) {
    sortState.value = {
      key: column.key,
      direction: sortState.value.direction === 'asc' ? 'desc' : 'asc'
    }
  } else {
    sortState.value = { key: column.key, direction: 'asc' }
  }
  emit('sort', sortState.value.key, sortState.value.direction)
}

const getSortIcon = (key: string) => {
  if (sortState.value?.key !== key) return 'ArrowUpDownIcon'
  return sortState.value.direction === 'asc' ? 'ArrowUpIcon' : 'ArrowDownIcon'
}

const handleRowClick = (row: any, index: number) => {
  if (props.onRowClick) {
    props.onRowClick(row, index)
    emit('rowClick', row, index)
  }
}

const containerClasses = computed(() => {
  let cls = 'table-container'
  if (props.loading) cls += ' table-container--loading'
  return cls
})

const tableClasses = computed(() => {
  let cls = 'table'
  if (props.compact) cls += ' table--compact'
  if (props.bordered) cls += ' table--bordered'
  return cls
})

const headerClasses = (column: Column<any>) => {
  let cls = 'table__header'
  if (column.sortable) cls += ' table__header--sortable'
  if (sortState.value?.key === column.key) cls += ' table__header--sorted'
  return cls
}

const headerContentClasses = (column: Column<any>) => {
  let cls = 'table__header-content'
  if (column.sortable) cls += ' table__header-content--sortable'
  return cls
}

const rowClasses = (index: number) => {
  let cls = 'table__row'
  if (props.striped && index % 2 === 1) cls += ' table__row--striped'
  if (props.hoverable) cls += ' table__row--hoverable'
  if (props.onRowClick) cls += ' table__row--clickable'
  return cls
}

const cellClasses = (column: Column<any>) => {
  let cls = 'table__cell'
  if (column.align) cls += ' table__cell--' + column.align
  if (column.class) cls += ' ' + column.class
  return cls
}

const getSortAriaSort = (key: string) => {
  if (sortState.value?.key !== key) return 'none'
  return sortState.value.direction === 'asc' ? 'ascending' : 'descending'
}
</script>

<template>
  <div :class="containerClasses">
    <div class="table__wrapper" role="region" aria-label="Data table" tabindex="0">
      <table :class="tableClasses">
        <thead class="table__head">
          <tr class="table__header-row">
            <template v-for="column in props.columns" :key="column.key">
              <th
                :class="headerClasses(column)"
                :style="{ width: column.width || '' }"
                :aria-sort="getSortAriaSort(column.key)"
                @click="handleSort(column)"
                scope="col"
              >
                <div :class="headerContentClasses(column)">
                  <span>{{ column.header }}</span>
                  <component
                    v-if="column.sortable"
                    :is="getSortIcon(column.key)"
                    class="table__sort-icon"
                    style="width: 14px; height: 14px;"
                    aria-hidden="true"
                  />
                </div>
              </th>
            </template>
          </tr>
        </thead>

        <tbody class="table__body">
          <template v-if="props.loading">
            <tr v-for="i in 5" :key="i" class="table__row table__row--skeleton">
              <td v-for="column in props.columns" :key="column.key" class="table__cell">
                <Skeleton variant="text" :lines="1" class="w-3/4" />
              </td>
            </tr>
          </template>

          <template v-else-if="props.data.length === 0">
            <tr class="table__row table__row--empty">
              <td :colspan="props.columns.length" class="table__cell table__cell--empty">
                <div class="table__empty">
                  <InboxIcon class="icon" style="width: 32px; height: 32px;" aria-hidden="true" />
                  <p>{{ props.emptyText }}</p>
                </div>
              </td>
            </tr>
          </template>

          <template v-else>
            <tr
              v-for="(row, index) in props.data"
              :key="row[props.rowKey] ?? index"
              :class="rowClasses(index)"
              @click="handleRowClick(row, index)"
              @keydown.enter="handleRowClick(row, index)"
              @keydown.space.prevent="handleRowClick(row, index)"
              :tabindex="props.onRowClick ? 0 : -1"
              role="row"
            >
              <td v-for="column in props.columns" :key="column.key" :class="cellClasses(column)">
                <slot :name="column.key" :row="row" :index="index">
                  <template v-if="column.render">
                    <component :is="column.render(row, index)" />
                  </template>
                  <span v-else>{{ row[column.key] }}</span>
                </slot>
              </td>
            </tr>
          </template>
        </tbody>
      </table>
    </div>

    <div v-if="props.loading" class="table__loading-overlay" aria-live="polite">
      <div class="table__loading-spinner">
        <Skeleton variant="circular" size="lg" />
        <span>Loading data...</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.table-container {
  position: relative;
  width: 100%;
  border-radius: var(--radius-xl);
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-primary);
  overflow: hidden;
}

.table__wrapper {
  overflow-x: auto;
  width: 100%;
}

.table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--text-sm);
}

.table--compact .table__header,
.table--compact .table__cell {
  padding: var(--space-2) var(--space-3);
}

.table__head {
  background: var(--color-bg-secondary);
  border-bottom: 1px solid var(--color-border-primary);
}

.table__header-row {
  height: 48px;
}

.table__header {
  padding: var(--space-3) var(--space-4);
  font-weight: var(--weight-semibold);
  color: var(--color-text-secondary);
  text-align: left;
  white-space: nowrap;
  vertical-align: middle;
  user-select: none;
}

.table__header-content {
  display: flex;
  align-items: center;
  gap: var(--space-1-5);
}

.table__header-content--sortable {
  cursor: pointer;
}

.table__header-content--sortable:hover {
  color: var(--color-text-primary);
}

.table__sort-icon {
  color: var(--color-text-tertiary);
  flex-shrink: 0;
  transition: transform var(--duration-fast), color var(--duration-fast);
}

.table__header--sorted .table__sort-icon {
  color: var(--color-brand-600);
}

.table__body {
  background: var(--color-bg-primary);
}

.table__row {
  border-bottom: 1px solid var(--color-border-primary);
  transition: background-color var(--duration-fast);
}

.table__row:last-child {
  border-bottom: none;
}

.table__row--striped {
  background: var(--color-bg-secondary);
}

.table__row--hoverable:hover {
  background: var(--color-brand-50);
}

.table__row--clickable {
  cursor: pointer;
}

.table__row--clickable:focus-visible {
  outline: none;
  box-shadow: inset 0 0 0 2px var(--color-brand-500);
}

.table__row--empty {
  height: 200px;
}

.table__cell {
  padding: var(--space-3) var(--space-4);
  color: var(--color-text-primary);
  vertical-align: middle;
  word-break: break-word;
}

.table__cell--center {
  text-align: center;
}

.table__cell--right {
  text-align: right;
}

.table__cell--empty {
  padding: var(--space-10) var(--space-4);
}

.table__empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--space-3);
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
}

.table__empty .icon {
  opacity: 0.4;
}

.table__row--skeleton {
  height: 48px;
}

.table__loading-overlay {
  position: absolute;
  inset: 0;
  background: var(--color-bg-primary);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 10;
}

.table__loading-spinner {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--space-3);
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
}

@media (max-width: 640px) {
  .table__header,
  .table__cell {
    padding: var(--space-2) var(--space-3);
  }
}
</style>