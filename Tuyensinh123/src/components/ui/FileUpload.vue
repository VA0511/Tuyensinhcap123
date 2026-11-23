<script setup lang="ts">
import { ref, computed } from 'vue'
import { UploadIcon, XIcon, CheckCircleIcon, FileTextIcon, ImageIcon, AlertCircleIcon, DownloadIcon } from '@/components/ui/icons'

interface FileItem {
  id: string
  file: File
  name: string
  type: string
  size: number
  status: 'pending' | 'uploading' | 'done' | 'error'
  progress: number
  error?: string
  preview?: string
}

interface Props {
  modelValue: File[]
  label?: string
  hint?: string
  error?: string
  accept?: string
  multiple?: boolean
  maxFiles?: number
  maxSize?: number
  disabled?: boolean
  id?: string
  ariaDescribedBy?: string
}

const props = withDefaults(defineProps<Props>(), {
  modelValue: () => [],
  label: undefined,
  hint: undefined,
  error: undefined,
  accept: '*/*',
  multiple: true,
  maxFiles: 10,
  maxSize: 10485760, // 10MB
  disabled: false,
  id: undefined,
  ariaDescribedBy: undefined
})

const emit = defineEmits<{
  'update:modelValue': [files: File[]]
  change: [files: File[]]
  fileSelect: [files: File[]]
  fileRemove: [file: FileItem]
  fileError: [file: FileItem, error: string]
}>()

const inputRef = ref<HTMLInputElement>()
const isDragOver = ref(false)
const files = ref<FileItem[]>([])

const inputId = computed(() => props.id ?? `file-upload-${Math.random().toString(36).slice(2, 9)}`)

const describedByIds = computed(() => {
  const ids = []
  if (props.error) ids.push(`${inputId.value}-error`)
  if (props.hint) ids.push(`${inputId.value}-hint`)
  if (props.ariaDescribedBy) ids.push(props.ariaDescribedBy)
  return ids.join(' ') || undefined
})

const formatFileSize = (bytes: number) => {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

const getFileIcon = (type: string) => {
  if (type.includes('pdf')) return 'FileTextIcon'
  if (type.includes('image')) return 'ImageIcon'
  return 'FileTextIcon'
}

const getStatusIcon = (status: string) => {
  const icons = { pending: 'UploadIcon', uploading: 'UploadIcon', done: 'CheckCircleIcon', error: 'AlertCircleIcon' }
  return icons[status as keyof typeof icons] || 'UploadIcon'
}

const getStatusClass = (status: string) => {
  const classes = { pending: 'file-upload__file--pending', uploading: 'file-upload__file--uploading', done: 'file-upload__file--done', error: 'file-upload__file--error' }
  return classes[status as keyof typeof classes] || ''
}

const validateFile = (file: File): string | null => {
  if (props.maxSize && file.size > props.maxSize) {
    return `Kích thước file vượt quá giới hạn ${formatFileSize(props.maxSize)}`
  }
  if (props.accept && props.accept !== '*/*') {
    const acceptedTypes = props.accept.split(',').map(t => t.trim())
    const isValid = acceptedTypes.some(type => {
      if (type.startsWith('.')) return file.name.toLowerCase().endsWith(type.toLowerCase())
      if (type.endsWith('/*')) return file.type.startsWith(type.slice(0, -1))
      return file.type === type
    })
    if (!isValid) return `Loại file không được hỗ trợ. Chỉ chấp nhận: ${props.accept}`
  }
  return null
}

const addFiles = (newFiles: FileList | File[]) => {
  const fileArray = Array.from(newFiles)
  const currentCount = files.value.length
  const remainingSlots = props.maxFiles - currentCount

  if (remainingSlots <= 0) {
    emit('fileError', null as any, `Đã đạt giới hạn tối đa ${props.maxFiles} file`)
    return
  }

  const filesToAdd = fileArray.slice(0, remainingSlots)

  filesToAdd.forEach(file => {
    const error = validateFile(file)
    const fileItem: FileItem = {
      id: `${Date.now()}-${Math.random().toString(36).slice(2, 9)}`,
      file,
      name: file.name,
      type: file.type,
      size: file.size,
      status: error ? 'error' : 'pending',
      progress: 0,
      error
    }
    files.value.push(fileItem)
  })

  emit('fileSelect', filesToAdd)
  updateModelValue()
}

const removeFile = (fileId: string) => {
  const index = files.value.findIndex(f => f.id === fileId)
  if (index !== -1) {
    const removed = files.value.splice(index, 1)[0]
    emit('fileRemove', removed)
    updateModelValue()
  }
}

const updateModelValue = () => {
  emit('update:modelValue', files.value.map(f => f.file))
  emit('change', files.value.map(f => f.file))
}

const handleDrop = (event: DragEvent) => {
  event.preventDefault()
  event.stopPropagation()
  isDragOver.value = false
  if (props.disabled) return
  if (event.dataTransfer?.files) addFiles(event.dataTransfer.files)
}

const handleDragOver = (event: DragEvent) => {
  event.preventDefault()
  event.stopPropagation()
  if (!props.disabled) isDragOver.value = true
}

const handleDragLeave = (event: DragEvent) => {
  event.preventDefault()
  event.stopPropagation()
  isDragOver.value = false
}

const handleInputChange = (event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.files) addFiles(target.files)
  target.value = ''
}

