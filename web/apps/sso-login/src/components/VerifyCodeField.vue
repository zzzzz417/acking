<script setup lang="ts">
import { computed } from 'vue'
import TextField from '@/components/TextField.vue'

const props = withDefaults(
  defineProps<{
    disabled?: boolean
    sendDisabled?: boolean
    sending?: boolean
    cooldown?: number
    error?: string
  }>(),
  {
    disabled: false,
    sendDisabled: false,
    sending: false,
    cooldown: 0,
    error: '',
  },
)

const emit = defineEmits<{
  blur: []
  send: []
}>()

/** Six-digit verification code value bound with v-model. */
const model = defineModel<string>({ required: true })

const buttonDisabled = computed(
  () => props.disabled || props.sendDisabled || props.sending || props.cooldown > 0,
)

const buttonText = computed(() => {
  if (props.sending) return '发送中…'
  if (props.cooldown > 0) return `${props.cooldown}s 后重发`
  return '获取验证码'
})
</script>

<template>
  <TextField
    v-model="model"
    label="验证码"
    inputmode="numeric"
    autocomplete="one-time-code"
    placeholder="请输入 6 位验证码"
    :maxlength="6"
    required
    :disabled="disabled"
    :error="error"
    @blur="emit('blur')"
  >
    <template #icon>
      <svg viewBox="0 0 24 24" width="18" height="18" fill="none">
        <path d="M12 3 4.5 6v5.5c0 4.6 3.1 8.1 7.5 9.5 4.4-1.4 7.5-4.9 7.5-9.5V6L12 3Z" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" />
        <path d="m9 12 2.2 2.2L15.5 10" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
      </svg>
    </template>
    <template #append>
      <button
        type="button"
        class="code-btn"
        :disabled="buttonDisabled"
        @click="emit('send')"
      >
        {{ buttonText }}
      </button>
    </template>
  </TextField>
</template>

<style scoped>
.code-btn {
  flex: none;
  min-width: 112px;
  padding: 0 16px;
  border: 1.5px solid var(--color-primary);
  border-radius: 12px;
  background: #fff;
  color: var(--color-primary);
  font: inherit;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.2s, border-color 0.2s, color 0.2s;
}

.code-btn:hover:not(:disabled) {
  background: rgb(59 91 253 / 6%);
}

.code-btn:disabled {
  border-color: var(--color-border);
  background: var(--color-field);
  color: var(--color-text-faint);
  cursor: not-allowed;
}

.code-btn:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}
</style>
