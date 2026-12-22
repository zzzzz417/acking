<script setup lang="ts">
import { ref } from 'vue'
import TextField from '@/components/TextField.vue'

withDefaults(
  defineProps<{
    label?: string
    placeholder?: string
    autocomplete?: string
    disabled?: boolean
    error?: string
  }>(),
  {
    label: '密码',
    placeholder: '请输入密码',
    autocomplete: 'current-password',
    error: '',
  },
)

const emit = defineEmits<{ blur: [] }>()

/** Password value bound with v-model. */
const model = defineModel<string>({ required: true })

const visible = ref(false)
</script>

<template>
  <TextField
    v-model="model"
    :label="label"
    :type="visible ? 'text' : 'password'"
    :autocomplete="autocomplete"
    :placeholder="placeholder"
    required
    :disabled="disabled"
    :error="error"
    @blur="emit('blur')"
  >
    <template #icon>
      <svg viewBox="0 0 24 24" width="18" height="18" fill="none">
        <rect x="4" y="10" width="16" height="11" rx="3" stroke="currentColor" stroke-width="1.8" />
        <path d="M8 10V7a4 4 0 0 1 8 0v3" stroke="currentColor" stroke-width="1.8" />
      </svg>
    </template>
    <template #trailing>
      <button
        type="button"
        class="icon-btn"
        :aria-label="visible ? '隐藏密码' : '显示密码'"
        :aria-pressed="visible"
        :disabled="disabled"
        @click="visible = !visible"
      >
        <svg v-if="visible" viewBox="0 0 24 24" width="18" height="18" fill="none" aria-hidden="true">
          <path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12Z" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" />
          <circle cx="12" cy="12" r="3" stroke="currentColor" stroke-width="1.8" />
        </svg>
        <svg v-else viewBox="0 0 24 24" width="18" height="18" fill="none" aria-hidden="true">
          <path d="M3 3l18 18M10.6 6a9.8 9.8 0 0 1 1.4-.1c6 0 9.5 6.1 9.5 6.1a17 17 0 0 1-2.6 3.3M6.6 6.9C4 8.7 2.5 12 2.5 12S6 18.5 12 18.5c1.6 0 3-.4 4.2-1M9.9 9.9a3 3 0 0 0 4.2 4.2" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </button>
    </template>
  </TextField>
</template>

<style scoped>
.icon-btn {
  display: grid;
  flex: none;
  place-items: center;
  width: 32px;
  height: 32px;
  margin-right: -6px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--color-text-faint);
  cursor: pointer;
}

.icon-btn:hover:not(:disabled) {
  color: var(--color-heading);
}

.icon-btn:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}
</style>
