<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { loginWithCode, loginWithPassword, loginWithSession } from '@/api/auth'
import type { AuthGrant } from '@/api/auth'
import { ApiError } from '@/api/http'
import { buildClientRedirect, readLoginParams } from '@/auth/redirect'
import { useVerifyCode } from '@/auth/useVerifyCode'
import {
  loginErrorMessage,
  validateEmail,
  validatePassword,
  validatePhone,
  validateVerifyCode,
} from '@/auth/validation'
import BrandPanel from '@/components/BrandPanel.vue'
import EmailField from '@/components/EmailField.vue'
import PasswordField from '@/components/PasswordField.vue'
import RegisterForm from '@/components/RegisterForm.vue'
import ResetPasswordForm from '@/components/ResetPasswordForm.vue'
import SegmentedControl from '@/components/SegmentedControl.vue'
import TextField from '@/components/TextField.vue'
import VerifyCodeField from '@/components/VerifyCodeField.vue'

type ViewMode = 'login' | 'register' | 'reset'
type LoginMethod = 'password' | 'code'
type IdentifierChannel = 'email' | 'phone'

/**
 * Page phase: `checking` probes the existing session, `form` shows the active
 * authentication form, and `redirecting` waits for navigation back to the client.
 */
type Phase = 'checking' | 'form' | 'redirecting'

const methodOptions = [
  { value: 'password', label: '密码登录' },
  { value: 'code', label: '验证码登录' },
] as const
const channelOptions = [
  { value: 'email', label: '邮箱' },
  { value: 'phone', label: '手机号' },
] as const

const modeHeadings: Record<ViewMode, { title: string; subtitle: string }> = {
  login: { title: '登录', subtitle: '欢迎回来，请登录你的 Acking 账号' },
  register: { title: '注册账号', subtitle: '创建一个 Acking 账号以通行全站服务' },
  reset: { title: '重置密码', subtitle: '验证绑定邮箱后设置新的登录密码' },
}

const loginParams = readLoginParams(window.location.search)
const hasClientParams = Boolean(loginParams.clientId && loginParams.redirectUri)

const phase = ref<Phase>(hasClientParams ? 'checking' : 'form')
const mode = ref<ViewMode>('login')

const method = ref<LoginMethod>('password')
const channel = ref<IdentifierChannel>('email')
const form = reactive({ identifier: '', password: '', code: '' })
const touched = reactive({ identifier: false, password: false, code: false })
const submitAttempted = ref(false)
const submitting = ref(false)
const formError = ref('')
const successNotice = ref('')

const loginCode = useVerifyCode('login')

const canGoBack = window.history.length > 1

/** The identity service currently supports email login via either password or verification code. */
const channelSupported = computed(() => channel.value === 'email')
const unsupportedHint = computed(() =>
  channel.value === 'phone' ? '手机号登录暂未开放，请使用邮箱登录' : '',
)

const activeHeading = computed(() => modeHeadings[mode.value])
const carriedEmail = computed(() => (channel.value === 'email' ? form.identifier.trim() : ''))

const errors = computed(() => ({
  identifier: channel.value === 'email'
    ? validateEmail(form.identifier)
    : validatePhone(form.identifier),
  password: method.value === 'password' ? validatePassword(form.password) : '',
  code: method.value === 'code' ? validateVerifyCode(form.code) : '',
}))

/** Returns the validation message for a field once the user has left it or tried to submit. */
function visibleError(field: keyof typeof touched): string {
  return touched[field] || submitAttempted.value ? errors.value[field] : ''
}

// Switching the identifier type clears the value because email and phone formats differ.
// The sync flush runs the reset immediately, so a caller that switches the channel and then
// fills the identifier in the same tick (see handleFlowSuccess) keeps the filled value.
watch(
  channel,
  () => {
    form.identifier = ''
    touched.identifier = false
    submitAttempted.value = false
    formError.value = ''
    loginCode.clearFeedback()
  },
  { flush: 'sync' },
)
watch(method, () => {
  submitAttempted.value = false
  formError.value = ''
  loginCode.clearFeedback()
})

/** Navigates back to the client with the grant; replace() keeps the login page out of history. */
function redirectToClient(grant: AuthGrant): void {
  phase.value = 'redirecting'
  window.location.replace(buildClientRedirect(grant, loginParams.state))
}

/**
 * Tries a password-free login with the existing session cookie when client parameters are
 * present. Any failure falls back to the login form so the page stays usable.
 */
async function trySessionLogin(): Promise<void> {
  if (!hasClientParams) return
  try {
    redirectToClient(await loginWithSession(loginParams))
  } catch {
    phase.value = 'form'
  }
}

