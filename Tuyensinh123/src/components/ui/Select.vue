<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, nextTick } from 'vue'
import Button from '@/components/ui/Button.vue'
import { XIcon, ChevronDownIcon, SearchIcon, SearchOffIcon, CheckIcon, AlertCircleIcon } from '@/components/ui/icons'

interface Option {
  value: string | number
  label: string
  disabled?: boolean
  group?: string
}

interface Props {
  modelValue: string | number | null
  options: Option[]
  placeholder?: string
  label?: string
  error?: string
  hint?: string
  disabled?: boolean
  searchable?: boolean
  clearable?: boolean
  multiple?: boolean
  required?: boolean
  name?: string
  id?: string
  ariaDescribedBy?: string
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: null,
  options: () => [],
  placeholder: 'Select an option',
  label: undefined,
  error: undefined,
  hint: undefined,
  disabled: false,
  searchable: false,
  clearable: false,
  multiple: false,
  required: false,
  name: undefined,
  id: undefined,
  ariaDescribedBy: undefined
})

const emit = defineEmits<{
  'update:modelValue': [value: string | number | null]
  change: [value: string | number | null]
  focus: [event: FocusEvent]
  blur: [event: FocusEvent]
  search: [query: string]
}>()

const selectRef = ref<HTMLDivElement>()
const inputRef = ref<HTMLInputElement>()
const isOpen = ref(false)
const isFocused = ref(false)
const searchQuery = ref('')
const highlightedIndex = ref(-1)
const inputId = computed(() => props.id ?? `select-${Math.random().toString(36).slice(2, 9)}`)

const filteredOptions = computed(() => {
  if (!props.searchable || !searchQuery.value) return props.options
  const query = searchQuery.value.toLowerCase()
  return props.options.filter(opt =>
    opt.label.toLowerCase().includes(query) && !opt.disabled
  )
})

const groupedOptions = computed(() => {
  const grouped = new Map<string, Option[]>()
  const ungrouped: Option[] = []

  filteredOptions.value.forEach(opt => {
    if (opt.group) {
      const options = grouped.get(opt.group)
      if (options) {
        options.push(opt)
      } else {
        grouped.set(opt.group, [opt])
      }
    } else {
      ungrouped.push(opt)
    }
  })

  const groups = Array.from(grouped, ([name, options]) => ({ name, options }))
  return { groups, ungrouped }
})

const selectedOption = computed(() => {
  return props.options.find(opt => opt.value === props.modelValue)
})

const displayValue = computed(() => {
  if (props.modelValue === null || props.modelValue === '') return ''
  return selectedOption.value?.label ?? ''
})

const describedByIds = computed(() => {
  const ids = []
  if (props.error) ids.push(`${inputId.value}-error`)
  if (props.hint) ids.push(`${inputId.value}-hint`)
  if (props.ariaDescribedBy) ids.push(props.ariaDescribedBy)
  return ids.join(' ') || undefined
})

const wrapperClasses = computed(() => {
  let cls = 'select-wrapper'
  if (isFocused.value) cls += ' select-wrapper--focused'
  if (isOpen.value) cls += ' select-wrapper--open'
  if (props.error) cls += ' select-wrapper--error'
  if (props.disabled) cls += ' select-wrapper--disabled'
  if (props.modelValue !== null && props.modelValue !== '') cls += ' select-wrapper--has-value'
  return cls
})

const triggerClasses = computed(() => {
  let cls = 'select__trigger'
  if (props.searchable) cls += ' select__trigger--searchable'
  return cls
})

const valueClasses = computed(() => {
  let cls = 'select__value'
  if (!displayValue.value) cls += ' select__value--placeholder'
  return cls
})

const iconClasses = computed(() => {
  let cls = 'select__icon'
  if (isOpen.value) cls += ' select__icon--rotated'
  return cls
})

const handleClick = () => {
  if (props.disabled) return
  isOpen.value = !isOpen.value
  if (isOpen.value) {
    highlightedIndex.value = -1
    nextTick(() => inputRef.value?.focus())
  }
}

const handleInputFocus = (event: FocusEvent) => {
  isFocused.value = true
  emit('focus', event)
}

