import { ApiError } from '@/api/http'

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
const PHONE_PATTERN = /^1\d{10}$/
const VERIFY_CODE_PATTERN = /^\d{6}$/
const MIN_PASSWORD_BYTES = 8
const MAX_PASSWORD_BYTES = 72
const MAX_USERNAME_RUNES = 32

const textEncoder = new TextEncoder()

/** Returns the error message for an email field, or an empty string when it is valid. */
export function validateEmail(value: string): string {
  const email = value.trim()
  if (!email) return '请输入邮箱'
  if (email.length > 256) return '邮箱长度不能超过 256 个字符'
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

/**
 * Validates a newly chosen password against the backend's 8 to 72 UTF-8 byte constraint
 * (matching bcrypt's 72-byte limit).
 */
export function validateNewPassword(value: string): string {
  if (!value) return '请输入密码'
  const byteLength = textEncoder.encode(value).length
  if (byteLength < MIN_PASSWORD_BYTES) return '密码长度至少为 8 位'
  if (byteLength > MAX_PASSWORD_BYTES) return '密码长度不能超过 72 字节'
  return ''
}

/** Validates that password confirmation matches the primary password input. */
export function validateConfirmPassword(password: string, confirm: string): string {
  if (!confirm) return '请再次输入密码'
  return password === confirm ? '' : '两次输入的密码不一致'
}

/** Validates a display name (1 to 32 Unicode characters after trimming whitespace). */
export function validateUserName(value: string): string {
  const name = value.trim()
  if (!name) return '请输入用户名'
  if (Array.from(name).length > MAX_USERNAME_RUNES) return '用户名不能超过 32 个字符'
  return ''
}

/** Returns the error message for a six-digit verification code, or an empty string. */
export function validateVerifyCode(value: string): string {
  const code = value.trim()
  if (!code) return '请输入验证码'
  return VERIFY_CODE_PATTERN.test(code) ? '' : '验证码为 6 位数字'
}

/** Maps transport-level ApiError kinds to localized user messages, or returns undefined for `http`. */
function transportErrorMessage(error: unknown, fallback: string): string | undefined {
  if (!(error instanceof ApiError)) return fallback
  switch (error.kind) {
    case 'timeout':
      return '请求超时，请检查网络后重试'
    case 'network':
      return '网络异常，请检查网络后重试'
    case 'parse':
      return '服务响应异常，请稍后重试'
    case 'http':
      return undefined
  }
}

/**
 * Maps a password or verification-code login failure to a user-facing message.
 * Unexpected errors fall back to a generic message instead of exposing internal details.
 */
export function loginErrorMessage(error: unknown, method: 'password' | 'code' = 'password'): string {
  const common = transportErrorMessage(error, '登录失败，请稍后重试')
  if (common !== undefined || !(error instanceof ApiError)) return common ?? '登录失败，请稍后重试'

  switch (error.status) {
    case 400:
      return /client|redirect|request body/i.test(error.message)
        ? '登录来源或参数无效，请从应用重新发起登录'
        : '请求参数有误，请检查后重试'
    case 401:
      return method === 'code' ? '邮箱或验证码错误，或验证码已失效' : '邮箱或密码错误'
    case 403:
      return '该账号已被禁用，请联系管理员'
    case 429:
      return '操作过于频繁，请稍后再试'
    default:
      return error.status >= 500 ? '服务暂时不可用，请稍后重试' : '登录失败，请稍后重试'
  }
}

/** Maps a verification-code request failure to a user-facing message. */
export function sendCodeErrorMessage(error: unknown): string {
  const common = transportErrorMessage(error, '发送验证码失败，请稍后重试')
  if (common !== undefined || !(error instanceof ApiError)) {
    return common ?? '发送验证码失败，请稍后重试'
  }

  switch (error.status) {
    case 400:
      if (/already exists/i.test(error.message)) {
        return '验证码已发送且仍在有效期内，请勿频繁获取'
      }
      if (/identifier/i.test(error.message)) {
        return '邮箱格式不正确'
      }
      return '请求参数有误，请检查后重试'
    case 429:
      return '发送过于频繁，请稍后再试'
    default:
      return error.status >= 500 ? '邮件服务暂时不可用，请稍后重试' : '发送验证码失败，请稍后重试'
  }
}

/** Maps a registration failure to a user-facing message. */
export function registerErrorMessage(error: unknown): string {
  const common = transportErrorMessage(error, '注册失败，请稍后重试')
  if (common !== undefined || !(error instanceof ApiError)) return common ?? '注册失败，请稍后重试'

  switch (error.status) {
    case 400:
      if (/password/i.test(error.message)) return '密码长度需在 8 到 72 字节之间'
      if (/email|user name/i.test(error.message)) return '邮箱或用户名格式有误'
      return '注册信息有误，请检查后重试'
    case 401:
      return '验证码错误或已失效，请重新获取'
    case 409:
      return '该邮箱已被注册，请直接登录'
    case 429:
      return '操作过于频繁，请稍后再试'
    default:
      return error.status >= 500 ? '服务暂时不可用，请稍后重试' : '注册失败，请稍后重试'
  }
}

/** Maps a password-reset failure to a user-facing message. */
export function resetPasswordErrorMessage(error: unknown): string {
  const common = transportErrorMessage(error, '重置密码失败，请稍后重试')
  if (common !== undefined || !(error instanceof ApiError)) {
    return common ?? '重置密码失败，请稍后重试'
  }

  switch (error.status) {
    case 400:
      if (/password/i.test(error.message)) return '新密码长度需在 8 到 72 字节之间'
      if (/identifier/i.test(error.message)) return '邮箱格式不正确'
      return '请求参数有误，请检查后重试'
    case 401:
      return '验证码错误或已失效，请重新获取'
    case 403:
      return '该账号已被禁用，请联系管理员'
    case 429:
      return '操作过于频繁，请稍后再试'
    default:
      return error.status >= 500 ? '服务暂时不可用，请稍后重试' : '重置密码失败，请稍后重试'
  }
}