async function onSendLoginCode(): Promise<void> {
  if (!channelSupported.value) return
  touched.identifier = true
  formError.value = ''
  successNotice.value = ''
  if (errors.value.identifier) return
  await loginCode.send(form.identifier)
}

async function onSubmit(): Promise<void> {
  submitAttempted.value = true
  formError.value = ''
  successNotice.value = ''
  loginCode.clearFeedback()
  if (submitting.value || !channelSupported.value) return

  if (errors.value.identifier) return
  if (method.value === 'password' && errors.value.password) return
  if (method.value === 'code' && errors.value.code) return

  submitting.value = true
  const currentMethod = method.value
  try {
    const email = form.identifier.trim()
    const grant = currentMethod === 'password'
      ? await loginWithPassword({ email, password: form.password }, loginParams)
      : await loginWithCode({ email, verifyCode: form.code.trim() }, loginParams)
    redirectToClient(grant)
  } catch (error) {
    formError.value = loginErrorMessage(error, currentMethod)
    if (error instanceof ApiError && error.status === 401 && currentMethod === 'password') {
      form.password = ''
      touched.password = false
      submitAttempted.value = false
    }
  } finally {
    submitting.value = false
  }
}

function switchMode(next: ViewMode): void {
  formError.value = ''
  successNotice.value = ''
  loginCode.clearFeedback()
  mode.value = next
}

function handleFlowSuccess(email: string, message: string): void {
  channel.value = 'email'
  method.value = 'password'
  form.identifier = email
  form.password = ''
  form.code = ''
  touched.identifier = false
  touched.password = false
  touched.code = false
  submitAttempted.value = false
  formError.value = ''
  loginCode.clearFeedback()
  successNotice.value = message
  mode.value = 'login'
}

function onClose(): void {
  if (mode.value !== 'login') {
    switchMode('login')
    return
  }
  window.history.back()
}

onMounted(trySessionLogin)
</script>

<template>
  <div class="auth-shell">
    <BrandPanel class="auth-shell__brand" />

    <main class="auth-panel" :aria-busy="phase === 'checking' || phase === 'redirecting'">
      <div class="auth-panel__top">
        <span class="auth-panel__mobile-logo">Acking</span>
        <button
          v-if="mode !== 'login' || canGoBack"
          type="button"
          class="auth-panel__back"
          @click="onClose"
        >
          <svg viewBox="0 0 24 24" width="16" height="16" fill="none" aria-hidden="true">
            <path d="m15 6-6 6 6 6" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
          {{ mode === 'login' ? '返回' : '返回登录' }}
        </button>
      </div>

      <div class="auth-panel__body">
        <header class="auth-panel__header">
          <h1 class="auth-panel__title">{{ activeHeading.title }}</h1>
          <p class="auth-panel__subtitle">{{ activeHeading.subtitle }}</p>
        </header>

        <section v-if="phase === 'checking' || phase === 'redirecting'" class="status">
          <span class="spinner" aria-hidden="true" />
          <p>{{ phase === 'checking' ? '正在检查登录状态…' : '登录成功，正在跳转…' }}</p>
        </section>

        <RegisterForm
          v-else-if="mode === 'register'"
          :initial-email="carriedEmail"
          @back="switchMode('login')"
          @success="(email) => handleFlowSuccess(email, '注册成功，请使用刚注册的账号登录')"
        />

        <ResetPasswordForm
          v-else-if="mode === 'reset'"
          :initial-email="carriedEmail"
          @back="switchMode('login')"
          @success="(email) => handleFlowSuccess(email, '密码已重置，请使用新密码登录')"
        />

        <form v-else class="auth-form" novalidate @submit.prevent="onSubmit">
          <div class="login-form__switches">
            <SegmentedControl
              v-model="method"
              class="login-form__tabs"
              variant="tabs"
              :options="methodOptions"
              label="登录方式"
              :disabled="submitting"
            />
            <SegmentedControl
              v-model="channel"
              variant="pill"
              :options="channelOptions"
              label="账号类型"
              :disabled="submitting"
            />
          </div>

          <div class="auth-form__fields">
            <EmailField
              v-if="channel === 'email'"
              key="email"
              v-model="form.identifier"
              autocomplete="username"
              :disabled="submitting"
              :error="visibleError('identifier')"
              @blur="touched.identifier = true"
            />
            <TextField
              v-else
              key="phone"
              v-model="form.identifier"
              label="手机号"
              type="tel"
              inputmode="tel"
              autocomplete="tel"
              placeholder="请输入手机号"
              :maxlength="11"
              required
              :disabled="submitting"
              :error="visibleError('identifier')"
              @blur="touched.identifier = true"
            >
              <template #icon>
                <svg viewBox="0 0 24 24" width="18" height="18" fill="none">
                  <rect x="6" y="2.5" width="12" height="19" rx="3" stroke="currentColor" stroke-width="1.8" />
                  <path d="M10.5 18h3" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
                </svg>
              </template>
            </TextField>

            <PasswordField
              v-if="method === 'password'"
              v-model="form.password"
              :disabled="submitting"
              :error="visibleError('password')"
              @blur="touched.password = true"
            />
            <VerifyCodeField
              v-else
              v-model="form.code"
              :disabled="submitting"
              :send-disabled="!channelSupported"
              :sending="loginCode.sending.value"
              :cooldown="loginCode.cooldown.value"
              :error="visibleError('code')"
              @blur="touched.code = true"
              @send="onSendLoginCode"
            />
          </div>

          <p v-if="unsupportedHint" class="notice">{{ unsupportedHint }}</p>
          <p v-if="successNotice" class="notice notice--success" role="status">{{ successNotice }}</p>
          <p v-if="loginCode.hint.value" class="notice notice--success" role="status">
            {{ loginCode.hint.value }}
          </p>
          <p v-if="loginCode.error.value" class="notice notice--error" role="alert">
            {{ loginCode.error.value }}
          </p>
          <p v-if="formError" class="notice notice--error" role="alert">{{ formError }}</p>

          <div class="auth-form__footer">
            <span>
              还没有账号?
              <button type="button" class="link-btn link-btn--primary" @click="switchMode('register')">
                去注册
              </button>
            </span>
            <button type="button" class="link-btn" @click="switchMode('reset')">忘记密码?</button>
          </div>

          <button type="submit" class="auth-submit" :disabled="submitting || !channelSupported">
            <span v-if="submitting" class="spinner spinner--light" aria-hidden="true" />
            {{ submitting ? '登录中…' : channelSupported ? '登录' : '暂未开放' }}
          </button>
        </form>
      </div>
    </main>
  </div>
