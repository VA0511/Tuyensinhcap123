<script setup lang="ts">
import { computed } from 'vue'
import { CheckIcon, AlertCircleIcon } from '@/components/ui/icons'

interface Step {
  id: string
  label: string
  description?: string
  icon?: string
  disabled?: boolean
  completed?: boolean
  error?: boolean
}

interface Props {
  steps: Step[]
  currentStep: string
  orientation?: 'horizontal' | 'vertical'
  clickable?: boolean
  showNumbers?: boolean
  class?: string
}

const props = withDefaults(defineProps<Props>(), {
  steps: () => [],
  currentStep: '',
  orientation: 'horizontal',
  clickable: false,
  showNumbers: true,
  class: ''
})

const emit = defineEmits<{
  stepClick: [stepId: string, index: number]
}>()

const currentIndex = computed(() => {
  return props.steps.findIndex(step => step.id === props.currentStep)
})

const isCompleted = (index: number) => {
  return index < (currentIndex.value === -1 ? props.steps.length : currentIndex.value)
}

const isActive = (index: number) => {
  return index === currentIndex.value
}

const isFuture = (index: number) => {
  return index > (currentIndex.value === -1 ? props.steps.length - 1 : currentIndex.value)
}

const hasError = (index: number) => {
  return props.steps[index]?.error === true
}

const handleStepClick = (stepId: string, index: number) => {
  if (props.clickable && !props.steps[index].disabled) {
    emit('stepClick', stepId, index)
  }
}

const connectorClasses = computed(() => (index: number) => {
  if (index >= props.steps.length - 1) return ''
  const nextStep = props.steps[index + 1]
  const completed = isCompleted(index)
  const nextCompleted = isCompleted(index + 1)
  const nextError = nextStep?.error

  if (nextError) return 'stepper__connector--error'
  if (completed && nextCompleted) return 'stepper__connector--completed'
  if (completed) return 'stepper__connector--active'
  return ''
})

const rootClasses = computed(() => {
  const classes = ['stepper']
  if (props.orientation === 'vertical') {
    classes.push('stepper--vertical')
  } else {
    classes.push('stepper--horizontal')
  }
  if (props.class) classes.push(props.class)
  return classes.join(' ')
})

const isHorizontal = computed(() => props.orientation === 'horizontal')

const stepClasses = (index: number) => {
  const step = props.steps[index]
  let cls = 'stepper__step'
  if (isCompleted(index)) cls += ' stepper__step--completed'
  if (isActive(index)) cls += ' stepper__step--active'
  if (isFuture(index)) cls += ' stepper__step--future'
  if (step.disabled) cls += ' stepper__step--disabled'
  if (hasError(index)) cls += ' stepper__step--error'
  if (props.clickable && !step.disabled) cls += ' stepper__step--clickable'
  return cls
}

const verticalStepClasses = (index: number) => {
  const step = props.steps[index]
  let cls = 'stepper__step stepper__step--vertical'
  if (isCompleted(index)) cls += ' stepper__step--completed'
  if (isActive(index)) cls += ' stepper__step--active'
  if (isFuture(index)) cls += ' stepper__step--future'
  if (step.disabled) cls += ' stepper__step--disabled'
  if (hasError(index)) cls += ' stepper__step--error'
  if (props.clickable && !step.disabled) cls += ' stepper__step--clickable'
  return cls
}

const horizontalConnectorClasses = (index: number) => {
  if (index >= props.steps.length - 1) return 'stepper__connector'
  const nextStep = props.steps[index + 1]
  const completed = isCompleted(index)
  const nextCompleted = isCompleted(index + 1)
  const nextError = nextStep?.error

  let cls = 'stepper__connector'
  if (nextError) cls += ' stepper__connector--error'
  else if (completed && nextCompleted) cls += ' stepper__connector--completed'
  else if (completed) cls += ' stepper__connector--active'
  return cls
}

const verticalConnectorClasses = (index: number) => {
  if (index >= props.steps.length - 1) return ''
  let cls = 'stepper__connector-vertical'
  if (isCompleted(index)) cls += ' stepper__connector-vertical--completed'
  else if (isActive(index)) cls += ' stepper__connector-vertical--active'
  else if (hasError(index)) cls += ' stepper__connector-vertical--error'
  return cls
}

const indicatorClasses = (index: number) => {
  let cls = 'stepper__indicator'
  if (isCompleted(index)) cls += ' stepper__indicator--completed'
  if (isActive(index)) cls += ' stepper__indicator--active'
  if (hasError(index)) cls += ' stepper__indicator--error'
  return cls
}