const handleInputBlur = (event: FocusEvent) => {
  isFocused.value = false
  emit('blur', event)
}

const handleKeydown = (event: KeyboardEvent) => {
  const options = filteredOptions.value
  if (!isOpen.value) {
    if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(event.key)) {
      event.preventDefault()
      isOpen.value = true
      highlightedIndex.value = -1
    }
    return
  }

  switch (event.key) {
    case 'ArrowDown':
      event.preventDefault()
      highlightedIndex.value = Math.min(highlightedIndex.value + 1, options.length - 1)
      break
    case 'ArrowUp':
      event.preventDefault()
      highlightedIndex.value = Math.max(highlightedIndex.value - 1, -1)
      break
    case 'Enter':
      event.preventDefault()
      if (highlightedIndex.value >= 0) {
        const selected = options[highlightedIndex.value]
        if (selected) selectOption(selected)
      }
      break
    case 'Escape':
      event.preventDefault()
      isOpen.value = false
      break
    case 'Tab':
      isOpen.value = false
      break
    case 'Backspace':
      if (props.clearable && !searchQuery.value && props.modelValue !== null) {
        clearSelection()
      }
      break
  }
}

const handleSearch = (event: Event) => {
  const target = event.target as HTMLInputElement
  searchQuery.value = target.value
  emit('search', target.value)
  highlightedIndex.value = -1
}

const selectOption = (option: Option) => {
  if (option.disabled) return
  emit('update:modelValue', option.value)
  emit('change', option.value)
  if (!props.multiple) {
    isOpen.value = false
    searchQuery.value = ''
  }
}

const clearSelection = () => {
  emit('update:modelValue', null)
  emit('change', null)
  searchQuery.value = ''
  inputRef.value?.focus()
}

const handleClickOutside = (event: MouseEvent) => {
  if (selectRef.value && !selectRef.value.contains(event.target as Node)) {
    isOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('mousedown', handleClickOutside)
})

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', handleClickOutside)
})

function getOptionIndex(option: Option): number {
  const allOptions = filteredOptions.value
  return allOptions.findIndex(o => o.value === option.value)
}

const getOptionClasses = (option: Option, index: number) => {
  let cls = 'select__option'
  if (highlightedIndex.value === index) cls += ' select__option--highlighted'
  if (option.value === props.modelValue) cls += ' select__option--selected'
  if (option.disabled) cls += ' select__option--disabled'
  return cls
}

const getGroupOptionClasses = (option: Option, index: number) => {
  let cls = 'select__option'
  if (highlightedIndex.value === index) cls += ' select__option--highlighted'
  if (option.value === props.modelValue) cls += ' select__option--selected'
  if (option.disabled) cls += ' select__option--disabled'
  return cls
}

const ariaControls = computed(() => {
  return isOpen.value ? `${inputId.value}-listbox` : undefined
})

const ariaHaspopup = 'listbox'
</script>