const handleFileClick = () => {
  if (!props.disabled) inputRef.value?.click()
}

const getFileExtension = (name: string) => name.split('.').pop()?.toLowerCase() || ''

const containerClasses = computed(() => {
  let cls = 'file-upload'
  if (props.disabled) cls += ' file-upload--disabled'
  if (isDragOver.value) cls += ' file-upload--drag-over'
  return cls
})

const dropzoneClasses = computed(() => {
  let cls = 'file-upload__dropzone'
  if (files.value.length > 0) cls += ' file-upload__dropzone--has-files'
  return cls
})

const getProgressStyle = (progress: number) => {
  return `width: ${progress}%`
}

// Watch for external modelValue changes
watch(() => props.modelValue, (newFiles) => {
  files.value = newFiles.map((file, index) => ({
    id: `external-${index}-${Date.now()}`,
    file,
    name: file.name,
    type: file.type,
    size: file.size,
    status: 'done',
    progress: 100
  }))
}, { deep: true })
</script>

<template>
  <div :class="containerClasses">
    <label v-if="props.label" :for="inputId" class="file-upload__label">
      {{ props.label }}
    </label>

    <div
      ref="dropZone"
      :class="dropzoneClasses"
      @click="handleFileClick"
      @dragover="handleDragOver"
      @dragleave="handleDragLeave"
      @drop="handleDrop"
      :aria-disabled="props.disabled"
      :aria-describedby="describedByIds"
      role="button"
      tabindex="0"
      @keydown.enter="handleFileClick"
      @keydown.space.prevent="handleFileClick"
    >
      <input
        ref="inputRef"
        type="file"
        :id="inputId"
        :accept="props.accept"
        :multiple="props.multiple"
        :disabled="props.disabled"
        class="file-upload__input"
        @change="handleInputChange"
        aria-hidden="true"
      />

      <div v-if="files.length === 0" class="file-upload__empty">
        <UploadIcon class="file-upload__icon" aria-hidden="true" />
        <p class="file-upload__text">
          <span class="file-upload__text-main">Kéo thả file vào đây</span>
          <span class="file-upload__text-sub">hoặc nhấn để chọn file</span>
        </p>
        <p v-if="props.accept && props.accept !== '*/*'" class="file-upload__accept">
          Chấp nhận: {{ props.accept }}
        </p>
        <p v-if="props.maxSize" class="file-upload__max-size">
          Kích thước tối đa: {{ formatFileSize(props.maxSize) }} / file
        </p>
      </div>

      <div v-else class="file-upload__files">
        <ul class="file-upload__list" role="list" aria-label="Danh sách file đã chọn">
          <li
            v-for="file in files"
            :key="file.id"
            class="file-upload__item"
            :class="getStatusClass(file.status)"
          >
            <div class="file-upload__file-info">
              <component :is="getFileIcon(file.type)" class="file-upload__file-icon" aria-hidden="true" />
              <div class="file-upload__file-details">
                <p class="file-upload__file-name" :title="file.name">{{ file.name }}</p>
                <p class="file-upload__file-size">{{ formatFileSize(file.size) }}</p>
              </div>
            </div>

            <div class="file-upload__file-status">
              <template v-if="file.status === 'uploading'">
                <div class="file-upload__progress" role="progressbar" :aria-valuenow="file.progress" aria-valuemin="0" aria-valuemax="100">
                  <div class="file-upload__progress-bar" :style="getProgressStyle(file.progress)" />
                </div>
                <component :is="getStatusIcon(file.status)" class="file-upload__status-icon file-upload__status-icon--spinning" aria-hidden="true" />
              </template>
              <template v-else-if="file.status === 'done'">
                <component :is="getStatusIcon(file.status)" class="file-upload__status-icon file-upload__status-icon--success" aria-hidden="true" />
              </template>
              <template v-else-if="file.status === 'error'">
                <component :is="getStatusIcon(file.status)" class="file-upload__status-icon file-upload__status-icon--error" aria-hidden="true" />
              </template>
              <template v-else>
                <component :is="getStatusIcon(file.status)" class="file-upload__status-icon" aria-hidden="true" />
              </template>
            </div>

            <button
              type="button"
              class="file-upload__remove"
              @click.stop="removeFile(file.id)"
              :aria-label="`Xóa ${file.name}`"
              :disabled="props.disabled"
            >
              <XIcon class="icon" aria-hidden="true" />
            </button>

            <p v-if="file.error" class="file-upload__file-error" role="alert">
              <AlertCircleIcon class="icon" aria-hidden="true" />
              {{ file.error }}
            </p>
          </li>
        </ul>

        <div class="file-upload__summary">
          <span>{{ files.length }} / {{ props.maxFiles }} file</span>
          <span class="file-upload__total-size">{{ formatFileSize(files.reduce((sum, f) => sum + f.size, 0)) }}</span>
        </div>
      </div>
    </div>

    <div v-if="props.error" :id="`${inputId}-error`" class="file-upload__message file-upload__message--error" role="alert">
      <AlertCircleIcon class="icon" aria-hidden="true" />
      <span>{{ props.error }}</span>
    </div>

    <div v-else-if="props.hint" :id="`${inputId}-hint`" class="file-upload__message file-upload__message--hint">
      {{ props.hint }}
    </div>
  </div>
