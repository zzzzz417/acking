import { ApiError } from '@/api/http'

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
const PHONE_PATTERN = /^1\d{10}$/
const VERIFY_CODE_PATTERN = /^\d{6}$/

/** Returns the error message for an email field, or an empty string when it is valid. */
export function validateEmail(value: string): string {
  const email = value.trim()
  if (!email) return '请输入邮箱'
  return EMAIL_PATTERN.test(email) ? '' : '邮箱格式不正确'
}

/** Returns the error message for a mainland China mobile number, or an empty string. */
export function validatePhone(value: string): string {
  const phone = value.trim()
  if (!phone) return '请输入手机号'
  return PHONE_PATTERN.test(phone) ? '' : '手机号格式不正确'
}

/** Returns the error message for a login password, or an empty string when it is present. */
export function validatePassword(value: string): string {
  return value ? '' : '请输入密码'
}

/** Returns the error message for a six-digit verification code, or an empty string. */
export function validateVerifyCode(value: string): string {
  const code = value.trim()
  if (!code) return '请输入验证码'
  return VERIFY_CODE_PATTERN.test(code) ? '' : '验证码为 6 位数字'
}

/**
 * Maps a password-login failure to a user-facing message. Unexpected errors fall back
 * to a generic message instead of exposing internal details.
 */
export function loginErrorMessage(error: unknown): string {
  if (!(error instanceof ApiError)) return '登录失败，请稍后重试'

  switch (error.kind) {
    case 'timeout':
      return '请求超时，请检查网络后重试'
    case 'network':
      return '网络异常，请检查网络后重试'
    case 'parse':
      return '服务响应异常，请稍后重试'
  }

  switch (error.status) {
    case 400:
      return /client|redirect|request body/i.test(error.message)
        ? '登录来源或参数无效，请从应用重新发起登录'
        : '请求参数有误，请检查后重试'
    case 401:
      return '邮箱或密码错误'
    case 403:
      return '该账号已被禁用，请联系管理员'
    case 429:
      return '操作过于频繁，请稍后再试'
    default:
      return error.status >= 500 ? '服务暂时不可用，请稍后重试' : '登录失败，请稍后重试'
  }
}