</template>

<style scoped>
.auth-shell {
  display: grid;
  grid-template-columns: 1fr 1.08fr;
  width: min(100%, 1040px);
  min-height: 660px;
  overflow: hidden;
  border-radius: 24px;
  background: #fff;
  box-shadow:
    0 1px 2px rgb(15 23 42 / 4%),
    0 24px 64px rgb(15 23 42 / 10%);
}

.auth-panel {
  display: flex;
  flex-direction: column;
  padding: 28px 40px 40px;
}

.auth-panel__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 34px;
}

.auth-panel__mobile-logo {
  display: none;
  color: var(--color-heading);
  font-size: 18px;
  font-weight: 700;
}

.auth-panel__back {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin-left: auto;
  padding: 6px 10px 6px 6px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--color-text-muted);
  font: inherit;
  font-size: 14px;
  cursor: pointer;
  transition: background-color 0.2s, color 0.2s;
}

.auth-panel__back:hover {
  background: var(--color-field-strong);
  color: var(--color-heading);
}

.auth-panel__back:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

.auth-panel__body {
  width: 100%;
  max-width: 400px;
  margin: auto;
  padding-top: 8px;
}

.auth-panel__header {
  margin-bottom: 24px;
}

.auth-panel__title {
  margin: 0;
  color: var(--color-heading);
  font-size: 28px;
  font-weight: 700;
  letter-spacing: -0.01em;
}

.auth-panel__subtitle {
  margin: 8px 0 0;
  color: var(--color-text-muted);
  font-size: 15px;
}

.status {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 48px 16px;
  border-radius: 16px;
  background: var(--color-field);
  color: var(--color-text-muted);
  text-align: center;
}

.status p {
  margin: 0;
  font-size: 14px;
  line-height: 1.7;
}

.login-form__switches {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 12px;
}

.login-form__tabs {
  flex: 1;
  min-width: 200px;
}

.login-form__switches > :last-child {
  margin-bottom: 8px;
}

@media (max-width: 860px) {
  .auth-shell {
    grid-template-columns: 1fr;
    min-height: 100vh;
    border-radius: 0;
    box-shadow: none;
  }

  .auth-shell__brand {
    display: none;
  }

  .auth-panel {
    padding: 20px 24px 32px;
  }

  .auth-panel__mobile-logo {
    display: block;
  }

  .auth-panel__body {
    margin: 24px auto 0;
  }
}
</style>