</template>

<style scoped>
.file-upload {
  display: flex;
  flex-direction: column;
  gap: var(--space-1-5);
  width: 100%;
}

.file-upload__label {
  font-size: var(--text-sm);
  font-weight: var(--weight-medium);
  color: var(--color-text-primary);
  display: flex;
  align-items: center;
  gap: var(--space-1);
}

.file-upload__required {
  color: var(--color-error-500);
}

.file-upload__dropzone {
  position: relative;
  border: 2px dashed var(--color-border-primary);
  border-radius: var(--radius-xl);
  background: var(--color-bg-secondary);
  transition: all var(--duration-fast);
  cursor: pointer;
  min-height: 140px;
  display: flex;
  flex-direction: column;
}

.file-upload__dropzone:hover:not(.file-upload__dropzone--has-files):not(.file-upload--disabled) {
  border-color: var(--color-brand-400);
  background: var(--color-brand-50);
}

.file-upload__dropzone--has-files {
  border-style: solid;
  border-color: var(--color-border-primary);
  min-height: auto;
  padding: var(--space-4);
}

.file-upload--drag-over .file-upload__dropzone {
  border-color: var(--color-brand-500);
  background: var(--color-brand-50);
}

.file-upload--disabled .file-upload__dropzone {
  opacity: 0.6;
  cursor: not-allowed;
}

.file-upload__input {
  position: absolute;
  inset: 0;
  opacity: 0;
  cursor: pointer;
  width: 100%;
  height: 100%;
}

.file-upload__empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: var(--space-8);
  text-align: center;
  width: 100%;
}

