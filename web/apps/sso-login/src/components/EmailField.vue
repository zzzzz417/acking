<script setup lang="ts">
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
    label: '邮箱',
    placeholder: '请输入邮箱',
    autocomplete: 'email',
    error: '',
  },
)

const emit = defineEmits<{ blur: [] }>()

/** Email address value bound with v-model. */
const model = defineModel<string>({ required: true })
</script>

<template>
  <TextField
    v-model="model"
    :label="label"
    type="email"
    inputmode="email"
    :autocomplete="autocomplete"
    :placeholder="placeholder"
    required
    :disabled="disabled"
    :error="error"
    @blur="emit('blur')"
  >
    <template #icon>
      <svg viewBox="0 0 24 24" width="18" height="18" fill="none">
        <rect x="3" y="5" width="18" height="14" rx="3" stroke="currentColor" stroke-width="1.8" />
        <path d="m4 7 8 6 8-6" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" />
      </svg>
    </template>
  </TextField>
</template>