const verticalIndicatorClasses = (index: number) => {
  let cls = 'stepper__indicator stepper__indicator--vertical'
  if (isCompleted(index)) cls += ' stepper__indicator--completed'
  if (isActive(index)) cls += ' stepper__indicator--active'
  if (hasError(index)) cls += ' stepper__indicator--error'
  return cls
}

const labelClasses = (index: number) => {
  let cls = 'stepper__label'
  if (isActive(index)) cls += ' stepper__label--active'
  if (isCompleted(index)) cls += ' stepper__label--completed'
  if (hasError(index)) cls += ' stepper__label--error'
  return cls
}
</script>

<template>
  <div :class="rootClasses" role="navigation" aria-label="Progress steps">
    <template v-if="isHorizontal">
      <div class="stepper__horizontal-container">
        <div class="stepper__connectors" aria-hidden="true">
          <template v-for="(step, index) in props.steps" :key="step.id">
            <div
              v-if="index < props.steps.length - 1"
              :class="horizontalConnectorClasses(index)"
            />
          </template>
        </div>

        <ol class="stepper__steps" role="list">
          <li
            v-for="(step, index) in props.steps"
            :key="step.id"
            :class="stepClasses(index)"
            @click="handleStepClick(step.id, index)"
            @keydown.enter="handleStepClick(step.id, index)"
            @keydown.space.prevent="handleStepClick(step.id, index)"
            :tabindex="props.clickable && !step.disabled ? 0 : -1"
            role="listitem"
            :aria-current="isActive(index) ? 'step' : undefined"
            :aria-disabled="step.disabled"
          >
            <div class="stepper__step-content">
              <div :class="indicatorClasses(index)">
                <component
                  v-if="isCompleted(index) && !hasError(index) && step.icon"
                  :is="step.icon"
                  class="stepper__icon"
                  style="width: 16px; height: 16px;"
                  aria-hidden="true"
                />
                <CheckIcon v-else-if="isCompleted(index) && !hasError(index)" class="stepper__icon" style="width: 16px; height: 16px;" aria-hidden="true" />
                <component
                  v-else-if="hasError(index)"
                  :is="step.icon || 'AlertCircleIcon'"
                  class="stepper__icon"
                  style="width: 16px; height: 16px;"
                  aria-hidden="true"
                />
                <span v-else-if="props.showNumbers" class="stepper__number">{{ index + 1 }}</span>
              </div>

              <div class="stepper__labels">
                <span :class="labelClasses(index)">
                  {{ step.label }}
                </span>
                <span v-if="step.description" class="stepper__description">{{ step.description }}</span>
              </div>
            </div>
          </li>
        </ol>
      </div>
    </template>

    <template v-else>
      <ol class="stepper__steps stepper__steps--vertical" role="list">
        <li
          v-for="(step, index) in props.steps"
          :key="step.id"
          :class="verticalStepClasses(index)"
          @click="handleStepClick(step.id, index)"
          @keydown.enter="handleStepClick(step.id, index)"
          @keydown.space.prevent="handleStepClick(step.id, index)"
          :tabindex="props.clickable && !step.disabled ? 0 : -1"
          role="listitem"
          :aria-current="isActive(index) ? 'step' : undefined"
          :aria-disabled="step.disabled"
        >
          <div class="stepper__vertical-content">
            <div class="stepper__vertical-indicator">
              <div
                v-if="index < props.steps.length - 1"
                :class="verticalConnectorClasses(index)"
                aria-hidden="true"
              />

              <div :class="verticalIndicatorClasses(index)">
                <component
                  v-if="isCompleted(index) && !hasError(index) && step.icon"
                  :is="step.icon"
                  class="stepper__icon"
                  style="width: 16px; height: 16px;"
                  aria-hidden="true"
                />
                <CheckIcon v-else-if="isCompleted(index) && !hasError(index)" class="stepper__icon" style="width: 16px; height: 16px;" aria-hidden="true" />
                <component
                  v-else-if="hasError(index)"
                  :is="step.icon || 'AlertCircleIcon'"
                  class="stepper__icon"
                  style="width: 16px; height: 16px;"
                  aria-hidden="true"
                />
                <span v-else-if="props.showNumbers" class="stepper__number">{{ index + 1 }}</span>
              </div>
            </div>

            <div class="stepper__labels">
              <span :class="labelClasses(index)">
                {{ step.label }}
              </span>
              <span v-if="step.description" class="stepper__description">{{ step.description }}</span>
            </div>
          </div>
        </li>
      </ol>
    </template>
  </div>