.file-upload__icon {
  width: 48px;
  height: 48px;
  color: var(--color-brand-500);
  margin-bottom: var(--space-3);
  flex-shrink: 0;
}

.file-upload__text {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
  color: var(--color-text-secondary);
  font-size: var(--text-base);
}

.file-upload__text-main {
  font-weight: var(--weight-medium);
  color: var(--color-text-primary);
}

.file-upload__text-sub {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}

.file-upload__accept,
.file-upload__max-size {
  margin-top: var(--space-2);
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}

.file-upload__files {
  width: 100%;
}

.file-upload__list {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.file-upload__item {
  display: flex;
  align-items: flex-start;
  gap: var(--space-3);
  padding: var(--space-3);
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-primary);
  border-radius: var(--radius-lg);
  transition: all var(--duration-fast);
}

.file-upload__item:hover {
  border-color: var(--color-border-secondary);
}

.file-upload__file-info {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  flex: 1;
  min-width: 0;
}

.file-upload__file-icon {
  width: 32px;
  height: 32px;
  color: var(--color-brand-600);
  flex-shrink: 0;
}

.file-upload__file-details {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.file-upload__file-name {
  margin: 0;
  font-size: var(--text-sm);
  font-weight: var(--weight-medium);
  color: var(--color-text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.file-upload__file-size {
  margin: 0;
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  font-family: var(--font-mono);
}

.file-upload__file-status {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  flex-shrink: 0;
}

.file-upload__status-icon {
  width: 20px;
  height: 20px;
  flex-shrink: 0;
}

.file-upload__status-icon--success {
  color: var(--color-success-500);
}

.file-upload__status-icon--error {
  color: var(--color-error-500);
}

.file-upload__status-icon--spinning {
  color: var(--color-brand-500);
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.file-upload__progress {
  width: 80px;
  height: 4px;
  background: var(--color-neutral-200);
  border-radius: var(--radius-full);
  overflow: hidden;
}

.file-upload__progress-bar {
  height: 100%;
  background: var(--color-brand-500);
  border-radius: var(--radius-full);
  transition: width var(--duration-fast);
}

.file-upload__remove {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border: none;
  background: transparent;
  border-radius: var(--radius-md);
  color: var(--color-text-tertiary);
  cursor: pointer;
  transition: all var(--duration-fast);
  flex-shrink: 0;
}

.file-upload__remove:hover:not(:disabled) {
  background: var(--color-error-50);
  color: var(--color-error-500);
}

.file-upload__remove:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.file-upload__file-error {
  display: flex;
  align-items: center;
  gap: var(--space-1-5);
  margin: var(--space-2) 0 0 calc(32px + var(--space-3));
  padding: var(--space-2) var(--space-3);
  font-size: var(--text-xs);
  color: var(--color-error-600);
  background: var(--color-bg-error);
  border: 1px solid var(--color-error-100);
  border-radius: var(--radius-md);
  width: calc(100% - 32px - var(--space-3));
}

.file-upload__file-error .icon {
  width: 14px;
  height: 14px;
  color: var(--color-error-500);
  flex-shrink: 0;
}

.file-upload__summary {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: var(--space-3) var(--space-4);
  background: var(--color-bg-secondary);
  border-radius: var(--radius-lg);
  font-size: var(--text-sm);
  color: var(--color-text-secondary);
  margin-top: var(--space-2);
}

.file-upload__total-size {
  font-family: var(--font-mono);
  color: var(--color-text-tertiary);
}

.file-upload__message {
  display: flex;
  align-items: center;
  gap: var(--space-1-5);
  font-size: var(--text-sm);
  padding: 0 var(--space-1);
}

.file-upload__message .icon {
  flex-shrink: 0;
  width: 16px;
  height: 16px;
}

.file-upload__message--error {
  color: var(--color-error-600);
}
.file-upload__message--error .icon {
  color: var(--color-error-500);
}

.file-upload__message--hint {
  color: var(--color-text-tertiary);
}

/* Reduced motion */
@media (prefers-reduced-motion: reduce) {
  .file-upload__status-icon--spinning {
    animation: none;
  }
}
</style>