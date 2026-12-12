<template>
  <div ref="root" :class="['base-select', { open, disabled }]">
    <button
      :id="buttonId"
      class="base-select-button"
      type="button"
      :disabled="disabled"
      :aria-haspopup="'listbox'"
      :aria-expanded="open"
      :aria-label="ariaLabel || label"
      @click="toggle"
      @keydown="onKeydown"
    >
      <span class="base-select-value">{{ selectedLabel }}</span>
      <span class="base-select-caret" aria-hidden="true"></span>
    </button>
    <ul
      v-if="open"
      class="base-select-menu"
      role="listbox"
      :aria-labelledby="buttonId"
      @keydown="onKeydown"
    >
      <li
        v-for="(option, index) in options"
        :id="`${buttonId}-option-${index}`"
        :key="option.value"
        :class="['base-select-option', { selected: option.value === modelValue, active: index === activeIndex }]"
        role="option"
        :aria-selected="option.value === modelValue"
        @mouseenter="activeIndex = index"
        @mousedown.prevent="select(option.value)"
      >
        {{ option.label }}
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'

export interface SelectOption {
  value: string
  label: string
}

const props = withDefaults(defineProps<{
  modelValue: string
  options: SelectOption[]
  label?: string
  placeholder?: string
  disabled?: boolean
  ariaLabel?: string
}>(), {
  label: '',
  placeholder: '',
  disabled: false,
  ariaLabel: '',
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  change: [value: string]
}>()

const root = ref<HTMLElement | null>(null)
const open = ref(false)
const activeIndex = ref(-1)
const buttonId = `base-select-${Math.random().toString(36).slice(2)}`

const selectedLabel = computed(() => {
  return props.options.find((option) => option.value === props.modelValue)?.label || props.placeholder
})

function toggle() {
  if (props.disabled) return
  open.value ? close() : openMenu()
}

function openMenu() {
  if (props.disabled || open.value) return
  const selectedIndex = props.options.findIndex((option) => option.value === props.modelValue)
  activeIndex.value = selectedIndex >= 0 ? selectedIndex : 0
  open.value = true
}

function close() {
  open.value = false
}

function select(value: string) {
  emit('update:modelValue', value)
  emit('change', value)
  close()
}

function move(delta: number) {
  if (!props.options.length) return
  if (!open.value) openMenu()
  activeIndex.value = (activeIndex.value + delta + props.options.length) % props.options.length
}

function onKeydown(event: KeyboardEvent) {
  if (props.disabled) return
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    move(1)
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    move(-1)
  } else if (event.key === 'Enter' || event.key === ' ') {
    event.preventDefault()
    if (!open.value) {
      openMenu()
      return
    }
    const option = props.options[activeIndex.value]
    if (option) select(option.value)
  } else if (event.key === 'Escape') {
    close()
  }
}

function onDocumentPointerDown(event: PointerEvent) {
  if (!open.value) return
  if (root.value && !root.value.contains(event.target as Node)) {
    close()
  }
}

onMounted(() => {
  document.addEventListener('pointerdown', onDocumentPointerDown)
})

onUnmounted(() => {
  document.removeEventListener('pointerdown', onDocumentPointerDown)
})
</script>