</template>

<style scoped>
/* Horizontal Stepper */
.stepper--horizontal {
  width: 100%;
}

.stepper__horizontal-container {
  display: flex;
  flex-direction: column;
}

.stepper__connectors {
  display: flex;
  height: 24px;
  margin-bottom: var(--space-3);
  position: relative;
  z-index: 0;
}

.stepper__connector {
  flex: 1;
  height: 2px;
  background: var(--color-border-primary);
  border-radius: var(--radius-full);
  transition: all var(--duration-normal);
  position: relative;
  top: 11px;
}

.stepper__connector--completed {
  background: var(--color-success-500);
}

.stepper__connector--active {
  background: var(--color-brand-500);
}

.stepper__connector--error {
  background: var(--color-error-500);
}

.stepper__steps {
  display: flex;
  justify-content: space-between;
  list-style: none;
  padding: 0;
  margin: 0;
  position: relative;
  z-index: 1;
}

.stepper__step {
  flex: 1;
  display: flex;
  justify-content: center;
  position: relative;
}

.stepper__step-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--space-2);
  max-width: 100%;
}

.stepper__indicator {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: var(--radius-full);
  background: var(--color-bg-secondary);
  border: 2px solid var(--color-border-primary);
  color: var(--color-text-tertiary);
  font-weight: var(--weight-semibold);
  font-size: var(--text-sm);
  transition: all var(--duration-normal);
  z-index: 1;
  position: relative;
}

.stepper__indicator--completed {
  background: var(--color-success-500);
  border-color: var(--color-success-500);
  color: white;
}

.stepper__indicator--active {
  background: var(--color-brand-600);
  border-color: var(--color-brand-600);
  color: white;
  box-shadow: 0 0 0 4px var(--color-brand-100);
}

.stepper__indicator--error {
  background: var(--color-error-500);
  border-color: var(--color-error-500);
  color: white.
}

.stepper__indicator--vertical {
  flex-shrink: 0;
}

.stepper__icon {
  display: flex;
  align-items: center;
  justify-content: center;
}

.stepper__number {
  line-height: 1;
}

.stepper__labels {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  min-width: 0;
}

.stepper__label {
  font-size: var(--text-sm);
  font-weight: var(--weight-medium);
  color: var(--color-text-tertiary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  transition: all var(--duration-fast).
}

.stepper__label--active {
  color: var(--color-brand-600);
  font-weight: var(--weight-semibold);
}

.stepper__label--completed {
  color: var(--color-success-600);
}

.stepper__label--error {
  color: var(--color-error-600);
}

.stepper__description {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 120px;
}

/* Vertical Stepper */
.stepper--vertical {
  width: 100%;
}

.stepper__steps--vertical {
  list-style: none;
  padding: 0;
  margin: 0;
}

.stepper__step--vertical {
  display: flex;
  padding-bottom: var(--space-6);
  position: relative;
}

.stepper__step--vertical:last-child {
  padding-bottom: 0;
}

.stepper__vertical-content {
  display: flex;
  gap: var(--space-4);
  width: 100%;
}

.stepper__vertical-indicator {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.stepper__connector-vertical {
  width: 2px;
  flex: 1;
  background: var(--color-border-primary);
  border-radius: var(--radius-full);
  transition: all var(--duration-normal);
  margin-top: var(--space-2);
}

.stepper__connector-vertical--completed {
  background: var(--color-success-500);
}

.stepper__connector-vertical--active {
  background: var(--color-brand-500);
}

.stepper__connector-vertical--error {
  background: var(--color-error-500);
}

.stepper__step--clickable .stepper__label {
  cursor: pointer;
}

.stepper__step--clickable .stepper__label:hover {
  color: var(--color-brand-600);
}

.stepper__step--disabled .stepper__indicator {
  opacity: 0.5;
  cursor: not-allowed;
}

.stepper__step--disabled .stepper__label {
  opacity: 0.5;
  cursor: not-allowed;
}

@media (max-width: 640px) {
  .stepper__indicator {
    width: 32px;
    height: 32px;
    font-size: var(--text-xs);
  }

  .stepper__label {
    font-size: var(--text-xs);
  }

  .stepper__description {
    display: none;
  }

  .stepper__connector {
    top: 7px;
  }
}
</style>