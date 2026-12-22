<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { resetPassword } from '@/api/auth'
import { useVerifyCode } from '@/auth/useVerifyCode'
import {
  resetPasswordErrorMessage,
  validateConfirmPassword,
  validateEmail,
  validateNewPassword,
  validateVerifyCode,
} from '@/auth/validation'
import EmailField from '@/components/EmailField.vue'
import PasswordField from '@/components/PasswordField.vue'
import VerifyCodeField from '@/components/VerifyCodeField.vue'

const props = withDefaults(defineProps<{ initialEmail?: string }>(), { initialEmail: '' })

const emit = defineEmits<{
  back: []
  success: [email: string]
}>()

const form = reactive({
  email: props.initialEmail,
  code: '',
  newPassword: '',
  confirmPassword: '',
})

const touched = reactive({
  email: false,
  code: false,
  newPassword: false,
  confirmPassword: false,
})

const submitAttempted = ref(false)
const submitting = ref(false)
const formError = ref('')

const verifyCode = useVerifyCode('password')

const errors = computed(() => ({
  email: validateEmail(form.email),
  code: validateVerifyCode(form.code),
  newPassword: validateNewPassword(form.newPassword),
  confirmPassword: validateConfirmPassword(form.newPassword, form.confirmPassword),
}))

/** Returns the validation message once a field loses focus or the form is submitted. */
function visibleError(field: keyof typeof touched): string {
  return touched[field] || submitAttempted.value ? errors.value[field] : ''
}

async function onSendCode(): Promise<void> {
  touched.email = true
  formError.value = ''
  if (errors.value.email) return
  await verifyCode.send(form.email)
}

async function onSubmit(): Promise<void> {
  submitAttempted.value = true
  formError.value = ''
  verifyCode.clearFeedback()
  if (submitting.value) return
  if (
    errors.value.email ||
    errors.value.code ||
    errors.value.newPassword ||
    errors.value.confirmPassword
  ) {
    return
  }

  submitting.value = true
  const email = form.email.trim()
  try {
    await resetPassword({
      email,
      verifyCode: form.code.trim(),
      newPassword: form.newPassword,
    })
    emit('success', email)
  } catch (error) {
    formError.value = resetPasswordErrorMessage(error)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <form class="auth-form" novalidate @submit.prevent="onSubmit">
    <div class="auth-form__fields">
      <EmailField
        v-model="form.email"
        :disabled="submitting"
        :error="visibleError('email')"
        @blur="touched.email = true"
      />

      <VerifyCodeField
        v-model="form.code"
        :disabled="submitting"
        :sending="verifyCode.sending.value"
        :cooldown="verifyCode.cooldown.value"
        :error="visibleError('code')"
        @blur="touched.code = true"
        @send="onSendCode"
      />

      <PasswordField
        v-model="form.newPassword"
        label="新密码"
        autocomplete="new-password"
        placeholder="请设置至少 8 位新密码"
        :disabled="submitting"
        :error="visibleError('newPassword')"
        @blur="touched.newPassword = true"
      />

      <PasswordField
        v-model="form.confirmPassword"
        label="确认新密码"
        autocomplete="new-password"
        placeholder="请再次输入新密码"
        :disabled="submitting"
        :error="visibleError('confirmPassword')"
        @blur="touched.confirmPassword = true"
      />
    </div>

    <p v-if="verifyCode.hint.value" class="notice notice--success" role="status">
      {{ verifyCode.hint.value }}
    </p>
    <p v-if="verifyCode.error.value" class="notice notice--error" role="alert">
      {{ verifyCode.error.value }}
    </p>
    <p v-if="formError" class="notice notice--error" role="alert">{{ formError }}</p>

    <button type="submit" class="auth-submit" :disabled="submitting">
      <span v-if="submitting" class="spinner spinner--light" aria-hidden="true" />
      {{ submitting ? '提交中…' : '重置密码' }}
    </button>

    <div class="auth-form__footer auth-form__footer--center">
      <span>记起密码了?</span>
      <button type="button" class="link-btn link-btn--primary" :disabled="submitting" @click="emit('back')">
        返回登录
      </button>
    </div>
  </form>
</template>