<template>
  <div ref="selectRef" :class="wrapperClasses">
    <label v-if="props.label" :for="inputId" class="select__label">
      {{ props.label }}
      <span v-if="props.required" class="select__required" aria-hidden="true">*</span>
    </label>

    <div
      :class="triggerClasses"
      @click="handleClick"
      @keydown="handleKeydown"
      :tabindex="props.disabled ? -1 : 0"
      :aria-expanded="isOpen"
      :aria-haspopup="ariaHaspopup"
      :aria-controls="ariaControls"
      :aria-invalid="!!props.error"
      :aria-required="props.required || undefined"
      :aria-describedby="describedByIds"
      :aria-label="props.label"
    >
      <div :class="valueClasses">
        {{ displayValue || props.placeholder }}
      </div>

      <div v-if="props.clearable && props.modelValue !== null && props.modelValue !== '' && !props.disabled"
        class="select__clear"
        @click.stop="clearSelection"
        aria-label="Clear selection"
      >
        <XIcon class="icon" style="width: 16px; height: 16px;" aria-hidden="true" />
      </div>

      <ChevronDownIcon :class="iconClasses" style="width: 20px; height: 20px;" aria-hidden="true" />
    </div>

    <transition name="select-dropdown">
      <div
        v-if="isOpen"
        class="select__dropdown"
        :id="`${inputId}-listbox`"
        role="listbox"
        aria-label="Options"
      >
        <div v-if="props.searchable" class="select__search">
          <SearchIcon class="icon" style="width: 18px; height: 18px;" aria-hidden="true" />
          <input
            ref="inputRef"
            type="text"
            class="select__search-input"
            placeholder="Search..."
            :value="searchQuery"
            @input="handleSearch"
            @focus="handleInputFocus"
            @blur="handleInputBlur"
            @keydown="handleKeydown"
            aria-autocomplete="list"
            :aria-controls="`${inputId}-listbox`"
          />
        </div>

        <div class="select__options" role="presentation">
          <div v-if="groupedOptions.ungrouped.length" class="select__group" role="group">
            <template v-for="option in groupedOptions.ungrouped" :key="option.value">
              <div
                :class="getOptionClasses(option, getOptionIndex(option))"
                role="option"
                :aria-selected="option.value === props.modelValue"
                :aria-disabled="option.disabled"
                @click="selectOption(option)"
                @mouseenter="highlightedIndex = getOptionIndex(option)"
              >
                <span class="select__option-label">{{ option.label }}</span>
                <CheckIcon v-if="option.value === props.modelValue" class="select__check" style="width: 16px; height: 16px;" aria-hidden="true" />
              </div>
            </template>
          </div>

          <template v-for="group in groupedOptions.groups" :key="group.name">
            <div class="select__group-label" role="presentation">{{ group.name }}</div>
            <div class="select__group" role="group" :aria-label="group.name">
              <template v-for="option in group.options" :key="option.value">
                <div
                  :class="getGroupOptionClasses(option, getOptionIndex(option))"
                  role="option"
                  :aria-selected="option.value === props.modelValue"
                  :aria-disabled="option.disabled"
                  @click="selectOption(option)"
                  @mouseenter="highlightedIndex = getOptionIndex(option)"
                >
                  <span class="select__option-label">{{ option.label }}</span>
                  <CheckIcon v-if="option.value === props.modelValue" class="select__check" style="width: 16px; height: 16px;" aria-hidden="true" />
                </div>
              </template>
            </div>
          </template>
        </div>

        <div v-if="filteredOptions.length === 0" class="select__empty">
          <SearchOffIcon class="icon" style="width: 20px; height: 20px;" aria-hidden="true" />
          <span>No options found</span>
        </div>
      </div>
    </transition>

    <div v-if="props.error" :id="`${inputId}-error`" class="select__message select__message--error" role="alert">
      <AlertCircleIcon class="icon" style="width: 16px; height: 16px;" aria-hidden="true" />
      <span>{{ props.error }}</span>
    </div>

    <div v-else-if="props.hint" :id="`${inputId}-hint`" class="select__message select__message--hint">
      {{ props.hint }}
    </div>
  </div>
</template>

<style scoped>
.select-wrapper {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: var(--space-1-5);
  width: 100%;
}

.select__label {
  font-size: var(--text-sm);
  font-weight: var(--weight-medium);
  color: var(--color-text-primary);
  display: flex;
  align-items: center;
  gap: var(--space-1);
}

.select__required {
  color: var(--color-error-500);
}

.select__trigger {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-3) var(--space-4);
  background: var(--color-bg-secondary);
  border: 1.5px solid var(--color-border-primary);
  border-radius: var(--radius-lg);
  font-size: var(--text-base);
  color: var(--color-text-primary);
  cursor: pointer;
  transition: all var(--duration-fast);
  min-height: 48px;
}

.select__trigger:hover:not(.select__trigger--disabled) {
  border-color: var(--color-border-secondary);
}

.select__trigger:focus-visible {
  outline: none;
  border-color: var(--color-border-focus);
  box-shadow: 0 0 0 3px var(--color-brand-200);
}

.select__trigger--error {
  border-color: var(--color-border-error);
}

.select__trigger--error:focus-visible {
  box-shadow: 0 0 0 3px var(--color-error-200);
}

.select__trigger--disabled {
  background: var(--color-neutral-100);
  cursor: not-allowed;
  opacity: 0.6;
}

