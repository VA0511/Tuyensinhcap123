<script setup lang="ts">
import { ref, computed, type Component } from 'vue'
import { AlertCircleIcon, XIcon } from '@/components/ui/icons'
import * as Icons from '@/components/ui/icons'

interface Props {
  modelValue: string
  type?: 'text' | 'email' | 'password' | 'number' | 'tel' | 'url' | 'search' | 'date'
  label?: string
  placeholder?: string
  error?: string
  hint?: string
  counter?: number
  maxlength?: number
  disabled?: boolean
  readonly?: boolean
  required?: boolean
  autocomplete?: string
  showPasswordToggle?: boolean
  name?: string
  id?: string
  inputmode?: 'none' | 'text' | 'tel' | 'url' | 'email' | 'numeric' | 'decimal' | 'search'
  ariaDescribedBy?: string
  icon?: keyof typeof Icons
  iconTrailing?: keyof typeof Icons
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: '',
  type: 'text',
  label: undefined,
  placeholder: undefined,
  error: undefined,
  hint: undefined,
  counter: undefined,
  maxlength: undefined,
  disabled: false,
  readonly: false,
  required: false,
  autocomplete: 'off',
  icon: undefined,
  iconTrailing: undefined,
  showPasswordToggle: false,
  name: undefined,
  id: undefined,
  inputmode: undefined,
  ariaDescribedBy: undefined
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  blur: [event: FocusEvent]
  focus: [event: FocusEvent]
  input: [event: Event]
  change: [event: Event]
  clear: []
  iconClick: [event: MouseEvent]
  iconTrailingClick: [event: MouseEvent]
}>()

const inputRef = ref<HTMLInputElement>()
const showPassword = ref(false)
const isFocused = ref(false)
const resolvedIcon = computed<Component | undefined>(() => props.icon ? Icons[props.icon] : undefined)
const resolvedIconTrailing = computed<Component | undefined>(() => props.iconTrailing ? Icons[props.iconTrailing] : undefined)
const passwordToggleIcon = computed(() => showPassword.value ? Icons.EyeOffIcon : Icons.EyeIcon)

const inputType = computed(() => {
  if (props.type === 'password' && props.showPasswordToggle) {
    return showPassword.value ? 'text' : 'password'
  }
  return props.type
})

const inputId = computed(() => props.id ?? 'input-' + Math.random().toString(36).slice(2, 9))

const describedByIds = computed(() => {
  const ids = []
  if (props.error) ids.push(inputId.value + '-error')
  if (props.hint) ids.push(inputId.value + '-hint')
  if (props.counter) ids.push(inputId.value + '-counter')
  if (props.ariaDescribedBy) ids.push(props.ariaDescribedBy)
  return ids.join(' ') || undefined
})

const charCount = computed(() => props.modelValue.length)

const hasError = computed(() => !!props.error)
const hasCounter = computed(() => props.counter !== undefined)

const wrapperClasses = computed(() => {
  let cls = 'input-wrapper'
  if (isFocused.value) cls += ' input-wrapper--focused'
  if (hasError.value) cls += ' input-wrapper--error'
  if (props.disabled) cls += ' input-wrapper--disabled'
  if (props.readonly) cls += ' input-wrapper--readonly'
  return cls
})

const containerClasses = computed(() => {
  let cls = 'input__container'
  if (isFocused.value) cls += ' input__container--focused'
  if (hasError.value) cls += ' input__container--error'
  if (props.disabled) cls += ' input__container--disabled'
  if (props.readonly) cls += ' input__container--readonly'
  if (props.icon) cls += ' input__container--with-icon'
  if (props.iconTrailing || props.showPasswordToggle || (hasError.value && !props.disabled)) {
    cls += ' input__container--with-icon-trailing'
  }
  return cls
})

const counterClasses = computed(() => {
  let cls = ''
  if (charCount.value >= (props.counter ?? 0) * 0.9) cls += ' input__counter--warning'
  if (charCount.value > (props.counter ?? 0)) cls += ' input__counter--error'
  return cls.trim()
})

