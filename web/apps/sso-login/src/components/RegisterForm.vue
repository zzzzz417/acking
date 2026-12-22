<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { registerAccount } from '@/api/auth'
import { useVerifyCode } from '@/auth/useVerifyCode'
import {
  registerErrorMessage,
  validateConfirmPassword,
  validateEmail,
  validateNewPassword,
  validateUserName,
  validateVerifyCode,
} from '@/auth/validation'
import EmailField from '@/components/EmailField.vue'
import PasswordField from '@/components/PasswordField.vue'
import TextField from '@/components/TextField.vue'
import VerifyCodeField from '@/components/VerifyCodeField.vue'

const props = withDefaults(defineProps<{ initialEmail?: string }>(), { initialEmail: '' })

const emit = defineEmits<{
  back: []
  success: [email: string]
}>()

const form = reactive({
  userName: '',
  email: props.initialEmail,
  code: '',
  password: '',
  confirmPassword: '',
})

const touched = reactive({
  userName: false,
  email: false,
  code: false,
  password: false,
  confirmPassword: false,
})

const submitAttempted = ref(false)
const submitting = ref(false)
const formError = ref('')

const verifyCode = useVerifyCode('register')

const errors = computed(() => ({
  userName: validateUserName(form.userName),
  email: validateEmail(form.email),
  code: validateVerifyCode(form.code),
  password: validateNewPassword(form.password),
  confirmPassword: validateConfirmPassword(form.password, form.confirmPassword),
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
    errors.value.userName ||
    errors.value.email ||
    errors.value.code ||
    errors.value.password ||
    errors.value.confirmPassword
  ) {
    return
  }

  submitting.value = true
  const email = form.email.trim()
  try {
    await registerAccount({
      email,
      verifyCode: form.code.trim(),
      userName: form.userName.trim(),
      password: form.password,
    })
    emit('success', email)
  } catch (error) {
    formError.value = registerErrorMessage(error)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <form class="auth-form" novalidate @submit.prevent="onSubmit">
    <div class="auth-form__fields">
      <TextField
        v-model="form.userName"
        label="用户名"
        autocomplete="nickname"
        placeholder="请输入用户名（1-32 个字符）"
        :maxlength="32"
        required
        :disabled="submitting"
        :error="visibleError('userName')"
        @blur="touched.userName = true"
      >
        <template #icon>
          <svg viewBox="0 0 24 24" width="18" height="18" fill="none">
            <circle cx="12" cy="8" r="3.5" stroke="currentColor" stroke-width="1.8" />
            <path d="M5 19.5a7 7 0 0 1 14 0" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
          </svg>
        </template>
      </TextField>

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
        v-model="form.password"
        label="密码"
        autocomplete="new-password"
        placeholder="请设置至少 8 位密码"
        :disabled="submitting"
        :error="visibleError('password')"
        @blur="touched.password = true"
      />

      <PasswordField
        v-model="form.confirmPassword"
        label="确认密码"
        autocomplete="new-password"
        placeholder="请再次输入密码"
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
      {{ submitting ? '注册中…' : '注册' }}
    </button>

    <div class="auth-form__footer auth-form__footer--center">
      <span>已有账号?</span>
      <button type="button" class="link-btn link-btn--primary" :disabled="submitting" @click="emit('back')">
        返回登录
      </button>
    </div>
  </form>
</template>