.select__value {
  flex: 1;
  text-align: left;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  padding-right: var(--space-3);
}

.select__value--placeholder {
  color: var(--color-text-tertiary);
}

.select__clear {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: var(--radius-md);
  color: var(--color-text-tertiary);
  transition: all var(--duration-fast);
}

.select__clear:hover {
  background: var(--color-neutral-100);
  color: var(--color-error-500);
}

.select__icon {
  flex-shrink: 0;
  color: var(--color-text-tertiary);
  transition: transform var(--duration-fast);
}

.select__icon--rotated {
  transform: rotate(180deg);
}

.select__dropdown {
  position: absolute;
  top: calc(100% + var(--space-1-5));
  left: 0;
  right: 0;
  z-index: var(--z-dropdown);
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-xl);
  overflow: hidden;
  max-height: 320px;
  animation: select-dropdown-enter 150ms ease-out;
}

@keyframes select-dropdown-enter {
  from {
    opacity: 0;
    transform: translateY(-8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.select__search {
  position: sticky;
  top: 0;
  padding: var(--space-3);
  background: var(--color-bg-primary);
  border-bottom: 1px solid var(--color-border-primary);
  z-index: 1;
}

.select__search .icon {
  position: absolute;
  left: var(--space-10);
  top: 50%;
  transform: translateY(-50%);
  color: var(--color-text-tertiary);
  pointer-events: none;
}

.select__search-input {
  width: 100%;
  padding: var(--space-2-5) var(--space-3) var(--space-2-5) var(--space-10);
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  background: var(--color-bg-secondary);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-md);
  outline: none;
  transition: all var(--duration-fast);
}

.select__search-input:focus {
  border-color: var(--color-border-focus);
  box-shadow: 0 0 0 3px var(--color-brand-200);
}

.select__options {
  max-height: 240px;
  overflow-y: auto;
  padding: var(--space-1-5);
}

.select__group-label {
  padding: var(--space-2) var(--space-3);
  font-size: var(--text-xs);
  font-weight: var(--weight-semibold);
  color: var(--color-text-tertiary);
  text-transform: uppercase;
  letter-spacing: 0.05em;
  background: var(--color-bg-secondary);
  margin: calc(var(--space-1-5) * -1) calc(var(--space-1-5) * -1) var(--space-1-5);
  border-bottom: 1px solid var(--color-border-primary);
}

.select__group:first-child .select__group-label {
  margin-top: calc(var(--space-1-5) * -1);
}

.select__option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-2-5) var(--space-3);
  font-size: var(--text-sm);
  color: var(--color-text-primary);
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: all var(--duration-fast);
  gap: var(--space-2);
}

.select__option:hover:not(.select__option--disabled) {
  background: var(--color-brand-50);
  color: var(--color-brand-700);
}

.select__option--highlighted {
  background: var(--color-brand-50);
  color: var(--color-brand-700);
}

.select__option--selected {
  background: var(--color-brand-100);
  color: var(--color-brand-700);
  font-weight: var(--weight-medium);
}

.select__option--selected:hover {
  background: var(--color-brand-200);
}

.select__option--disabled {
  color: var(--color-text-tertiary);
  cursor: not-allowed;
}

.select__option-label {
  flex: 1;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.select__check {
  flex-shrink: 0;
  color: var(--color-brand-600);
}

.select__empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: var(--space-8) var(--space-4);
  color: var(--color-text-tertiary);
  font-size: var(--text-sm);
  gap: var(--space-2);
}

.select__empty .icon {
  opacity: 0.5;
}

.select__message {
  display: flex;
  align-items: center;
  gap: var(--space-1-5);
  font-size: var(--text-sm);
  padding: 0 var(--space-1);
}

.select__message .icon {
  flex-shrink: 0;
}

.select__message--error {
  color: var(--color-error-600);
}

.select__message--error .icon {
  color: var(--color-error-500);
}

.select__message--hint {
  color: var(--color-text-tertiary);
}

@media (max-width: 480px) {
  .select__trigger { padding: var(--space-2-5) var(--space-3); }
  .select__search { padding: var(--space-2-5); }
}
</style>