const handleInput = (event: Event) => {
  const target = event.target as HTMLInputElement
  emit('update:modelValue', target.value)
  emit('input', event)
}

const handleBlur = (event: FocusEvent) => {
  isFocused.value = false
  emit('blur', event)
}

const handleFocus = (event: FocusEvent) => {
  isFocused.value = true
  emit('focus', event)
}

const handleChange = (event: Event) => {
  emit('change', event)
}

const clearInput = () => {
  emit('update:modelValue', '')
  emit('clear')
  inputRef.value?.focus()
}

const togglePassword = () => {
  showPassword.value = !showPassword.value
  inputRef.value?.focus()
}

const handleIconClick = (event: MouseEvent) => {
  emit('iconClick', event)
}

const handleIconTrailingClick = (event: MouseEvent) => {
  emit('iconTrailingClick', event)
}
</script>

<template>
  <div :class="wrapperClasses">
    <label v-if="props.label" :for="inputId" class="input__label">
      {{ props.label }}
      <span v-if="props.required" class="input__required" aria-hidden="true">*</span>
    </label>

    <div :class="containerClasses">
      <component
        v-if="resolvedIcon"
        :is="resolvedIcon"
        class="input__icon input__icon--leading"
        aria-hidden="true"
        @click="handleIconClick"
      />

      <input
        ref="inputRef"
        :id="inputId"
        :type="inputType"
        :value="props.modelValue"
        :placeholder="props.placeholder"
        :disabled="props.disabled"
        :readonly="props.readonly"
        :required="props.required"
        :autocomplete="props.autocomplete"
        :inputmode="props.inputmode"
        :aria-invalid="hasError"
        :aria-describedby="describedByIds"
        :aria-label="props.label"
        :name="props.name"
        :maxlength="props.maxlength"
        class="input__field"
        @input="handleInput"
        @blur="handleBlur"
        @focus="handleFocus"
        @change="handleChange"
      />

      <button
        v-if="props.showPasswordToggle"
        type="button"
        class="input__icon input__icon--trailing input__icon--button"
        @click="togglePassword"
        :aria-label="showPassword ? 'Hide password' : 'Show password'"
        :aria-pressed="showPassword"
      >
        <component :is="passwordToggleIcon" class="icon" aria-hidden="true" />
      </button>

      <component
        v-else-if="resolvedIconTrailing"
        :is="resolvedIconTrailing"
        class="input__icon input__icon--trailing"
        aria-hidden="true"
        @click="handleIconTrailingClick"
      />

      <button
        v-else-if="hasError && !props.disabled"
        type="button"
        class="input__icon input__icon--trailing input__icon--button input__clear"
        @click="clearInput"
        aria-label="Clear input"
      >
        <XIcon class="icon" aria-hidden="true" />
      </button>
    </div>

    <div v-if="props.error" :id="inputId + '-error'" class="input__message input__message--error" role="alert">
      <AlertCircleIcon class="icon" aria-hidden="true" />
      <span>{{ props.error }}</span>
    </div>

    <div v-else-if="props.hint" :id="inputId + '-hint'" class="input__message input__message--hint">
      {{ props.hint }}
    </div>

    <div v-if="hasCounter" :id="inputId + '-counter'" class="input__counter">
      <span :class="counterClasses">
        {{ charCount }}{{ props.counter ? ' / ' + props.counter : '' }}
      </span>
    </div>
  </div>
</template>

<style scoped>
/* Taste-aligned input using design tokens */
.input-wrapper {
  display: flex;
  flex-direction: column;
  gap: var(--s-1-5);
  width: 100%;
}

.input__label {
  font-size: 14px;
  line-height: 20px;
  font-weight: var(--weight-medium);
  color: var(--ink);
  display: flex;
  align-items: center;
  gap: var(--s-1);
}

.input__required {
  color: var(--color-error-500);
}

.input__container {
  position: relative;
  display: flex;
  align-items: center;
  background: var(--cx-panel);
  border: 1.5px solid var(--cx-line);
  border-radius: var(--r-lg);
  transition: all var(--duration-fast) var(--ease-out);
}

.input__container:hover:not(.input__container--disabled):not(.input__container--readonly) {
  border-color: var(--cx-line-2);
}

