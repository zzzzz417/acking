<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { loginWithPassword, loginWithSession } from '@/api/auth'
import type { AuthGrant } from '@/api/auth'
import { ApiError } from '@/api/http'
import { buildClientRedirect, readLoginParams } from '@/auth/redirect'
import {
  loginErrorMessage,
  validateEmail,
  validatePassword,
  validatePhone,
  validateVerifyCode,
} from '@/auth/validation'
import BrandPanel from '@/components/BrandPanel.vue'
import SegmentedControl from '@/components/SegmentedControl.vue'
import TextField from '@/components/TextField.vue'

type LoginMethod = 'password' | 'code'
type IdentifierChannel = 'email' | 'phone'

/**
 * Page phase: `checking` probes the existing session, `form` shows the login form,
 * and `redirecting` waits for navigation back to the client.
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

const loginParams = readLoginParams(window.location.search)
const hasClientParams = Boolean(loginParams.clientId && loginParams.redirectUri)

const phase = ref<Phase>(hasClientParams ? 'checking' : 'form')

const method = ref<LoginMethod>('password')
const channel = ref<IdentifierChannel>('email')
const form = reactive({ identifier: '', password: '', code: '' })
const touched = reactive({ identifier: false, password: false, code: false })
const submitAttempted = ref(false)
const submitting = ref(false)
const formError = ref('')
const passwordVisible = ref(false)

const canGoBack = window.history.length > 1

/** The identity service currently supports only email and password login. */
const methodSupported = computed(() => method.value === 'password' && channel.value === 'email')
const unsupportedHint = computed(() => {
  if (method.value === 'code') return '验证码登录暂未开放，请使用邮箱密码登录'
  if (channel.value === 'phone') return '手机号登录暂未开放，请使用邮箱登录'
  return ''
})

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
watch(channel, () => {
  form.identifier = ''
  touched.identifier = false
  submitAttempted.value = false
  formError.value = ''
})
watch(method, () => {
  submitAttempted.value = false
  formError.value = ''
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

async function onSubmit(): Promise<void> {
  submitAttempted.value = true
  formError.value = ''
  if (submitting.value || !methodSupported.value) return
  if (errors.value.identifier || errors.value.password) return

  submitting.value = true
  try {
    const grant = await loginWithPassword(
      { email: form.identifier.trim(), password: form.password },
      loginParams,
    )
    redirectToClient(grant)
  } catch (error) {
    formError.value = loginErrorMessage(error)
    if (error instanceof ApiError && error.status === 401) {
      form.password = ''
      touched.password = false
      submitAttempted.value = false
    }
  } finally {
    submitting.value = false
  }
}

function onNotAvailable(feature: string): void {
  formError.value = `${feature}功能即将开放`
}

function onClose(): void {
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
        <button v-if="canGoBack" type="button" class="auth-panel__back" @click="onClose">
          <svg viewBox="0 0 24 24" width="16" height="16" fill="none" aria-hidden="true">
            <path d="m15 6-6 6 6 6" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
          返回
        </button>
      </div>

      <div class="auth-panel__body">
        <header class="auth-panel__header">
          <h1 class="auth-panel__title">登录</h1>
          <p class="auth-panel__subtitle">欢迎回来，请登录你的 Acking 账号</p>
        </header>

        <section v-if="phase === 'checking' || phase === 'redirecting'" class="status">
          <span class="spinner" aria-hidden="true" />
          <p>{{ phase === 'checking' ? '正在检查登录状态…' : '登录成功，正在跳转…' }}</p>
        </section>

        <form v-else class="login-form" novalidate @submit.prevent="onSubmit">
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

          <div class="login-form__fields">
            <TextField
              v-if="channel === 'email'"
              key="email"
              v-model="form.identifier"
              label="邮箱"
              type="email"
              inputmode="email"
              autocomplete="username"
              placeholder="请输入邮箱"
              required
              :disabled="submitting"
              :error="visibleError('identifier')"
              @blur="touched.identifier = true"
            >
              <template #icon>
                <svg viewBox="0 0 24 24" width="18" height="18" fill="none">
                  <rect x="3" y="5" width="18" height="14" rx="3" stroke="currentColor" stroke-width="1.8" />
                  <path d="m4 7 8 6 8-6" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" />
                </svg>
              </template>
            </TextField>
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

            <TextField
              v-if="method === 'password'"
              v-model="form.password"
              label="密码"
              :type="passwordVisible ? 'text' : 'password'"
              autocomplete="current-password"
              placeholder="请输入密码"
              required
              :disabled="submitting"
              :error="visibleError('password')"
              @blur="touched.password = true"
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
                  :aria-label="passwordVisible ? '隐藏密码' : '显示密码'"
                  :aria-pressed="passwordVisible"
                  :disabled="submitting"
                  @click="passwordVisible = !passwordVisible"
                >
                  <svg v-if="passwordVisible" viewBox="0 0 24 24" width="18" height="18" fill="none" aria-hidden="true">
                    <path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12Z" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" />
                    <circle cx="12" cy="12" r="3" stroke="currentColor" stroke-width="1.8" />
                  </svg>
                  <svg v-else viewBox="0 0 24 24" width="18" height="18" fill="none" aria-hidden="true">
                    <path d="M3 3l18 18M10.6 6a9.8 9.8 0 0 1 1.4-.1c6 0 9.5 6.1 9.5 6.1a17 17 0 0 1-2.6 3.3M6.6 6.9C4 8.7 2.5 12 2.5 12S6 18.5 12 18.5c1.6 0 3-.4 4.2-1M9.9 9.9a3 3 0 0 0 4.2 4.2" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
                  </svg>
                </button>
              </template>
            </TextField>
            <TextField
              v-else
              v-model="form.code"
              label="验证码"
              inputmode="numeric"
              autocomplete="one-time-code"
              placeholder="请输入 6 位验证码"
              :maxlength="6"
              required
              :error="visibleError('code')"
              @blur="touched.code = true"
            >
              <template #icon>
                <svg viewBox="0 0 24 24" width="18" height="18" fill="none">
                  <path d="M12 3 4.5 6v5.5c0 4.6 3.1 8.1 7.5 9.5 4.4-1.4 7.5-4.9 7.5-9.5V6L12 3Z" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" />
                  <path d="m9 12 2.2 2.2L15.5 10" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
                </svg>
              </template>
              <template #append>
                <button type="button" class="login-form__code-btn" disabled title="暂未开放">
                  获取验证码
                </button>
              </template>
            </TextField>
          </div>

          <p v-if="unsupportedHint" class="notice">{{ unsupportedHint }}</p>
          <p v-if="formError" class="notice notice--error" role="alert">{{ formError }}</p>

          <div class="login-form__links">
            <span>
              还没有账号?
              <button type="button" class="link-btn link-btn--primary" @click="onNotAvailable('注册')">去注册</button>
            </span>
            <button type="button" class="link-btn" @click="onNotAvailable('找回密码')">忘记密码?</button>
          </div>

          <button type="submit" class="login-form__submit" :disabled="submitting || !methodSupported">
            <span v-if="submitting" class="spinner spinner--light" aria-hidden="true" />
            {{ submitting ? '登录中…' : methodSupported ? '登录' : '暂未开放' }}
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
  min-height: 640px;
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

.auth-panel__body {
  width: 100%;
  max-width: 400px;
  margin: auto;
  padding-top: 12px;
}

.auth-panel__header {
  margin-bottom: 28px;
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

.login-form {
  display: flex;
  flex-direction: column;
  gap: 18px;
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

.login-form__fields {
  display: flex;
  flex-direction: column;
  gap: 18px;
  margin-top: 4px;
}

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

.login-form__code-btn {
  flex: none;
  padding: 0 16px;
  border: 1.5px solid var(--color-border);
  border-radius: 12px;
  background: var(--color-field);
  color: var(--color-text-faint);
  font: inherit;
  font-size: 14px;
  font-weight: 600;
  cursor: not-allowed;
}

.notice {
  margin: 0;
  padding: 10px 14px;
  border-radius: 10px;
  background: var(--color-field-strong);
  color: var(--color-text-muted);
  font-size: 13px;
  line-height: 1.5;
}

.notice--error {
  background: #fff1f1;
  color: var(--color-danger);
}

.login-form__links {
  display: flex;
  align-items: center;
  justify-content: space-between;
  color: var(--color-text-muted);
  font-size: 14px;
}

.link-btn {
  padding: 0;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-weight: 600;
  cursor: pointer;
}

.link-btn:hover {
  color: var(--color-heading);
}

.link-btn--primary {
  color: var(--color-primary);
}

.link-btn--primary:hover {
  color: var(--color-primary-hover);
}

.login-form__submit {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  height: 50px;
  margin-top: 4px;
  border: 0;
  border-radius: 12px;
  background: var(--color-primary);
  color: #fff;
  font: inherit;
  font-size: 16px;
  font-weight: 600;
  letter-spacing: 0.04em;
  box-shadow: 0 8px 20px rgb(59 91 253 / 24%);
  cursor: pointer;
  transition: background-color 0.2s, box-shadow 0.2s, transform 0.1s;
}

.login-form__submit:hover:not(:disabled) {
  background: var(--color-primary-hover);
}

.login-form__submit:active:not(:disabled) {
  transform: translateY(1px);
}

.login-form__submit:disabled {
  background: #a9b6f5;
  box-shadow: none;
  cursor: not-allowed;
}

.login-form__submit:focus-visible,
.link-btn:focus-visible,
.icon-btn:focus-visible,
.auth-panel__back:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: 2px;
}

.spinner {
  width: 26px;
  height: 26px;
  border: 3px solid var(--color-border);
  border-top-color: var(--color-primary);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

.spinner--light {
  width: 18px;
  height: 18px;
  border-width: 2px;
  border-color: rgb(255 255 255 / 40%);
  border-top-color: #fff;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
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
    margin: 32px auto 0;
  }
}
</style>