.input__container--focused {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px color-mix(in oklab, var(--accent) 25%, transparent);
}

.input__container--error {
  border-color: var(--color-border-error);
  box-shadow: 0 0 0 3px color-mix(in oklab, var(--color-error-500) 15%, transparent);
}

.input__container--disabled {
  background: var(--cx-soft);
  cursor: not-allowed;
  opacity: 0.6;
}

.input__container--readonly {
  background: var(--cx-soft);
}

.input__icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  color: var(--muted);
  flex-shrink: 0;
  pointer-events: none;
}

.input__icon .icon {
  width: 20px;
  height: 20px;
}

.input__icon--leading {
  border-right: 1px solid var(--cx-line);
  margin-right: var(--s-2);
}

.input__icon--trailing {
  border-left: 1px solid var(--cx-line);
  margin-left: var(--s-2);
}

.input__icon--button {
  background: transparent;
  border: none;
  cursor: pointer;
  padding: 0;
  pointer-events: auto;
  color: var(--muted);
  transition: color var(--duration-fast) var(--ease-out);
}

.input__icon--button:hover {
  color: var(--accent);
}

.input__icon--button:focus-visible {
  outline: none;
  color: var(--accent);
  background: color-mix(in oklab, var(--accent) 10%, var(--bg));
  border-radius: var(--r-md);
}

.input__clear {
  width: 32px;
  height: 32px;
  margin: var(--s-1);
  border-left: none;
  color: var(--muted);
}

.input__clear:hover {
  color: var(--color-error-500);
  background: color-mix(in oklab, var(--color-error-500) 10%, var(--bg));
}

.input__field {
  flex: 1;
  min-width: 0;
  padding: var(--s-3) var(--s-1);
  font-size: 14px;
  line-height: 20px;
  color: var(--ink);
  background: transparent;
  border: none;
  outline: none;
  width: 100%;
  font-family: var(--font-text);
}

.input__field::placeholder {
  color: var(--muted);
}

.input__field:disabled {
  cursor: not-allowed;
  opacity: 0.6;
}

.input__field:-webkit-autofill,
.input__field:-webkit-autofill:hover,
.input__field:-webkit-autofill:focus {
  -webkit-box-shadow: 0 0 0 1000px var(--cx-panel) inset !important;
  box-shadow: 0 0 0 1000px var(--cx-panel) inset !important;
}

.input__message {
  display: flex;
  align-items: center;
  gap: var(--s-1-5);
  font-size: var(--t-small);
  padding: 0 var(--s-1);
}

.input__message .icon {
  width: 16px;
  height: 16px;
  flex-shrink: 0;
}

.input__message--error {
  color: var(--color-error-600);
}

.input__message--error .icon {
  color: var(--color-error-500);
}

.input__message--hint {
  color: var(--muted);
}

.input__counter {
  display: flex;
  justify-content: flex-end;
  font-size: var(--t-label);
  color: var(--muted);
  padding: 0 var(--s-1);
  font-family: var(--font-mono);
  font-variant-numeric: tabular-nums;
}

.input__counter--warning {
  color: var(--color-warning-600);
}

.input__counter--error {
  color: var(--color-error-600);
  font-weight: var(--weight-semibold);
}

/* Reduced motion */
@media (prefers-reduced-motion: reduce) {
  .input__container,
  .input__icon--button,
  .input__clear {
    transition: none !important;
  }
}

/* Forced colors mode */
@media (forced-colors: active) {
  .input__container {
    border-color: ButtonText;
    background: Canvas;
  }
  .input__container--focused {
    box-shadow: 0 0 0 3px Highlight;
  }
  .input__field {
    color: CanvasText;
  }
  .input__field::placeholder {
    color: GrayText;
  }
  .input__icon {
    color: GrayText;
  }
  .input__icon--button:hover,
  .input__icon--button:focus-visible {
    color: Highlight;
  }
}

/* Responsive */
@media (max-width: 480px) {
  .input__icon { width: 36px; height: 36px; }
  .input__field { padding: var(--s-2-5) var(--s-1); }
}
</style>